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
	"encoding/binary"
	"fmt"
	"io"
)

const WaylandHeaderSize = 8

func PackMessage(objectId uint32, opcode uint16, args ...any) []byte {
	payload := PackPayload(args...)
	size := WaylandHeaderSize + len(payload)
	msg := make([]byte, size)

	// wayland headers are made up of 2 32-bit words (8 bytes)
	// first word is the object id
	// second word is made up of 2 of 16-bit,
	// upper 16 is the opcode and lower is the message size
	// messages are in native endianness
	binary.NativeEndian.PutUint32(msg[:4], objectId)
	word2 := (uint32(size) << 16) | uint32(opcode)
	binary.NativeEndian.PutUint32(msg[4:], word2)

	copy(msg[WaylandHeaderSize:], payload)
	return msg
}

// not the most efficient using reflection
// and dynamic arrays but we are not concerned
// since its not designed to be used in very
// high performance systems
// (hopefully :fingers_crossed:)
func PackPayload(args ...any) []byte {
	payload := []byte{}
	for _, arg := range args {
		switch v := arg.(type) {
		case uint32:
			payload = binary.NativeEndian.AppendUint32(payload, v)
		case string:
			size := len(v) + 1
			payload = binary.NativeEndian.AppendUint32(payload, uint32(size))
			payload = append(payload, []byte(v)...)
			// calculates padding bytes needed to align to 4 bytes
			// adds 1 because of null terminator
			pad := (-size)&3 + 1
			payload = append(payload, make([]byte, pad)...)

		default:
			// we only support a few types relevant to
			// getting output information from the server
			panic("PackPayload: unsupported type")
		}
	}

	return payload
}

func UnpackMessage(msg []byte) (ev RawEvent) {
	ev.SenderID = binary.NativeEndian.Uint32(msg[:4])
	word2 := binary.NativeEndian.Uint32(msg[4:8])
	ev.Opcode = uint16(word2 & 0xffff)
	ev.Payload = msg[8:]
	return ev
}

func ReadMessage(r io.Reader) ([]byte, error) {
	header := make([]byte, WaylandHeaderSize)
	_, err := io.ReadFull(r, header)
	if err != nil {
		return nil, fmt.Errorf("ReadMessage: error reading header: %v", err)
	}
	size := binary.NativeEndian.Uint32(header[4:8]) >> 16
	if size < WaylandHeaderSize {
		return nil, fmt.Errorf("ReadMessage: bad size %d", size)
	}
	payload := make([]byte, size-WaylandHeaderSize)
	_, err = io.ReadFull(r, payload)
	if err != nil {
		return nil, fmt.Errorf("ReadMessage: error reading payload: %v", err)
	}

	return append(header, payload...), nil
}
