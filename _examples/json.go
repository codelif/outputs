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

//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/codelif/outputs"
)

type Vec2 struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type MonitorJson struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Position    Vec2    `json:"position"`
	Resolution  Vec2    `json:"resolution"`
	Scaled      Vec2    `json:"scaled_resolution"`
	Refresh     int     `json:"refresh_rate"`
	Scale       float64 `json:"scale"`
	Transform   string     `json:"transform"`
	IsPrimary   bool    `json:"is_primary"`
}

func main() {
	monitors, err := outputs.GetMonitors()
	if err != nil {
		log.Fatalln(err)
	}
	out := []MonitorJson{}

	for _, mon := range monitors {
		m := MonitorJson{
			ID:          mon.DisplayID,
			Name:        mon.Name,
			Description: mon.Description,
			Position: Vec2{
				X: mon.X,
				Y: mon.Y,
			},
			Resolution: Vec2{
				X: mon.Width,
				Y: mon.Height,
			},
			Scaled: Vec2{
				X: mon.ScaledWidth,
				Y: mon.ScaledHeight,
			},

			Refresh:   mon.Refresh,
			Scale:     mon.Scale,
			Transform: mon.Transform.String(),
			IsPrimary: mon.IsPrimary,
		}

		out = append(out, m)
	}

	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(string(b))
}
