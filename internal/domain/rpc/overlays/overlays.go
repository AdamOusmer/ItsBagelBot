// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overlaysrpc

import (
	"errors"
	"regexp"
	"slices"

	"ItsBagelBot/internal/domain/rpc"
)

const (
	PoweredGetSubject    = "rpc.overlays.powered.get"
	PoweredSaveSubject   = "rpc.overlays.powered.save"
	PoweredRotateSubject = "rpc.overlays.powered.rotate"

	OwnerPoweredByTokenSubject = "rpc.internal.overlays.powered.by_token"

	PoweredResolveSubject = "rpc.internal.projector.overlays.powered.resolve"

	PoweredURLPrefix = "https://overlay.itsbagelbot.com/powered#"
)

const (
	MinEveryMinutes     = 5
	MaxEveryMinutes     = 120
	DefaultEveryMinutes = 15
	MinShowSeconds      = 6
	MaxShowSeconds      = 20
	DefaultShowSeconds  = 8
)

type Direction string

const (
	DirectionTop    Direction = "top"
	DirectionBottom Direction = "bottom"
	DirectionLeft   Direction = "left"
	DirectionRight  Direction = "right"
)

func Directions() []Direction {
	return []Direction{DirectionTop, DirectionBottom, DirectionLeft, DirectionRight}
}

type Align string

