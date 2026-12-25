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

import "context"

// Watch tells you when the monitor layout may have changed: a monitor came or
// went, or one changed its mode, scale, position or transform. It holds one
// connection to the display server open and costs nothing while nothing
// changes, so prefer it over calling [GetMonitors] on a timer.
//
// A value means "query again", not what changed, and changes that arrive
// before you read are merged into one. Every change after Watch returns is
// reported, so call Watch first and GetMonitors second to miss nothing.
//
// The channel closes when ctx ends or the connection is lost. Check ctx.Err to
// tell the two apart, and call Watch again to reconnect.
func Watch(ctx context.Context) (<-chan struct{}, error) {
	return WatchWith(ctx, Options{})
}

// WatchWith is [Watch] with a chosen backend. Options.Normalize has no effect.
func WatchWith(ctx context.Context, opt Options) (<-chan struct{}, error) {
	backend := opt.Backend
	if backend == "" {
		backend = BackendAuto
	}
	return watchBackend(ctx, backend)
}
