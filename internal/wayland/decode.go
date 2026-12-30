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
	"encoding/binary"
	"fmt"
)

type payloadDecoder struct {
	evName string
	b      []byte
	off    int
}

func newPayloadDecoder(ev RawEvent, evName string) payloadDecoder {
	return payloadDecoder{evName: evName, b: ev.Payload}
}

func (d *payloadDecoder) need(n int, what string) error {
	if len(d.b) < d.off+n {
		return fmt.Errorf("wayland: decode %s: short payload for %s", d.evName, what)
	}
	return nil
}

func (d *payloadDecoder) u32(what string) (uint32, error) {
	if err := d.need(4, what); err != nil {
		return 0, err
	}
	u := binary.NativeEndian.Uint32(d.b[d.off : d.off+4])
	d.off += 4
	return u, nil
}

func (d *payloadDecoder) i32(what string) (int32, error) {
	u, err := d.u32(what)
	if err != nil {
		return 0, err
	}
	return int32(u), nil
}

func (d *payloadDecoder) str(what string) (string, error) {
	if err := d.need(4, what+" size"); err != nil {
		return "", err
	}
	size := int(binary.NativeEndian.Uint32(d.b[d.off : d.off+4]))
	d.off += 4
	if size == 0 {
		return "", fmt.Errorf("wayland: decode %s: invalid string size 0 for %s", d.evName, what)
	}
	if err := d.need(size, what); err != nil {
		return "", err
	}
	b := d.b[d.off : d.off+size]
	d.off += size
	if b[len(b)-1] != 0 {
		return "", fmt.Errorf("wayland: decode %s: malformed string for %s (missing null terminator)", d.evName, what)
	}

	pad := (-size) & 3
	if err := d.need(pad, what+" padding"); err != nil {
		return "", err
	}
	d.off += pad

	return string(b[:len(b)-1]), nil
}

func decodeWaylandDisplayError(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_display.error")
	objectID, err := d.u32("object_id")
	if err != nil {
		return nil, err
	}
	code, err := d.u32("code")
	if err != nil {
		return nil, err
	}
	message, err := d.str("message")
	if err != nil {
		return nil, err
	}
	return WaylandDisplayError{ObjectId: objectID, Code: code, Message: message, RawEvent: ev}, nil
}

func decodeWaylandDisplayDeleteID(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_display.delete_id")
	id, err := d.u32("id")
	if err != nil {
		return nil, err
	}
	return WaylandDisplayDeleteID{Id: id, RawEvent: ev}, nil
}

func decodeWaylandCallbackDone(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_callback.done")
	callbackData, err := d.u32("callback_data")
	if err != nil {
		return nil, err
	}
	return WaylandCallbackDone{CallbackData: callbackData, RawEvent: ev}, nil
}

func decodeWaylandRegistryGlobal(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_registry.global")
	name, err := d.u32("name")
	if err != nil {
		return nil, err
	}
	iface, err := d.str("interface")
	if err != nil {
		return nil, err
	}
	version, err := d.u32("version")
	if err != nil {
		return nil, err
	}
	return WaylandRegistryGlobal{Name: name, Iface: iface, Version: version, RawEvent: ev}, nil
}

func decodeWaylandRegistryGlobalRemove(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_registry.global_remove")
	name, err := d.u32("name")
	if err != nil {
		return nil, err
	}
	return WaylandRegistryGlobalRemove{Name: name, RawEvent: ev}, nil
}

func decodeWaylandOutputGeometry(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_output.geometry")
	x, err := d.i32("x")
	if err != nil {
		return nil, err
	}
	y, err := d.i32("y")
	if err != nil {
		return nil, err
	}
	physW, err := d.i32("physical_width")
	if err != nil {
		return nil, err
	}
	physH, err := d.i32("physical_height")
	if err != nil {
		return nil, err
	}
	subpixel, err := d.i32("subpixel")
	if err != nil {
		return nil, err
	}
	make, err := d.str("make")
	if err != nil {
		return nil, err
	}
	model, err := d.str("model")
	if err != nil {
		return nil, err
	}
	transform, err := d.i32("transform")
	if err != nil {
		return nil, err
	}
	return WaylandOutputGeometry{
		X:              x,
		Y:              y,
		PhysicalWidth:  physW,
		PhysicalHeight: physH,
		Subpixel:       subpixel,
		Make:           make,
		Model:          model,
		Transform:      transform,
		RawEvent:       ev,
	}, nil
}

func decodeWaylandOutputMode(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_output.mode")
	flags, err := d.u32("flags")
	if err != nil {
		return nil, err
	}
	w, err := d.i32("width")
	if err != nil {
		return nil, err
	}
	h, err := d.i32("height")
	if err != nil {
		return nil, err
	}
	refresh, err := d.i32("refresh")
	if err != nil {
		return nil, err
	}
	return WaylandOutputMode{Flags: flags, Width: w, Height: h, Refresh: refresh, RawEvent: ev}, nil
}

func decodeWaylandOutputDone(ev RawEvent) (Event, error) {
	return WaylandOutputDone{RawEvent: ev}, nil
}

func decodeWaylandOutputScale(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_output.scale")
	f, err := d.i32("factor")
	if err != nil {
		return nil, err
	}
	return WaylandOutputScale{Factor: f, RawEvent: ev}, nil
}

func decodeWaylandOutputName(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_output.name")
	name, err := d.str("name")
	if err != nil {
		return nil, err
	}
	return WaylandOutputName{Name: name, RawEvent: ev}, nil
}

func decodeWaylandOutputDescription(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "wl_output.description")
	desc, err := d.str("description")
	if err != nil {
		return nil, err
	}
	return WaylandOutputDescription{Description: desc, RawEvent: ev}, nil
}

func decodeZxdgOutputV1LogicalPosition(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "zxdg_output_v1.logical_position")
	x, err := d.i32("x")
	if err != nil {
		return nil, err
	}
	y, err := d.i32("y")
	if err != nil {
		return nil, err
	}
	return ZxdgOutputV1LogicalPosition{X: x, Y: y, RawEvent: ev}, nil
}

func decodeZxdgOutputV1LogicalSize(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "zxdg_output_v1.logical_size")
	w, err := d.i32("width")
	if err != nil {
		return nil, err
	}
	h, err := d.i32("height")
	if err != nil {
		return nil, err
	}
	return ZxdgOutputV1LogicalSize{Width: w, Height: h, RawEvent: ev}, nil
}

func decodeZxdgOutputV1Done(ev RawEvent) (Event, error) {
	return ZxdgOutputV1Done{RawEvent: ev}, nil
}

func decodeZxdgOutputV1Name(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "zxdg_output_v1.name")
	name, err := d.str("name")
	if err != nil {
		return nil, err
	}
	return ZxdgOutputV1Name{Name: name, RawEvent: ev}, nil
}

func decodeZxdgOutputV1Description(ev RawEvent) (Event, error) {
	d := newPayloadDecoder(ev, "zxdg_output_v1.description")
	desc, err := d.str("description")
	if err != nil {
		return nil, err
	}
	return ZxdgOutputV1Description{Description: desc, RawEvent: ev}, nil
}
