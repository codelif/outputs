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

type Event interface {
	Raw() RawEvent
}

type RawEvent struct {
	SenderID uint32
	Opcode   uint16
	Payload  []byte
}

func (e RawEvent) Raw() RawEvent { return e }

type WaylandDisplayError struct {
	ObjectId uint32
	Code     uint32
	Message  string

	RawEvent
}
type WaylandDisplayDeleteID struct {
	Id uint32

	RawEvent
}

type WaylandCallbackDone struct {
	CallbackData uint32

	RawEvent
}

type WaylandRegistryGlobal struct {
	Name    uint32
	Iface   string
	Version uint32

	RawEvent
}

type WaylandRegistryGlobalRemove struct {
	Name uint32

	RawEvent
}

type WaylandOutputGeometry struct {
	X              int32
	Y              int32
	PhysicalWidth  int32
	PhysicalHeight int32
	Subpixel       int32
	Make           string
	Model          string
	Transform      int32

	RawEvent
}

type WaylandOutputMode struct {
	Flags   uint32
	Width   int32
	Height  int32
	Refresh int32

	RawEvent
}

type WaylandOutputDone struct {
	RawEvent
}

type WaylandOutputScale struct {
	Factor int32

	RawEvent
}

type WaylandOutputName struct {
	Name string

	RawEvent
}

type WaylandOutputDescription struct {
	Description string

	RawEvent
}

type ZxdgOutputV1LogicalPosition struct {
	X int32
	Y int32

	RawEvent
}

type ZxdgOutputV1LogicalSize struct {
	Width  int32
	Height int32

	RawEvent
}

type ZxdgOutputV1Done struct {
	RawEvent
}

type ZxdgOutputV1Name struct {
	Name string

	RawEvent
}

type ZxdgOutputV1Description struct {
	Description string

	RawEvent
}
