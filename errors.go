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
	"errors"
	"fmt"
	"runtime"
	"strings"
)

var (
	// ErrNoBackend is returned when no supported display server is detected.
	ErrNoBackend = errors.New("outputs: no supported backend detected")

	// ErrNotImplemented is returned when the current platform has no
	// implementation yet.
	ErrNotImplemented = errors.New("outputs: backend not implemented")
)

type UnsupportedBackendError struct {
	Backend   Backend
	GOOS      string
	Supported []Backend
}

func (e *UnsupportedBackendError) Error() string {
	if e == nil {
		return "outputs: unsupported backend"
	}
	if e.GOOS == "" {
		e.GOOS = runtime.GOOS
	}
	return fmt.Sprintf(
		"outputs: backend %q is unsupported on %s (supported: %s)",
		e.Backend,
		e.GOOS,
		joinBackends(e.Supported),
	)
}

func newUnsupportedBackendError(backend Backend) error {
	return &UnsupportedBackendError{
		Backend:   backend,
		GOOS:      runtime.GOOS,
		Supported: ListBackends(),
	}
}

func joinBackends(backends []Backend) string {
	if len(backends) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(backends))
	for _, b := range backends {
		parts = append(parts, string(b))
	}
	return strings.Join(parts, ", ")
}
