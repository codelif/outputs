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

type Interface struct {
	Name   string
	Events map[uint16]Event
}

var IWlDisplay = &Interface{
	Name: "wl_display",
	Events: map[uint16]Event{
		0: WaylandDisplayError{},
		1: WaylandDisplayDeleteID{},
	},
}

var IWlRegistry = &Interface{
	Name: "wl_registry",
	Events: map[uint16]Event{
		0: WaylandRegistryGlobal{},
		1: WaylandRegistryGlobalRemove{},
	},
}

var IWlCallback = &Interface{
	Name: "wl_callback",
	Events: map[uint16]Event{
		0: WaylandCallbackDone{},
	},
}

var IWlOutput = &Interface{
	Name: "wl_output",
	Events: map[uint16]Event{
		0: WaylandOutputGeometry{},
		1: WaylandOutputMode{},
		2: WaylandOutputDone{},
		3: WaylandOutputScale{},
		4: WaylandOutputName{},
		5: WaylandOutputDescription{},
	},
}

var IZxdgOutputManagerV1 = &Interface{
	Name:   "zxdg_output_manager_v1",
	Events: map[uint16]Event{},
}

var IZxdgOutputV1 = &Interface{
	Name: "zxdg_output_v1",
	Events: map[uint16]Event{
		0: ZxdgOutputV1LogicalPosition{},
		1: ZxdgOutputV1LogicalSize{},
		2: ZxdgOutputV1Done{},
		3: ZxdgOutputV1Name{},
		4: ZxdgOutputV1Description{},
	},
}
