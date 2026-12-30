// BSD 3-Clause License
//
// Copyright (c) 2026, Harsh Sharma <harsh@codelif.in>
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are met:
//
// 1. Redistributions of source code must retain the above copyright notice, this
//    list of conditions and the following disclaimer.
//
// 2. Redistributions in binary form must reproduce the above copyright notice,
//    this list of conditions and the following disclaimer in the documentation
//    and/or other materials provided with the distribution.
//
// 3. Neither the name of the copyright holder nor the names of its
//    contributors may be used to endorse or promote products derived from
//    this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
// AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
// DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
// SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
// OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

//go:build linux || freebsd

package wayland

import (
	"bufio"
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"
)

type req struct {
	id uint32
	op uint16
}

// compositor is just enough of one: a registry with an output manager and
// whatever outputs the test adds.
type compositor struct {
	t       *testing.T
	c       net.Conn
	version uint32
	reqs    chan req
	// client ids of the bound outputs, in bind order
	bound chan uint32
}

func (s *compositor) event(id uint32, op uint16, args ...any) {
	s.t.Helper()
	msg, err := PackMessage(id, op, args...)
	if err != nil {
		s.t.Fatal(err)
	}
	if _, err := s.c.Write(msg); err != nil {
		s.t.Logf("event: %v", err)
	}
}

func (s *compositor) global(name uint32, iface string, version uint32) {
	s.event(2, 0, name, iface, version)
}

func (s *compositor) state(id uint32) {
	s.event(id, 1, uint32(1), uint32(1920), uint32(1080), uint32(60000))
	if s.version >= 2 {
		s.event(id, 2)
	}
}

func (s *compositor) serve(outputs ...uint32) {
	r := bufio.NewReader(s.c)
	for {
		msg, err := ReadMessage(r)
		if err != nil {
			close(s.reqs)
			return
		}
		m := UnpackMessage(msg)
		d := newPayloadDecoder(m, "request")
		switch {
		case m.SenderID == 1 && m.Opcode == 1: // get_registry, always id 2 here
			s.global(100, "wl_compositor", 5)
			s.global(101, "zxdg_output_manager_v1", 3)
			for _, name := range outputs {
				s.global(name, "wl_output", s.version)
			}
		case m.SenderID == 1 && m.Opcode == 0:
			id, _ := d.u32("id")
			s.event(id, 0, uint32(0))
			s.event(1, 1, id)
		case m.SenderID == 2 && m.Opcode == 0:
			_, _ = d.u32("name")
			iface, _ := d.str("interface")
			_, _ = d.u32("version")
			id, _ := d.u32("id")
			if iface == "wl_output" {
				s.state(id)
				s.bound <- id
			}
		default:
			s.reqs <- req{m.SenderID, m.Opcode}
		}
	}
}

func start(t *testing.T, version uint32, outputs ...uint32) (*compositor, <-chan struct{}, context.CancelFunc) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("WAYLAND_DISPLAY", "wl")
	t.Setenv("WAYLAND_SOCKET", "")
	ln, err := net.Listen("unix", filepath.Join(dir, "wl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	s := &compositor{t: t, version: version, reqs: make(chan req, 64), bound: make(chan uint32, 8)}
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		s.c = c
		s.serve(outputs...)
	}()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ch, err := Watch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s, ch, cancel
}

func want(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case _, ok := <-ch:
		if !ok {
			t.Fatalf("%s: channel closed", what)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("%s: nothing reported", what)
	}
}

func quiet(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case _, ok := <-ch:
		t.Fatalf("%s: got a report (open %v)", what, ok)
	case <-time.After(50 * time.Millisecond):
	}
}

func closed(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-time.After(2 * time.Second):
			t.Fatal("channel still open")
		}
	}
}

func TestWatchIsQuietUntilSomethingChanges(t *testing.T) {
	s, ch, _ := start(t, 4, 7)
	id := <-s.bound
	quiet(t, ch, "initial state")

	s.global(102, "wl_seat", 8)
	quiet(t, ch, "another global")

	s.event(id, 1, uint32(1), uint32(1280), uint32(720), uint32(60000))
	quiet(t, ch, "half a change")
	s.event(id, 2)
	want(t, ch, "a mode change")
}

func TestWatchReportsPlugAndUnplug(t *testing.T) {
	s, ch, _ := start(t, 4, 7)
	<-s.bound
	s.global(8, "wl_output", 4)
	id := <-s.bound
	want(t, ch, "plug")
	quiet(t, ch, "after the plug")

	s.event(2, 1, uint32(8))
	want(t, ch, "unplug")
	released := false
	for !released {
		select {
		case r := <-s.reqs:
			released = r == req{id, opOutputRelease}
		case <-time.After(2 * time.Second):
			t.Fatal("the output was never released")
		}
	}

	s.event(2, 1, uint32(100))
	quiet(t, ch, "some other global going")
}

func TestWatchWithoutDone(t *testing.T) {
	s, ch, _ := start(t, 1, 7)
	id := <-s.bound
	quiet(t, ch, "initial state")
	s.event(id, 1, uint32(1), uint32(1280), uint32(720), uint32(60000))
	want(t, ch, "a version 1 mode change")
}

func TestWatchMergesUnreadChanges(t *testing.T) {
	s, ch, _ := start(t, 4, 7)
	id := <-s.bound
	for range 5 {
		s.event(id, 2)
	}
	time.Sleep(50 * time.Millisecond)
	want(t, ch, "the burst")
	quiet(t, ch, "after the burst")
}

func TestWatchClosesWithTheConnection(t *testing.T) {
	s, ch, _ := start(t, 4, 7)
	<-s.bound
	_ = s.c.Close()
	closed(t, ch)
}

func TestWatchClosesWithTheContext(t *testing.T) {
	s, ch, cancel := start(t, 4, 7)
	<-s.bound
	cancel()
	closed(t, ch)
}
