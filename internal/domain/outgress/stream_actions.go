// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package outgress

const (
	TypePollCreate       = "poll_create"
	TypePollEnd          = "poll_end"
	TypePredictionCreate = "prediction_create"
	TypePredictionEnd    = "prediction_end"
	TypeRaidStart        = "raid_start"
	TypeRaidCancel       = "raid_cancel"
	TypeModAdd           = "mod_add"
	TypeModRemove        = "mod_remove"
	TypeVIPAdd           = "vip_add"
	TypeVIPRemove        = "vip_remove"
	TypeChatSettings     = "chat_settings"
	TypeClearChat        = "clear_chat"
	TypeAdSnooze         = "ad_snooze"
	TypeWhisper          = "whisper"
	TypeUnbanResolve     = "unban_resolve"
	TypeBrandedContent   = "branded_content"
)

const (
	PollTerminated = "TERMINATED"
	PollArchived   = "ARCHIVED"

	PredictionLocked   = "LOCKED"
	PredictionResolved = "RESOLVED"
	PredictionCanceled = "CANCELED"

	UnbanApproved = "approved"
	UnbanDenied   = "denied"
)

const (
	ChatModeSlow       = "slow"
	ChatModeFollower   = "follower"
	ChatModeEmote      = "emote"
	ChatModeSubscriber = "subscriber"
	ChatModeUnique     = "unique"
	ChatModeDelay      = "delay"
)

type PollCreate struct {
	Title                string   `json:"title"`
	Choices              []string `json:"choices"`
	Duration             int      `json:"duration"`
	ChannelPointsPerVote int      `json:"channel_points_per_vote,omitempty"`
}

type PollEnd struct {
	Status string `json:"status"`
}

type PredictionCreate struct {
	Title    string   `json:"title"`
	Outcomes []string `json:"outcomes"`
	Window   int      `json:"window"`
}

type PredictionEnd struct {
	Status  string `json:"status"`
	Winner  int    `json:"winner,omitempty"`
	Outcome string `json:"outcome,omitempty"`
}

type ChatSettings struct {
	Mode     string `json:"mode"`
	Enabled  bool   `json:"enabled"`
	Duration int    `json:"duration,omitempty"`
}

const (
	MaxAnnounceRunes        = 500
	MaxWhisperRunes         = 500
	MaxPollTitleRunes       = 60
	MaxPredictionTitleRunes = 45
	MaxChoiceRunes          = 25
)

type Whisper struct {
	Message string `json:"message"`
}

type UnbanResolve struct {
	RequestID  string `json:"request_id"`
	Status     string `json:"status"`
	Resolution string `json:"resolution,omitempty"`
}

type BrandedContent struct {
	Enabled bool `json:"enabled"`
}
