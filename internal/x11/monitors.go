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

package x11

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/codelif/outputs/internal/core"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"
)

type screenResources struct {
	ConfigTimestamp xproto.Timestamp
	Outputs         []randr.Output
	Modes           []randr.ModeInfo
}

func getScreenResources(X *xgb.Conn, root xproto.Window) (screenResources, error) {
	cur, err := randr.GetScreenResourcesCurrent(X, root).Reply()
	if err == nil {
		return screenResources{
			ConfigTimestamp: cur.ConfigTimestamp,
			Outputs:         cur.Outputs,
			Modes:           cur.Modes,
		}, nil
	}
	res, err2 := randr.GetScreenResources(X, root).Reply()
	if err2 != nil {
		return screenResources{}, errors.Join(
			fmt.Errorf("x11: randr get screen resources current: %w", err),
			fmt.Errorf("x11: randr get screen resources: %w", err2),
		)
	}
	return screenResources{
		ConfigTimestamp: res.ConfigTimestamp,
		Outputs:         res.Outputs,
		Modes:           res.Modes,
	}, nil
}

func internAtom(X *xgb.Conn, name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(X, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}

func outputName(info *randr.GetOutputInfoReply) string {
	if info == nil {
		return ""
	}

	n := int(info.NameLen)
	if n <= 0 {
		n = len(info.Name)
	}
	if n > len(info.Name) {
		n = len(info.Name)
	}

	name := string(info.Name[:n])
	name = strings.TrimRight(name, "\x00")
	return name
}

func findModeInfo(modes []randr.ModeInfo, id uint32) (randr.ModeInfo, bool) {
	for _, mi := range modes {
		if mi.Id == id {
			return mi, true
		}
	}
	return randr.ModeInfo{}, false
}

func modeRefreshMilliHz(mi randr.ModeInfo) int {
	denom := uint64(mi.Htotal) * uint64(mi.Vtotal)
	if mi.DotClock == 0 || denom == 0 {
		return 0
	}

	dotHz := uint64(mi.DotClock)
	// RandR dot clock is typically in Hz, but some stacks report kHz.
	if dotHz < 1_000_000 {
		dotHz *= 1000
	}

	numer := dotHz * 1000
	if mi.ModeFlags&randr.ModeFlagInterlace != 0 {
		numer *= 2
	}

	mHz := (numer + denom/2) / denom
	if mHz == 0 {
		return 0
	}
	return int(mHz)
}

func edidEISAID(edid128 []byte) string {
	if len(edid128) < 10 {
		return ""
	}
	v := binary.BigEndian.Uint16(edid128[8:10])
	// EDID manufacturer is 3x 5-bit packed letters.
	a := byte((v >> 10) & 0x1F)
	b := byte((v >> 5) & 0x1F)
	c := byte(v & 0x1F)
	if a == 0 || b == 0 || c == 0 {
		return ""
	}
	return string([]byte{a + 'A' - 1, b + 'A' - 1, c + 'A' - 1})
}

func edidMonitorName(edid []byte) string {
	if len(edid) < 128 {
		return ""
	}

	b := edid[:128]
	for i := range 4 {
		off := 54 + (i * 18)
		if off+18 > len(b) {
			break
		}
		d := b[off : off+18]
		// Detailed timing descriptors have non-zero pixel clock; monitor descriptors use 0.
		if d[0] != 0x00 || d[1] != 0x00 {
			continue
		}
		if d[3] != 0xFC {
			continue
		}
		text := d[5:18]
		if idx := bytes.IndexByte(text, '\n'); idx >= 0 {
			text = text[:idx]
		}
		s := strings.TrimSpace(string(text))
		if s != "" {
			return s
		}
	}

	mfg := edidEISAID(b)
	prod := binary.LittleEndian.Uint16(b[10:12])
	if mfg == "" && prod == 0 {
		return ""
	}
	if mfg != "" && prod != 0 {
		return fmt.Sprintf("%s %04x", mfg, prod)
	}
	if mfg != "" {
		return mfg
	}
	return fmt.Sprintf("%04x", prod)
}

func outputDescriptionFromEDID(X *xgb.Conn, output randr.Output, edidAtoms []xproto.Atom) string {
	for _, atom := range edidAtoms {
		prop, err := randr.GetOutputProperty(X, output, atom, xproto.AtomAny, 0, 1024, false, false).Reply()
		if err != nil {
			continue
		}
		if prop.Format != 8 || prop.NumItems == 0 || len(prop.Data) == 0 {
			continue
		}
		dataLen := min(int(prop.NumItems), len(prop.Data))
		name := edidMonitorName(prop.Data[:dataLen])
		if name != "" {
			return name
		}
	}
	return ""
}

type mat2 struct {
	a, b, c, d int
}

func matMul(x, y mat2) mat2 {
	return mat2{
		a: x.a*y.a + x.b*y.c,
		b: x.a*y.b + x.b*y.d,
		c: x.c*y.a + x.d*y.c,
		d: x.c*y.b + x.d*y.d,
	}
}

func rotMat(rot uint16) mat2 {
	switch rot {
	case randr.RotationRotate90:
		// 90 degrees counter-clockwise.
		return mat2{a: 0, b: -1, c: 1, d: 0}
	case randr.RotationRotate180:
		return mat2{a: -1, b: 0, c: 0, d: -1}
	case randr.RotationRotate270:
		return mat2{a: 0, b: 1, c: -1, d: 0}
	default:
		return mat2{a: 1, b: 0, c: 0, d: 1}
	}
}

func randrRotationToTransform(rotation uint16) core.Transform {
	rot := rotation & (randr.RotationRotate0 | randr.RotationRotate90 | randr.RotationRotate180 | randr.RotationRotate270)
	R := rotMat(rot)

	F := mat2{a: 1, b: 0, c: 0, d: 1}
	if rotation&randr.RotationReflectX != 0 {
		F = matMul(mat2{a: 1, b: 0, c: 0, d: -1}, F)
	}
	if rotation&randr.RotationReflectY != 0 {
		F = matMul(mat2{a: -1, b: 0, c: 0, d: 1}, F)
	}

	T := matMul(F, R)
	Fy := mat2{a: -1, b: 0, c: 0, d: 1}
	for t := range 8 {
		var Tw mat2
		if t < 4 {
			Tw = rotMat([]uint16{randr.RotationRotate0, randr.RotationRotate90, randr.RotationRotate180, randr.RotationRotate270}[t])
		} else {
			Tw = matMul(rotMat([]uint16{randr.RotationRotate0, randr.RotationRotate90, randr.RotationRotate180, randr.RotationRotate270}[t-4]), Fy)
		}
		if Tw == T {
			return core.Transform(t)
		}
	}
	return core.TransformNormal
}

// Monitors returns the current RandR output layout.
func Monitors() ([]core.Monitor, error) {
	X, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("x11: connect: %w", err)
	}
	defer X.Close()

	if err := randr.Init(X); err != nil {
		return nil, fmt.Errorf("x11: randr init: %w", err)
	}

	root := xproto.Setup(X).DefaultScreen(X).Root
	res, err := getScreenResources(X, root)
	if err != nil {
		return nil, err
	}

	primary := randr.Output(0)
	if pr, err := randr.GetOutputPrimary(X, root).Reply(); err == nil {
		primary = pr.Output
	}

	edidAtoms := make([]xproto.Atom, 0, 2)
	for _, n := range []string{"EDID", "EDID_DATA"} {
		at, err := internAtom(X, n)
		if err == nil && at != 0 {
			edidAtoms = append(edidAtoms, at)
		}
	}

	monitors := make([]core.Monitor, 0, len(res.Outputs))
	var lastErr error

	for _, output := range res.Outputs {
		outInfo, err := randr.GetOutputInfo(X, output, res.ConfigTimestamp).Reply()
		if err != nil {
			lastErr = fmt.Errorf("x11: randr get output info: %w", err)
			continue
		}
		if outInfo.Connection != randr.ConnectionConnected {
			continue
		}
		if outInfo.Crtc == 0 {
			continue
		}

		crtcInfo, err := randr.GetCrtcInfo(X, outInfo.Crtc, res.ConfigTimestamp).Reply()
		if err != nil {
			lastErr = fmt.Errorf("x11: randr get crtc info: %w", err)
			continue
		}

		m := core.Monitor{
			DisplayID: uint(output),
			Name:      outputName(outInfo),
			X:         int(crtcInfo.X),
			Y:         int(crtcInfo.Y),
			Width:     int(crtcInfo.Width),
			Height:    int(crtcInfo.Height),
			// X11 doesn't expose compositor scaling like Wayland.
			ScaledWidth:  int(crtcInfo.Width),
			ScaledHeight: int(crtcInfo.Height),
			Scale:        1,
			Transform:    randrRotationToTransform(crtcInfo.Rotation),
			IsPrimary:    output == primary,
		}

		m.Description = outputDescriptionFromEDID(X, output, edidAtoms)
		if m.Description == "" {
			m.Description = m.Name
		}

		if mi, ok := findModeInfo(res.Modes, uint32(crtcInfo.Mode)); ok {
			m.Refresh = modeRefreshMilliHz(mi)
		}

		monitors = append(monitors, m)
	}

	if len(monitors) == 0 && lastErr != nil {
		return nil, lastErr
	}
	sort.SliceStable(monitors, func(i, j int) bool {
		if monitors[i].IsPrimary != monitors[j].IsPrimary {
			return monitors[i].IsPrimary
		}
		if monitors[i].X != monitors[j].X {
			return monitors[i].X < monitors[j].X
		}
		if monitors[i].Y != monitors[j].Y {
			return monitors[i].Y < monitors[j].Y
		}
		return monitors[i].DisplayID < monitors[j].DisplayID
	})

	return monitors, nil
}
