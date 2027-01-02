// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feed

type Frame string

const (
	FrameStats          Frame = "stats"
	FrameSubathon       Frame = "subathon"
	FrameControl        Frame = "control"
	FrameCredits        Frame = "credits"
	FrameCreditsReplace Frame = "credits_replace"
	FrameSongs          Frame = "songs"
	FrameRanked         Frame = "mcsr"
)

type FrameData interface {
	frameType() Frame
}

type stateFrame struct {
	Type Frame     `json:"type"`
	Data FrameData `json:"data"`
}

func NewFrame(state FrameData) stateFrame {
	return stateFrame{Type: state.frameType(), Data: state}
}

type Credits map[Kind][]Leader
type CreditsReplace map[Kind][]Leader

func (Stats) frameType() Frame          { return FrameStats }
func (Control) frameType() Frame        { return FrameControl }
func (Subathon) frameType() Frame       { return FrameSubathon }
func (Credits) frameType() Frame        { return FrameCredits }
func (CreditsReplace) frameType() Frame { return FrameCreditsReplace }
func (SongFrame) frameType() Frame      { return FrameSongs }

type SongCard struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Artists    []string `json:"artists"`
	Image      string   `json:"image"`
	DurationMS int64    `json:"duration_ms"`
	Requester  string   `json:"requester"`
}

type SongFrame struct {
	RequestsEnabled bool       `json:"requests_enabled"`
	Current         *SongCard  `json:"current"`
	UpNext          []SongCard `json:"up_next"`
	ProgressMS      int64      `json:"progress_ms"`
	Playing         bool       `json:"playing"`
	At              int64      `json:"at"`
}

func (f SongFrame) PlayingID() string {
	if f.Current == nil {
		return ""
	}
	return f.Current.ID
}

type RankedResult struct {
	Outcome string `json:"outcome"`
	Change  int    `json:"change"`
}

type RankedFrame struct {
	Active    bool           `json:"active"`
	Elo       int            `json:"elo"`
	EloChange int            `json:"elo_change"`
	Wins      int            `json:"wins"`
	Loses     int            `json:"loses"`
	Played    int            `json:"played"`
	Recent    []RankedResult `json:"recent"`
	Best      int64          `json:"best_ms"`
}

func (RankedFrame) frameType() Frame { return FrameRanked }
