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

type EventDecoder func(RawEvent) (Event, error)

type Interface struct {
	Name   string
	Events map[uint16]EventDecoder
}

var IWlDisplay = &Interface{
	Name: "wl_display",
	Events: map[uint16]EventDecoder{
		0: decodeWaylandDisplayError,
		1: decodeWaylandDisplayDeleteID,
	},
}

var IWlRegistry = &Interface{
	Name: "wl_registry",
	Events: map[uint16]EventDecoder{
		0: decodeWaylandRegistryGlobal,
		1: decodeWaylandRegistryGlobalRemove,
	},
}

var IWlCallback = &Interface{
	Name: "wl_callback",
	Events: map[uint16]EventDecoder{
		0: decodeWaylandCallbackDone,
	},
}

var IWlOutput = &Interface{
	Name: "wl_output",
	Events: map[uint16]EventDecoder{
		0: decodeWaylandOutputGeometry,
		1: decodeWaylandOutputMode,
		2: decodeWaylandOutputDone,
		3: decodeWaylandOutputScale,
		4: decodeWaylandOutputName,
		5: decodeWaylandOutputDescription,
	},
}

var IZxdgOutputManagerV1 = &Interface{
	Name:   "zxdg_output_manager_v1",
	Events: map[uint16]EventDecoder{},
}

var IZxdgOutputV1 = &Interface{
	Name: "zxdg_output_v1",
	Events: map[uint16]EventDecoder{
		0: decodeZxdgOutputV1LogicalPosition,
		1: decodeZxdgOutputV1LogicalSize,
		2: decodeZxdgOutputV1Done,
		3: decodeZxdgOutputV1Name,
		4: decodeZxdgOutputV1Description,
	},
}
