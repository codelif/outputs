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

package outputs

import (
	"context"
	"errors"
	"slices"

	"github.com/codelif/outputs/internal/wayland"
	"github.com/codelif/outputs/internal/x11"
)

func watchBackend(ctx context.Context, backend Backend) (<-chan struct{}, error) {
	switch backend {
	case BackendAuto:
		return watchAuto(ctx)
	case BackendWayland:
		return wayland.Watch(ctx)
	case BackendX11:
		return x11.Watch(ctx)
	default:
		return nil, newUnsupportedBackendError(backend)
	}
}

// watchAuto picks a backend the way getMonitorsAuto does
func watchAuto(ctx context.Context) (<-chan struct{}, error) {
	available := AvailableBackends()
	var errWayland error
	if slices.Contains(available, BackendWayland) {
		ch, err := wayland.Watch(ctx)
		if err == nil {
			return ch, nil
		}
		errWayland = err
	}
	if slices.Contains(available, BackendX11) {
		ch, err := x11.Watch(ctx)
		if err == nil {
			return ch, nil
		}
		return nil, errors.Join(errWayland, err)
	}
	if errWayland != nil {
		return nil, errWayland
	}
	return nil, ErrNoBackend
}
