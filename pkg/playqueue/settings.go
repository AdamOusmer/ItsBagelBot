// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/pkg/codec"
)

const MaxParty = 100

type Standing int

const (
	Viewer Standing = iota
	Follower
	Subscriber
	VIP
	Moderator
)

type Access string

const (
	AccessEveryone  Access = "everyone"
	AccessFollowers Access = "follower"
	AccessSubs      Access = "sub"
	AccessVIPs      Access = "vip"
	AccessMods      Access = "mod"
)

var accessFloor = map[Access]Standing{
	AccessEveryone: Viewer, AccessFollowers: Follower, AccessSubs: Subscriber, AccessVIPs: VIP, AccessMods: Moderator,
}

func (a Access) Known() bool {
	_, known := accessFloor[a]
	return known
}

func (a Access) Allows(s Standing) bool { return s >= accessFloor[a] }

type Order string

const (
	OrderLine   Order = "line"
	OrderRandom Order = "random"
	OrderFair   Order = "fair"
)

type Priority string

const (
	PriorityOff       Priority = "off"
	PriorityTogether  Priority = "together"
	PriorityRanked    Priority = "ranked"
	PriorityFollowers Priority = "followers"
)

const lastTier = int(Moderator)

func (p Priority) tier(s Standing) int {
	switch {
	case p == PriorityTogether && s >= Subscriber:
		return int(Moderator - Subscriber)
	case p == PriorityRanked && s >= Subscriber:
		return int(Moderator - s)
	case p == PriorityFollowers:
		return int(Moderator - s)
	}
	return lastTier
}

type NoteMode string

const (
	NotesOff      NoteMode = "off"
	NotesOptional NoteMode = "optional"
	NotesRequired NoteMode = "required"
)

type BlockedViewer struct {
	ID   ViewerID `json:"id"`
	Name string   `json:"n"`
}

// Dashboard settings are saved as strings, so a plain int would refuse "20" and drop the whole config.
type count int

func (c *count) UnmarshalJSON(raw []byte) error {
	n, _ := strconv.Atoi(strings.TrimSpace(strings.Trim(string(raw), `"`)))
	*c = count(max(n, 0))
	return nil
}

type Settings struct {
	Order       Order           `json:"order"`
	Access      Access          `json:"access"`
	Priority    Priority        `json:"priority"`
	PartySize   count           `json:"partySize"`
	MaxSize     count           `json:"maxSize"`
	MaxGames    count           `json:"maxGames"`
	RestMinutes count           `json:"restMinutes"`
	FollowDays  count           `json:"followDays"`
	AccountDays count           `json:"accountDays"`
	Notes       NoteMode        `json:"notes"`
	NotePrompt  string          `json:"notePrompt"`
	GameMinutes count           `json:"gameMinutes"`
	RewardID    string          `json:"rewardId"`
	Blocked     []BlockedViewer `json:"blocked"`
}

func ParseSettings(raw []byte) (Settings, error) {
	var s Settings
	if len(raw) == 0 {
		return s, nil
	}
	err := codec.Unmarshal(raw, &s)
	return s, err
}

func (s Settings) Party() int { return min(max(int(s.PartySize), 1), MaxParty) }

func (s Settings) Blocks(viewer ViewerID) bool {
	return slices.ContainsFunc(s.Blocked, func(b BlockedViewer) bool { return b.ID == viewer })
}

func (s Settings) EffectiveAccess(opened Access) Access {
	if opened.Known() {
		return opened
	}
	if s.Access.Known() {
		return s.Access
	}
	return AccessEveryone
}

func (s Settings) Note(typed string) string {
	if s.Notes == NotesOptional || s.Notes == NotesRequired {
		return CleanNote(typed)
	}
	return ""
}

func (s Settings) Limits() Limits {
	return Limits{Size: int(s.MaxSize), Games: int(s.MaxGames), Rest: time.Duration(s.RestMinutes) * time.Minute}
}

func (s Settings) Seat(standing Standing) Seat {
	return Seat{Tier: s.Priority.tier(standing), Fair: s.Order == OrderFair}
}

type Progress struct {
	Position int64
	CalledAt time.Time
	Now      time.Time
}

func (s Settings) estimates() bool { return s.GameMinutes > 0 && s.Order != OrderRandom }

func (s Settings) Wait(p Progress) (time.Duration, bool) {
	if !s.estimates() || p.Position <= 0 {
		return 0, false
	}
	game := time.Duration(s.GameMinutes) * time.Minute
	wait := time.Duration((p.Position-1)/int64(s.Party())) * game
	if !p.CalledAt.IsZero() {
		wait += max(p.CalledAt.Add(game).Sub(p.Now), 0)
	}
	return wait, true
}
