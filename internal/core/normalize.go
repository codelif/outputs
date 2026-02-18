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

// NormalizeMonitors enforces basic Monitor invariants across backends.
func NormalizeMonitors(monitors []Monitor) {
	if len(monitors) == 0 {
		return
	}

	for i := range monitors {
		m := &monitors[i]

		if m.Width > 0 && m.Height > 0 {
			if m.ScaledWidth <= 0 {
				m.ScaledWidth = m.Width
			}
			if m.ScaledHeight <= 0 {
				m.ScaledHeight = m.Height
			}
		}

		if m.Scale <= 0 {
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

	primaryIdx := -1
	for i := range monitors {
		if monitors[i].IsPrimary {
			primaryIdx = i
			break
		}
	}

	if primaryIdx == -1 {
		monitors[0].IsPrimary = true
		return
	}

	for i := range monitors {
		if i != primaryIdx {
			monitors[i].IsPrimary = false
		}
	}
}
