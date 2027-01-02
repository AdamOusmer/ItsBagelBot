// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package outgress

type Clip struct {
	Title    string  `json:"title,omitempty"`
	Clipper  string  `json:"clipper,omitempty"`
	Duration float64 `json:"duration,omitempty"`
	Reply    string  `json:"reply,omitempty"`
	Quiet    bool    `json:"quiet,omitempty"`
}

type ChannelField string

const (
	FieldTitle ChannelField = "title"
	FieldGame  ChannelField = "game"
	FieldTags  ChannelField = "tags"
)

type ChannelUpdate struct {
	Field  ChannelField `json:"field"`
	Value  string       `json:"value,omitempty"`
	Locale string       `json:"locale,omitempty"`
	User   string       `json:"user,omitempty"`
}

type StreamMarker struct {
	Description string `json:"description,omitempty"`
	Locale      string `json:"locale,omitempty"`
	User        string `json:"user,omitempty"`
	Quiet       bool   `json:"quiet,omitempty"`
}

type Commercial struct {
	Length int    `json:"length"`
	Locale string `json:"locale,omitempty"`
	User   string `json:"user,omitempty"`
	Quiet  bool   `json:"quiet,omitempty"`
}

// Stored in module configs and recipes; RedeemStatus maps it to the status Twitch expects.
const (
	RedeemFulfill = "fulfill"
	RedeemCancel  = "cancel"
	RedeemLeave   = "leave"
)

func RedeemStatus(resolution string) (string, bool) {
	switch resolution {
	case RedeemFulfill:
		return RedemptionFulfilled, true
	case RedeemCancel:
		return RedemptionCanceled, true
	}
	return "", false
}
