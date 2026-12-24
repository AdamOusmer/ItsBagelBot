// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"math"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

const (
	minMirek = 153
	maxMirek = 500
)

type onState struct {
	On bool `json:"on"`
}

type dimming struct {
	Brightness float64 `json:"brightness"`
}

type point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type colorState struct {
	XY point `json:"xy"`
}

type mirekSchema struct {
	Min int `json:"mirek_minimum"`
	Max int `json:"mirek_maximum"`
}

type temperature struct {
	Mirek  *int         `json:"mirek"`
	Schema *mirekSchema `json:"mirek_schema,omitempty"`
}

type lightLooks struct {
	On               onState      `json:"on"`
	Dimming          *dimming     `json:"dimming,omitempty"`
	Color            *colorState  `json:"color,omitempty"`
	ColorTemperature *temperature `json:"color_temperature,omitempty"`
}

type recall struct {
	Action  string   `json:"action"`
	Dimming *dimming `json:"dimming,omitempty"`
}

type sceneRecall struct {
	Recall recall `json:"recall"`
}

// Some lights report 0 or 65535 as their limits.
func (s *mirekSchema) bounds() (coolest, warmest int) {
	if s == nil {
		return minMirek, maxMirek
	}
	return max(s.Min, minMirek), min(max(s.Max, minMirek), maxMirek)
}

func kelvinOf(mirek int) int { return 1_000_000 / mirek }

func mirekOf(kelvin int) *temperature {
	mirek := min(max(1_000_000/kelvin, minMirek), maxMirek)
	return &temperature{Mirek: &mirek}
}

func dimmed(brightness int) *dimming {
	if brightness <= 0 {
		return nil
	}
	return &dimming{Brightness: float64(brightness)}
}

func recallOf(req gossiprpc.Request) sceneRecall {
	return sceneRecall{Recall: recall{Action: "active", Dimming: dimmed(req.Brightness)}}
}

func lookOf(req gossiprpc.Request) lightLooks {
	if req.PowerOff {
		return lightLooks{}
	}
	look := lightLooks{On: onState{On: true}, Dimming: dimmed(req.Brightness)}
	switch {
	case req.Kelvin > 0:
		look.ColorTemperature = mirekOf(req.Kelvin)
	case req.KeepLook:
	case req.ColorRGB == 0:
		return lightLooks{}
	default:
		look.Color = &colorState{XY: xyOf(req.ColorRGB)}
	}
	return look
}

func (l lightResource) look() lightLooks {
	if l.On == nil || !l.On.On {
		return lightLooks{}
	}
	look := lightLooks{On: onState{On: true}, Dimming: l.Dimming}
	if l.ColorTemperature != nil && l.ColorTemperature.Mirek != nil {
		look.ColorTemperature = &temperature{Mirek: l.ColorTemperature.Mirek}
		return look
	}
	look.Color = l.Color
	return look
}

func xyOf(rgb int) point {
	r, g, b := linear(rgb>>16), linear(rgb>>8), linear(rgb)
	x := r*0.4124 + g*0.3576 + b*0.1805
	y := r*0.2126 + g*0.7152 + b*0.0722
	z := r*0.0193 + g*0.1192 + b*0.9505
	sum := x + y + z
	return point{X: round4(x / sum), Y: round4(y / sum)}
}

func linear(channel int) float64 {
	c := float64(channel&0xFF) / 255
	if c > 0.04045 {
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return c / 12.92
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
