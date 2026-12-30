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
	"fmt"
	"net"
	"os"
	"strconv"
)

const WaylandDisplayID uint32 = 1

type Conn struct {
	net.Conn

	objects map[uint32]*Interface

	nextID uint32
	freeID []uint32
}

func WaylandDial() (*Conn, error) {
	if waylandSocket := os.Getenv("WAYLAND_SOCKET"); waylandSocket != "" {
		fd, err := strconv.Atoi(waylandSocket)
		if err != nil {
			return nil, fmt.Errorf("wayland: invalid WAYLAND_SOCKET=%q: %w", waylandSocket, err)
		}
		f := os.NewFile(uintptr(fd), "wayland-socket")
		if f == nil {
			return nil, fmt.Errorf("wayland: invalid WAYLAND_SOCKET=%q", waylandSocket)
		}
		conn, err := net.FileConn(f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("wayland: use WAYLAND_SOCKET=%q: %w", waylandSocket, err)
		}
		return NewConn(conn), nil
	}

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return nil, fmt.Errorf("wayland: XDG_RUNTIME_DIR not set")
	}

	waylandDisplayPath := os.Getenv("WAYLAND_DISPLAY")
	if waylandDisplayPath == "" {
		waylandDisplayPath = "wayland-0"
	}

	path := runtimeDir + "/" + waylandDisplayPath
	conn, err := net.Dial("unix", path)
	if err != nil {
		return nil, fmt.Errorf("wayland: dial %s: %w", path, err)
	}
	wc := NewConn(conn)
	return wc, nil
}

func NewConn(c net.Conn) *Conn {
	wc := &Conn{
		Conn:    c,
		objects: make(map[uint32]*Interface),
		nextID:  2,
	}

	wc.RegisterObject(WaylandDisplayID, IWlDisplay)
	return wc
}

func (c *Conn) RegisterObject(id uint32, iface *Interface) {
	c.objects[id] = iface
}

func (c *Conn) UnregisterObject(id uint32) {
	delete(c.objects, id)
}

func (c *Conn) allocID() uint32 {
	if n := len(c.freeID); n > 0 {
		id := c.freeID[n-1]
		c.freeID = c.freeID[:n-1]
		return id
	}

	id := c.nextID
	c.nextID++
	return id
}

func (c *Conn) releaseID(id uint32) {
	c.freeID = append(c.freeID, id)
}

func (c *Conn) DecodeRaw(ev RawEvent) (Event, error) {
	iface, ok := c.objects[ev.SenderID]
	if !ok {
		return ev, nil
	}

	decode, ok := iface.Events[ev.Opcode]
	if !ok || decode == nil {
		return ev, nil
	}
	return decode(ev)
}

func (c *Conn) PollEvent() (Event, error) {
	for {
		msg, err := ReadMessage(c.Conn)
		if err != nil {
			return nil, err
		}

		rawEv := UnpackMessage(msg)
		ev, err := c.DecodeRaw(rawEv)
		if err != nil {
			return rawEv, nil
		}
		switch e := ev.(type) {
		case WaylandDisplayDeleteID:
			c.UnregisterObject(e.Id)
			c.releaseID(e.Id)
			continue
		case WaylandDisplayError:
			return e, fmt.Errorf(
				"wayland: compositor error: object_id=%d, code=%d, msg=%s",
				e.ObjectId,
				e.Code,
				e.Message,
			)
		}

		return ev, nil

	}
}

func (c *Conn) SendNewID(objectId uint32, opcode uint16, iface *Interface, args ...any) (uint32, error) {
	id := c.allocID()
	args = append(args, id)
	c.RegisterObject(id, iface)
	msg, err := PackMessage(objectId, opcode, args...)
	if err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, err
	}
	if _, err := c.Write(msg); err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, fmt.Errorf("wayland: write: %w", err)
	}
	return id, nil
}

// SendNewIDFront allocates and sends a new object id as the first argument.
// This is needed for requests like zxdg_output_manager_v1.get_xdg_output where
// the new_id argument comes before other arguments.
func (c *Conn) SendNewIDFront(objectId uint32, opcode uint16, iface *Interface, args ...any) (uint32, error) {
	id := c.allocID()
	args = append([]any{uint32(id)}, args...)
	c.RegisterObject(id, iface)
	msg, err := PackMessage(objectId, opcode, args...)
	if err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, err
	}
	if _, err := c.Write(msg); err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, fmt.Errorf("wayland: write: %w", err)
	}
	return id, nil
}

// send is for a request that creates no object.
func (c *Conn) send(objectId uint32, opcode uint16, args ...any) error {
	msg, err := PackMessage(objectId, opcode, args...)
	if err != nil {
		return err
	}
	if _, err := c.Write(msg); err != nil {
		return fmt.Errorf("wayland: write: %w", err)
	}
	return nil
}
