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

package outputs

import (
	"sort"

	"github.com/codelif/outputs/internal/core"
)

type Monitor = core.Monitor
type Transform = core.Transform

const (
	TransformNormal     = core.TransformNormal
	Transform90         = core.Transform90
	Transform180        = core.Transform180
	Transform270        = core.Transform270
	TransformFlipped    = core.TransformFlipped
	TransformFlipped90  = core.TransformFlipped90
	TransformFlipped180 = core.TransformFlipped180
	TransformFlipped270 = core.TransformFlipped270
)

// Backend selects the implementation used to query monitor information.
//
// BackendAuto uses platform-appropriate auto detection
type Backend string

const (
	BackendAuto    Backend = "auto"
	BackendWayland Backend = "wayland"
	BackendX11     Backend = "x11"
	BackendWindows Backend = "windows"
	BackendDarwin  Backend = "darwin"
)

// Normalize controls optional post-processing of the backend monitor list.
//
// The zero value means the default normalization is applied.
type Normalize uint32

const (
	// NormalizeNone disables all normalization.
	NormalizeNone Normalize = 1 << iota

	// NormalizeForceOnePrimary ensures exactly one monitor is marked primary.
	NormalizeForceOnePrimary

	// NormalizeStableSort applies a deterministic stable ordering.
	NormalizeStableSort

	// NormalizeInferScale infers Scale for monitors where it is missing/invalid.
	NormalizeInferScale
)

const defaultNormalize = NormalizeForceOnePrimary | NormalizeStableSort | NormalizeInferScale

type Options struct {
	Backend   Backend
	Normalize Normalize
}

func GetMonitors() ([]Monitor, error) {
	return GetMonitorsWith(Options{})
}

func GetMonitorsWith(opt Options) ([]Monitor, error) {
	backend := opt.Backend
	if backend == "" {
		backend = BackendAuto
	}

	monitors, err := getMonitorsBackend(backend)
	if err != nil {
		return nil, err
	}

	flags := opt.Normalize
	if flags == 0 {
		flags = defaultNormalize
	}
	normalizeMonitors(monitors, flags)
	return monitors, nil
}

func normalizeMonitors(monitors []Monitor, flags Normalize) {
	if len(monitors) == 0 {
		return
	}
	if flags&NormalizeNone != 0 {
		return
	}

	if flags&NormalizeInferScale != 0 {
		inferScale(monitors)
	}

	needSort := flags&NormalizeStableSort != 0
	needPrimary := flags&NormalizeForceOnePrimary != 0

	if needSort {
		stableSortMonitors(monitors)
	}
	if needPrimary {
		forceOnePrimary(monitors)
		if needSort {
			stableSortMonitors(monitors)
		}
	}
}

func inferScale(monitors []Monitor) {
	for i := range monitors {
		m := &monitors[i]
		if m.Scale > 0 {
			continue
		}
		if m.Width > 0 && m.Height > 0 && m.ScaledWidth > 0 && m.ScaledHeight > 0 {
			sx := float64(m.Width) / float64(m.ScaledWidth)
			sy := float64(m.Height) / float64(m.ScaledHeight)
			m.Scale = (sx + sy) / 2
		}
		if m.Scale <= 0 {
			m.Scale = 1
		}
	}
}

func forceOnePrimary(monitors []Monitor) {
	if len(monitors) == 0 {
		return
	}

	primaryIdx := -1
	for i := range monitors {
		if monitors[i].IsPrimary {
			primaryIdx = i
			break
		}
	}
	if primaryIdx == -1 {
		primaryIdx = 0
	}

	for i := range monitors {
		monitors[i].IsPrimary = i == primaryIdx
	}
}

func stableSortMonitors(monitors []Monitor) {
	sort.SliceStable(monitors, func(i, j int) bool {
		a := monitors[i]
		b := monitors[j]
		if a.IsPrimary != b.IsPrimary {
			return a.IsPrimary
		}
		if a.X != b.X {
			return a.X < b.X
		}
		if a.Y != b.Y {
			return a.Y < b.Y
		}
		if a.DisplayID != b.DisplayID {
			return a.DisplayID < b.DisplayID
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Description < b.Description
	})
}
