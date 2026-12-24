// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"strings"
	"time"
	"unicode"
)

const (
	guestPrefix = "guest:"
	noteRunes   = 80
	guestRunes  = 32
)

type ViewerID string

func (id ViewerID) Guest() bool { return strings.HasPrefix(string(id), guestPrefix) }

type Entry struct {
	ID       ViewerID `json:"id"`
	Login    string   `json:"login,omitempty"`
	Name     string   `json:"name"`
	Note     string   `json:"note,omitempty"`
	Standing Standing `json:"standing"`
	Tier     int      `json:"tier"`
	At       int64    `json:"at"`
	Games    int64    `json:"-"`
	Boost    int64    `json:"-"`
}

func GuestEntry(name string) Entry {
	name = clip(name, guestRunes)
	return Entry{ID: ViewerID(guestPrefix + strings.ToLower(name)), Name: name}
}

func CleanNote(note string) string { return clip(note, noteRunes) }

func clip(text string, limit int) string {
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if runes := []rune(text); len(runes) > limit {
		return strings.TrimSpace(string(runes[:limit]))
	}
	return text
}

func (e Entry) Handle() string {
	if e.Login == "" || strings.EqualFold(e.Login, e.Name) {
		return e.Name
	}
	return e.Login
}

type storedEntry struct {
	Entry
	Names []string `json:"names,omitempty"`
}

func (e Entry) names() []string {
	login, name := strings.ToLower(e.Login), strings.ToLower(e.Name)
	if e.ID.Guest() {
		return nil
	}
	if login == "" || login == name {
		return []string{name}
	}
	return []string{login, name}
}

type State struct {
	Open     bool
	ClosesAt time.Time
	Access   Access
	CalledAt time.Time
}

func (s State) Accepting(now time.Time) bool {
	return s.Open && (s.ClosesAt.IsZero() || now.Before(s.ClosesAt))
}

type Snapshot struct {
	State
	Total   int64
	Playing []Entry
	Waiting []Entry
}

type Spot struct {
	State
	Position int64
	Total    int64
	Playing  bool
}

type Seat struct {
	Tier int
	Fair bool
}

type Limits struct {
	Size  int
	Games int
	Rest  time.Duration
}

type JoinRequest struct {
	Entry  Entry
	Seat   Seat
	Limits Limits
	Force  bool
	Now    time.Time
}

type JoinOutcome int64

const (
	Joined JoinOutcome = iota
	AlreadyWaiting
	AlreadyPlaying
	QueueClosed
	QueueFull
	GamesUsed
	Resting
)

type JoinResult struct {
	Outcome  JoinOutcome
	Position int64
	Total    int64
	RestLeft time.Duration
}

type BoostRequest struct {
	Viewer ViewerID
	Order  Order
	Now    time.Time
}

type BoostOutcome int64

const (
	BoostMoved BoostOutcome = iota
	BoostAbsent
	BoostFirst
)

type BoostResult struct {
	Outcome  BoostOutcome
	Position int64
	Total    int64
	Boost    int64
}

type Call struct {
	Count  int
	Order  Order
	Rotate bool
	Now    time.Time
}

type Called struct {
	Players   []Entry
	Remaining int64
}
