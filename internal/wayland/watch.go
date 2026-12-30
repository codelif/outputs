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

import "context"

// requests this file sends besides bind and sync
const (
	opOutputRelease    = 0 // since wl_output 3
	opXdgOutputDestroy = 0
	opGetXdgOutput     = 1
)

type watched struct {
	outputID uint32
	version  uint32
	xdgID    uint32
}

type watcher struct {
	conn       *Conn
	registryID uint32
	xdgMgrID   uint32
	// by registry name
	outputs map[uint32]watched
}

// Watch reports output changes on a connection of its own. The channel closes
// when ctx ends or the connection is lost.
func Watch(ctx context.Context) (<-chan struct{}, error) {
	conn, err := WaylandDial()
	if err != nil {
		return nil, err
	}
	// closing the socket is what unblocks a read
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })

	w := &watcher{conn: conn, outputs: map[uint32]watched{}}
	if err := w.setup(); err != nil {
		stop()
		_ = conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}

	out := make(chan struct{}, 1)
	go func() {
		defer close(out)
		defer func() { _ = conn.Close() }()
		defer stop()
		for {
			ev, err := conn.PollEvent()
			if err != nil {
				return
			}
			changed, err := w.handle(ev)
			if err != nil {
				return
			}
			if changed {
				select {
				case out <- struct{}{}:
				default:
				}
			}
		}
	}()
	return out, nil
}

// setup binds what is there now and reads past the state that comes with it,
// so the first thing reported is a change.
func (w *watcher) setup() error {
	var err error
	if w.registryID, err = w.conn.SendNewID(WaylandDisplayID, 1, IWlRegistry); err != nil {
		return err
	}
	doneID, err := w.conn.SendNewID(WaylandDisplayID, 0, IWlCallback)
	if err != nil {
		return err
	}
	globals, err := GetGlobals(w.conn, doneID)
	if err != nil {
		return err
	}
	for _, g := range globals {
		if g.Interface == IZxdgOutputManagerV1.Name {
			w.xdgMgrID, err = w.conn.SendNewID(w.registryID, 0, IZxdgOutputManagerV1, g.Name, g.Interface, min(g.Version, 3))
			if err != nil {
				return err
			}
			break
		}
	}
	for _, g := range globals {
		if g.Interface == IWlOutput.Name {
			if err := w.bind(g.Name, g.Version); err != nil {
				return err
			}
		}
	}
	if doneID, err = w.conn.SendNewID(WaylandDisplayID, 0, IWlCallback); err != nil {
		return err
	}
	for {
		ev, err := w.conn.PollEvent()
		if err != nil {
			return err
		}
		if d, ok := ev.(WaylandCallbackDone); ok && d.SenderID == doneID {
			return nil
		}
		// an output can come or go in the middle of this
		if _, err := w.handle(ev); err != nil {
			return err
		}
	}
}

func (w *watcher) bind(name, version uint32) error {
	o := watched{version: min(version, 4)}
	var err error
	o.outputID, err = w.conn.SendNewID(w.registryID, 0, IWlOutput, name, IWlOutput.Name, o.version)
	if err != nil {
		return err
	}
	// the logical size and position, fractional scales show up only there
	if w.xdgMgrID != 0 {
		o.xdgID, err = w.conn.SendNewIDFront(w.xdgMgrID, opGetXdgOutput, IZxdgOutputV1, o.outputID)
		if err != nil {
			return err
		}
	}
	w.outputs[name] = o
	return nil
}

func (w *watcher) release(o watched) error {
	if o.xdgID != 0 {
		if err := w.conn.send(o.xdgID, opXdgOutputDestroy); err != nil {
			return err
		}
	}
	if o.version >= 3 {
		return w.conn.send(o.outputID, opOutputRelease)
	}
	return nil
}

// handle keeps the bound outputs current and reports whether ev finishes a
// change. A new output counts once its first state is in.
func (w *watcher) handle(ev Event) (bool, error) {
	switch ev := ev.(type) {
	case WaylandRegistryGlobal:
		if ev.Iface == IWlOutput.Name {
			return false, w.bind(ev.Name, ev.Version)
		}
	case WaylandRegistryGlobalRemove:
		o, ok := w.outputs[ev.Name]
		if !ok {
			return false, nil
		}
		delete(w.outputs, ev.Name)
		return true, w.release(o)
	case WaylandOutputDone, ZxdgOutputV1Done:
		return w.owns(ev.Raw().SenderID), nil
	case WaylandOutputGeometry, WaylandOutputMode:
		// version 1 has no done to wait for
		for _, o := range w.outputs {
			if o.outputID == ev.Raw().SenderID {
				return o.version < 2, nil
			}
		}
	}
	return false, nil
}

func (w *watcher) owns(id uint32) bool {
	for _, o := range w.outputs {
		if id == o.outputID || id == o.xdgID {
			return true
		}
	}
	return false
}
