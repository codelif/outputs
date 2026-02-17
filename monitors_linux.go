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

package outputs

import (
	"fmt"
	"os"
	"strings"

	"github.com/codelif/outputs/wayland"
)

func getMonitors() ([]Monitor, error) {
	waylandDisplay := os.Getenv("WAYLAND_DISPLAY")
	waylandSocket := os.Getenv("WAYLAND_SOCKET")
	sessionType := os.Getenv("XDG_SESSION_TYPE")

	hasWayland := waylandDisplay != "" || waylandSocket != "" || strings.EqualFold(sessionType, "wayland")
	hasX11 := os.Getenv("DISPLAY") != ""

	// Prefer Wayland even if X11 is also present (Xwayland).
	if hasWayland {
		mons, err := wayland.Monitors()
		if err == nil {
			return mons, nil
		}
		if hasX11 {
			return nil, fmt.Errorf("outputs: wayland backend failed: %w; x11 present but %w", err, ErrX11NotImplemented)
		}
		return nil, fmt.Errorf("outputs: wayland backend failed: %w", err)
	}

	if hasX11 {
		return nil, ErrX11NotImplemented
	}

	return nil, ErrNoBackend
}
