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

package core

// Monitor describes a single output/monitor as reported by the active backend.
//
// Coordinate spaces and units:
//   - X/Y are the output's top-left position in global compositor coordinates.
//     These coordinates use the same unit as ScaledWidth/ScaledHeight.
//   - Width/Height are the current mode size in physical pixels.
//   - ScaledWidth/ScaledHeight are the size in compositor logical coordinates
//     (i.e. the size surfaces are laid out in).
//   - Refresh is the refresh rate in milli-Hz.
//   - Scale is the approximate ratio between physical pixels and logical
//     coordinates (e.g. 2.0 on a 2x scaled output).
//   - Transform describes the output orientation.
type Monitor struct {
	DisplayID   uint
	Name        string
	Description string
	X, Y        int

	// Width/Height represent the output mode size in physical pixels.
	Width  int
	Height int

	// ScaledWidth/ScaledHeight represent the output size in compositor logical
	// coordinates
	ScaledWidth  int
	ScaledHeight int

	Refresh   int // in mHz
	Scale     float64
	Transform Transform
	IsPrimary bool
}
