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

//go:build linux

package wayland

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"reflect"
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
			return nil, fmt.Errorf("Dial: invalid WAYLAND_SOCKET=%q: %v", waylandSocket, err)
		}
		f := os.NewFile(uintptr(fd), "wayland-socket")
		if f == nil {
			return nil, fmt.Errorf("Dial: invalid WAYLAND_SOCKET=%q", waylandSocket)
		}
		conn, err := net.FileConn(f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("Dial: error using WAYLAND_SOCKET=%q: %v", waylandSocket, err)
		}
		return NewConn(conn), nil
	}

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return nil, fmt.Errorf("Dial: XDG_RUNTIME_DIR not set")
	}

	waylandDisplayPath := os.Getenv("WAYLAND_DISPLAY")
	if waylandDisplayPath == "" {
		waylandDisplayPath = "wayland-0"
	}

	conn, err := net.Dial("unix", runtimeDir+"/"+waylandDisplayPath)
	if err != nil {
		return nil, fmt.Errorf("Dial: error connecting socket: %v", err)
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

	proto, ok := iface.Events[ev.Opcode]
	if !ok {
		return ev, nil
	}

	t := reflect.TypeOf(proto)
	if t == nil {
		return ev, nil
	}

	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("DecodeRaw: event prototype must be struct, got %s", t.Kind())
	}

	v := reflect.New(t).Elem()
	rawType := reflect.TypeFor[RawEvent]()

	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Type == rawType {
			fv := v.Field(i)
			if fv.CanSet() {
				fv.Set(reflect.ValueOf(ev))
			}
			break
		}
	}

	off := 0

	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)

		if sf.Type == rawType {
			continue
		}

		fv := v.Field(i)
		if !fv.CanSet() {
			continue
		}

		switch fv.Kind() {
		case reflect.Uint32:
			if len(ev.Payload) < off+4 {
				return nil, fmt.Errorf("DecodeRaw: short payload for uint32 field %q", sf.Name)
			}
			u := binary.NativeEndian.Uint32(ev.Payload[off : off+4])
			off += 4
			fv.SetUint(uint64(u))
		case reflect.Int32:
			if len(ev.Payload) < off+4 {
				return nil, fmt.Errorf("DecodeRaw: short payload for int32 field %q", sf.Name)
			}

			i := int32(0)
			r := bytes.NewReader(ev.Payload[off : off+4])
			err := binary.Read(r, binary.NativeEndian, &i)
			if err != nil {
				return nil, fmt.Errorf("DecodeRaw: bad payload for int32 field %q: %v", sf.Name, err)
			}
			off += 4
			fv.SetInt(int64(i))

		case reflect.String:
			if len(ev.Payload) < off+4 {
				return nil, fmt.Errorf("DecodeRaw: short payload for string size field %q", sf.Name)
			}
			size := int(binary.NativeEndian.Uint32(ev.Payload[off : off+4]))
			off += 4
			if len(ev.Payload) < off+size {
				return nil, fmt.Errorf("DecodeRaw: short payload for string field %q", sf.Name)
			}

			b := ev.Payload[off : off+size]
			off += size

			if b[len(b)-1] != 0 {
				return nil, fmt.Errorf("DecodeRaw: malformed string field %q without null terminator", sf.Name)
			}

			fv.SetString(string(b[:len(b)-1]))

			pad := (-size) & 3
			if len(ev.Payload) < off+pad {
				return nil, fmt.Errorf("DecodeRaw: short payload for string padding field %q", sf.Name)
			}
			off += pad

		default:
			return nil, fmt.Errorf("DecodeRaw: unsupported field type %s for field %q", fv.Kind(), sf.Name)
		}

	}
	e, ok := v.Interface().(Event)
	if !ok {
		return nil, fmt.Errorf("DecodeRaw: unexpected type %q, doesn't implement Raw()", t.Name())
	}
	return e, nil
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
			log.Printf("warn: %v", err)
			return rawEv, nil
		}
		switch e := ev.(type) {
		case WaylandDisplayDeleteID:
			c.UnregisterObject(e.Id)
			c.releaseID(e.Id)
			continue
		case WaylandDisplayError:
			return e, fmt.Errorf(
				"PollEvent: compositor sent fatal error: object_id=%d, code=%d, msg=%s",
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
	if _, err := c.Write(PackMessage(objectId, opcode, args...)); err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, fmt.Errorf("Write: error writing to socket: %v", err)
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
	if _, err := c.Write(PackMessage(objectId, opcode, args...)); err != nil {
		c.UnregisterObject(id)
		c.releaseID(id)
		return 0, fmt.Errorf("Write: error writing to socket: %v", err)
	}
	return id, nil
}
