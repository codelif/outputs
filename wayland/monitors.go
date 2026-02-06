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
	"sort"

	"github.com/codelif/outputs/core"
)

type RegistryEntry struct {
	Name      uint32
	Interface string
	Version   uint32
}

// assumes you have requested get_registry and sync on
// wl_display and calling this just after
func GetGlobals(c *Conn, doneID uint32) (map[uint32]*RegistryEntry, error) {
	res := map[uint32]*RegistryEntry{}
	for {
		ev, err := c.PollEvent()
		if err != nil {
			return nil, err
		}
		switch ev := ev.(type) {
		case WaylandCallbackDone:
			if ev.SenderID == doneID {
				return res, nil
			}
		case WaylandRegistryGlobal:
			res[ev.Name] = &RegistryEntry{ev.Name, ev.Iface, ev.Version}
		case WaylandRegistryGlobalRemove:
			delete(res, ev.Name)
		default:
			// e := ev.Raw()
			// fmt.Printf("object_id=%d, opcode=%d, payload=%x\n", e.SenderID, e.Opcode, e.Payload)
		}
	}
}

func GetOutput(c *Conn, outputID uint32) (core.Monitor, error) {
	m := core.Monitor{}
	// fmt.Printf("OutputID: %d\n", outputID)
	for {
		ev, err := c.PollEvent()
		if err != nil {
			return m, err
		}

		if ev.Raw().SenderID != outputID {
			continue
		}
		switch ev := ev.(type) {
		case WaylandOutputGeometry:
			// fmt.Printf("Geometry: %+v\n", ev)
			m.X = int(ev.X)
			m.Y = int(ev.Y)
		case WaylandOutputMode:
			if ev.Flags&0x1 != 0 {
				m.Width = int(ev.Width)
				m.Height = int(ev.Height)
				m.Refresh = int(ev.Refresh)
			}
			// fmt.Printf("Mode: %+v\n", ev)
		case WaylandOutputDone:
			// fmt.Printf("Done: %+v\n", ev)
			return m, nil
		case WaylandOutputScale:
			m.Scale = float64(ev.Factor)
			// fmt.Printf("Scale: %+v\n", ev)
		case WaylandOutputName:
			m.Name = ev.Name
			// fmt.Printf("Name: %+v\n", ev)
		case WaylandOutputDescription:
			m.Description = ev.Description
			// fmt.Printf("Description: %+v\n", ev)
		default:
			// e := ev.Raw()
			// fmt.Printf("object_id=%d, opcode=%d, payload=%x\n", e.SenderID, e.Opcode, e.Payload)
		}
	}
}

func Monitors() (monitors []core.Monitor, err error) {
	conn, err := WaylandDial()
	if err != nil {
		return nil, err
	}
	registryID, err := conn.SendNewID(WaylandDisplayID, 1, IWlRegistry)
	if err != nil {
		return nil, err
	}
	cID, err := conn.SendNewID(WaylandDisplayID, 0, IWlCallback)
	if err != nil {
		return nil, err
	}
	registry, err := GetGlobals(conn, cID)
	if err != nil {
		return nil, err
	}
	// fmt.Printf("Registry ID: %d\n", registryID)

	registry_outputs := []RegistryEntry{}
	for _, v := range registry {
		// fmt.Printf("%v\n", *v)
		if v.Interface == "wl_output" {
			registry_outputs = append(registry_outputs, *v)
		}
	}
	sort.Slice(registry_outputs, func(i, j int) bool {
		return registry_outputs[i].Name < registry_outputs[j].Name
	})

	// fmt.Printf("Outputs: %v\n", registry_outputs)
	for _, v := range registry_outputs {
		outputID, err := conn.SendNewID(registryID, 0, IWlOutput, v.Name, v.Interface, v.Version)
		if err != nil {
			return nil, err
		}
		m, err := GetOutput(conn, outputID)
		if err != nil {
			continue
		}
		m.DisplayID = uint(v.Name)
		monitors = append(monitors, m)
	}

	monitors[0].IsPrimary = true

	return monitors, nil
}