const (
	AlignStart  Align = "start"
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

var aligns = []Align{AlignStart, AlignCenter, AlignEnd}

type PoweredStyle string

const (
	PoweredClassic PoweredStyle = "classic"
	PoweredTide    PoweredStyle = "tide"
	PoweredFlare   PoweredStyle = "flare"
	PoweredInk     PoweredStyle = "ink"
	PoweredEcho    PoweredStyle = "echo"
)

func PoweredStyles() []PoweredStyle {
	return []PoweredStyle{PoweredClassic, PoweredTide, PoweredFlare, PoweredInk, PoweredEcho}
}

func (style PoweredStyle) Valid() bool {
	return style == "" || slices.Contains(PoweredStyles(), style)
}

type PoweredConfig struct {
	Style        PoweredStyle `json:"style,omitempty"`
	EveryMinutes int          `json:"every_minutes"`
	ShowSeconds  int          `json:"show_seconds"`
	Directions   []Direction  `json:"directions"`
	Align        Align        `json:"align"`
}

func DefaultPoweredConfig() PoweredConfig {
	return PoweredConfig{
		EveryMinutes: DefaultEveryMinutes,
		ShowSeconds:  DefaultShowSeconds,
		Directions:   []Direction{DirectionRight},
		Align:        AlignEnd,
	}
}

var (
	ErrEveryRange = errors.New("every_minutes out of range")
	ErrShowRange  = errors.New("show_seconds out of range")
	ErrDirections = errors.New("directions must be exactly one of top, bottom, left, right")
	ErrAlign      = errors.New("align must be start, center or end")
)

func (c PoweredConfig) Validate() error {
	if c.EveryMinutes < MinEveryMinutes || c.EveryMinutes > MaxEveryMinutes {
		return ErrEveryRange
	}
	if c.ShowSeconds < MinShowSeconds || c.ShowSeconds > MaxShowSeconds {
		return ErrShowRange
	}
	if !c.Style.Valid() {
		return errors.New("invalid powered style")
	}
	if !validDirections(c.Directions) {
		return ErrDirections
	}
	if !slices.Contains(aligns, c.Align) {
		return ErrAlign
	}
	return nil
}

type SongStyle string

const (
	SongStyleGlass     SongStyle = "glass"
	SongStyleStrip     SongStyle = "strip"
	SongStyleStripWide SongStyle = "stripwide"
	SongStyleDeck      SongStyle = "deck"
	SongStylePulse     SongStyle = "pulse"
	SongStylePoster    SongStyle = "poster"
	SongStyleAir       SongStyle = "air"
	SongStyleLine      SongStyle = "line"
	SongStyleHalo      SongStyle = "halo"
	SongStyleFluid     SongStyle = "fluid"
	SongStyleGallery   SongStyle = "gallery"
	SongStyleHeadline  SongStyle = "headline"
	SongStyleWave      SongStyle = "wave"
	SongStyleTicker    SongStyle = "ticker"
)

func SongStyles() []SongStyle {
	return []SongStyle{SongStyleGlass, SongStyleStrip, SongStyleStripWide, SongStyleDeck, SongStylePulse, SongStylePoster, SongStyleAir, SongStyleLine, SongStyleHalo, SongStyleFluid, SongStyleGallery, SongStyleHeadline, SongStyleWave, SongStyleTicker}
}

type SongStop struct {
	Color    string `json:"color"`
	Position int    `json:"position"`
}

type SongBackground struct {
	Kind    string     `json:"kind"`
	Stops   []SongStop `json:"stops"`
	Opacity int        `json:"opacity"`
	Angle   int        `json:"angle"`
	Seed    uint32     `json:"seed"`
	Fade    int        `json:"fade"`
}

var songColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (b SongBackground) valid() bool {
	if b.Opacity < 0 || b.Opacity > 100 {
		return false
	}
	if b.Angle < 0 || b.Angle > 360 {
		return false
	}
	if b.Fade < 0 || b.Fade > 100 {
		return false
	}
	return b.validStops()
}

func (b SongBackground) validStops() bool {
	previous := -1
	for _, stop := range b.Stops {
		if !songColor.MatchString(stop.Color) {
			return false
		}
		if stop.Position <= previous || stop.Position > 100 {
			return false
		}
		previous = stop.Position
	}
	switch b.Kind {
	case "solid":
		return len(b.Stops) == 1
	case "cover":
		return len(b.Stops) == 0
	}
	return len(b.Stops) >= 2 && slices.Contains([]string{"linear", "radial", "conic", "random"}, b.Kind)
}

type SongsConfig struct {
	ProgressColor string          `json:"progress_color,omitempty"`
	Background    *SongBackground `json:"background,omitempty"`
	Style         SongStyle       `json:"style"`
	UpNext        bool            `json:"up_next"`
}

func DefaultSongsConfig() SongsConfig {
	return SongsConfig{Style: SongStyleGlass, UpNext: true}
}

var ErrSongStyle = errors.New("invalid song style")

func (c SongsConfig) Validate() error {
	if !slices.Contains(SongStyles(), c.Style) {
		return ErrSongStyle
	}
	if c.ProgressColor != "" && !songColor.MatchString(c.ProgressColor) {
		return errors.New("invalid song progress color")
	}
	if c.Background != nil && !c.Background.valid() {
		return errors.New("invalid song background")
	}
	return nil
}

func validDirections(list []Direction) bool {
	return len(list) == 1 && slices.Contains(Directions(), list[0])
}

type PoweredOverlay struct {
	UserID   uint64        `json:"user_id"`
	Token    string        `json:"token"`
	Config   PoweredConfig `json:"config"`
	Revision uint64        `json:"revision"`
}

type PoweredGetRequest struct {
	UserID string `json:"user_id"`
}

type PoweredView struct {
	URL      string        `json:"url"`
	Config   PoweredConfig `json:"config"`
	Revision uint64        `json:"revision"`
	rpc.Refusal
}

type PoweredSaveRequest struct {
	UserID   string        `json:"user_id"`
	Config   PoweredConfig `json:"config"`
	Revision uint64        `json:"revision"`
}

type PoweredRotateRequest struct {
	UserID string `json:"user_id"`
}

type OwnerPoweredByTokenRequest struct {
	Token     string    `json:"token,omitempty"`
	TokenHash TokenHash `json:"token_hash,omitempty"`
	UserID    string    `json:"user_id,omitempty"`
	Template  string    `json:"template,omitempty"`
}

type OwnerPoweredReply struct {
	Overlay *PoweredOverlay `json:"overlay,omitempty"`
	Unified *Overlay        `json:"unified,omitempty"`
	rpc.Refusal
}

type PoweredResolveRequest struct {
	Token string `json:"token"`
}

type PoweredResolveReply struct {
	Config  PoweredConfig `json:"config"`
	Premium bool          `json:"premium"`
	rpc.Refusal
}
