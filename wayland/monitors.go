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
	scaleFactor := 0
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
			m.Transform = int(ev.Transform)
		case WaylandOutputMode:
			if ev.Flags&0x1 != 0 {
				m.Width = int(ev.Width)
				m.Height = int(ev.Height)
				m.Refresh = int(ev.Refresh)
			}
			// fmt.Printf("Mode: %+v\n", ev)
		case WaylandOutputDone:
			// fmt.Printf("Done: %+v\n", ev)
			if m.Width > 0 && m.Height > 0 {
				if scaleFactor > 0 {
					m.ScaledWidth = m.Width / scaleFactor
					m.ScaledHeight = m.Height / scaleFactor
				} else {
					m.ScaledWidth = m.Width
					m.ScaledHeight = m.Height
				}

				if m.ScaledWidth > 0 && m.ScaledHeight > 0 {
					sx := float64(m.Width) / float64(m.ScaledWidth)
					sy := float64(m.Height) / float64(m.ScaledHeight)
					m.Scale = (sx + sy) / 2
				}
			}
			if m.Scale == 0 {
				m.Scale = 1
			}
			return m, nil
		case WaylandOutputScale:
			scaleFactor = int(ev.Factor)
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

type outputState struct {
	outputID uint32
	xdgID    uint32

	logicalW int
	logicalH int

	haveLogicalPos  bool
	haveLogical     bool
	haveScaleFactor bool
	scaleFactor     int

	mon core.Monitor
}

func transformSwapsAxes(transform int) bool {
	switch transform {
	case 1, 3, 5, 7:
		return true
	default:
		return false
	}
}

func (s *outputState) recompute() {
	if s.haveLogical {
		lw, lh := s.logicalW, s.logicalH
		sw, sh := lw, lh
		if transformSwapsAxes(s.mon.Transform) {
			sw, sh = lh, lw
		}
		s.mon.ScaledWidth = sw
		s.mon.ScaledHeight = sh
	} else if s.mon.Width > 0 && s.mon.Height > 0 {
		if s.haveScaleFactor && s.scaleFactor > 0 {
			s.mon.ScaledWidth = s.mon.Width / s.scaleFactor
			s.mon.ScaledHeight = s.mon.Height / s.scaleFactor
		} else {
			s.mon.ScaledWidth = s.mon.Width
			s.mon.ScaledHeight = s.mon.Height
		}
	}

	if s.mon.Width > 0 && s.mon.Height > 0 && s.mon.ScaledWidth > 0 && s.mon.ScaledHeight > 0 {
		sx := float64(s.mon.Width) / float64(s.mon.ScaledWidth)
		sy := float64(s.mon.Height) / float64(s.mon.ScaledHeight)
		s.mon.Scale = (sx + sy) / 2
	}
	if s.mon.Scale == 0 {
		s.mon.Scale = 1
	}
}

func Monitors() (monitors []core.Monitor, err error) {
	conn, err := WaylandDial()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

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
	var xdgMgr *RegistryEntry
	for _, v := range registry {
		// fmt.Printf("%v\n", *v)
		if v.Interface == "wl_output" {
			registry_outputs = append(registry_outputs, *v)
		}
		if v.Interface == "zxdg_output_manager_v1" {
			xdgMgr = v
		}
	}

	sort.Slice(registry_outputs, func(i, j int) bool {
		return registry_outputs[i].Name < registry_outputs[j].Name
	})

	var xdgMgrID uint32
	if xdgMgr != nil {
		ver := xdgMgr.Version
		if ver > 3 {
			ver = 3
		}
		id, err := conn.SendNewID(registryID, 0, IZxdgOutputManagerV1, xdgMgr.Name, xdgMgr.Interface, ver)
		if err == nil {
			xdgMgrID = id
		}
	}

	states := make([]*outputState, 0, len(registry_outputs))
	byOutputID := map[uint32]*outputState{}
	byXdgID := map[uint32]*outputState{}

	for _, v := range registry_outputs {
		ver := v.Version
		if ver > 4 {
			ver = 4
		}
		outputID, err := conn.SendNewID(registryID, 0, IWlOutput, v.Name, v.Interface, ver)
		if err != nil {
			return nil, err
		}
		st := &outputState{
			outputID: outputID,
			mon: core.Monitor{
				DisplayID: uint(v.Name),
			},
		}
		states = append(states, st)
		byOutputID[outputID] = st

		if xdgMgrID != 0 {
			xdgID, err := conn.SendNewIDFront(xdgMgrID, 1, IZxdgOutputV1, outputID)
			if err == nil {
				st.xdgID = xdgID
				byXdgID[xdgID] = st
			}
		}
	}

	// Sync after binding outputs so initial output/xdg-output events are delivered.
	doneID, err := conn.SendNewID(WaylandDisplayID, 0, IWlCallback)
	if err != nil {
		return nil, err
	}

	for {
		ev, err := conn.PollEvent()
		if err != nil {
			return nil, err
		}

		switch ev := ev.(type) {
		case WaylandCallbackDone:
			if ev.SenderID == doneID {
				for _, st := range states {
					st.recompute()
					monitors = append(monitors, st.mon)
				}
				if len(monitors) > 0 {
					monitors[0].IsPrimary = true
				}
				return monitors, nil
			}
		case WaylandOutputGeometry:
			st := byOutputID[ev.SenderID]
			if st == nil {
				continue
			}
			if !st.haveLogicalPos {
				st.mon.X = int(ev.X)
				st.mon.Y = int(ev.Y)
			}
			st.mon.Transform = int(ev.Transform)
			st.recompute()
		case WaylandOutputMode:
			st := byOutputID[ev.SenderID]
			if st == nil {
				continue
			}
			if ev.Flags&0x1 != 0 {
				st.mon.Width = int(ev.Width)
				st.mon.Height = int(ev.Height)
				st.mon.Refresh = int(ev.Refresh)
				st.recompute()
			}
		case WaylandOutputScale:
			st := byOutputID[ev.SenderID]
			if st == nil {
				continue
			}
			st.scaleFactor = int(ev.Factor)
			st.haveScaleFactor = st.scaleFactor > 0
			st.recompute()
		case WaylandOutputName:
			st := byOutputID[ev.SenderID]
			if st == nil {
				continue
			}
			st.mon.Name = ev.Name
		case WaylandOutputDescription:
			st := byOutputID[ev.SenderID]
			if st == nil {
				continue
			}
			st.mon.Description = ev.Description
		case ZxdgOutputV1LogicalPosition:
			st := byXdgID[ev.SenderID]
			if st == nil {
				continue
			}
			st.mon.X = int(ev.X)
			st.mon.Y = int(ev.Y)
			st.haveLogicalPos = true
		case ZxdgOutputV1LogicalSize:
			st := byXdgID[ev.SenderID]
			if st == nil {
				continue
			}
			st.logicalW = int(ev.Width)
			st.logicalH = int(ev.Height)
			st.haveLogical = true
			st.recompute()
		default:
			// ignore
		}
	}
}
