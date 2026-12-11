// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import domain "ItsBagelBot/internal/domain/automation"

type (
	Definition = domain.Definition
	Issue      = domain.Issue
)

type Overrides map[string]string

type StateSeed struct {
	ChannelVars map[string]string  `json:"channelVars,omitempty"`
	ViewerVars  map[string]string  `json:"viewerVars,omitempty"`
	Counters    map[string]float64 `json:"counters,omitempty"`
	Points      float64            `json:"points,omitempty"`
	Cooldowns   map[string]int64   `json:"cooldowns,omitempty"`
	Countdowns  map[string]int64   `json:"countdowns,omitempty"`
}

type Scenario struct {
	User        string            `json:"user,omitempty"`
	UserID      string            `json:"userId,omitempty"`
	Role        string            `json:"role,omitempty"`
	Live        bool              `json:"live"`
	Game        string            `json:"game,omitempty"`
	Message     string            `json:"message,omitempty"`
	Args        string            `json:"args,omitempty"`
	Bits        *float64          `json:"bits,omitempty"`
	Viewers     *float64          `json:"viewers,omitempty"`
	Tier        string            `json:"tier,omitempty"`
	Months      *float64          `json:"months,omitempty"`
	Streak      *float64          `json:"streak,omitempty"`
	GiftCount   *float64          `json:"giftCount,omitempty"`
	Total       *float64          `json:"total,omitempty"`
	Anonymous   *bool             `json:"anonymous,omitempty"`
	Input       string            `json:"input,omitempty"`
	RequestText string            `json:"requestText,omitempty"`
	IsGift      *bool             `json:"isGift,omitempty"`
	RewardID    string            `json:"rewardId,omitempty"`
	Reward      string            `json:"reward,omitempty"`
	Cost        *float64          `json:"cost,omitempty"`
	Title       string            `json:"title,omitempty"`
	Category    string            `json:"category,omitempty"`
	Seconds     *float64          `json:"seconds,omitempty"`
	Automatic   *bool             `json:"automatic,omitempty"`
	Name        string            `json:"name,omitempty"`
	Values      map[string]string `json:"values,omitempty"`
	State       *StateSeed        `json:"state,omitempty"`
}

type Reason struct {
	Reason string            `json:"reason"`
	Values map[string]string `json:"values"`
}

type LineStyle struct {
	Mode   string `json:"mode"`
	Color  string `json:"color,omitempty"`
	Target string `json:"target,omitempty"`
}

type Event struct {
	Key        string            `json:"key"`
	Path       string            `json:"path"`
	Lane       []int             `json:"lane"`
	Iteration  []int             `json:"iteration"`
	AtMs       int64             `json:"atMs"`
	Kind       string            `json:"kind"`
	Status     string            `json:"status"`
	Port       string            `json:"port,omitempty"`
	Lines      []string          `json:"lines,omitempty"`
	LineStyles []LineStyle       `json:"lineStyles,omitempty"`
	Detail     map[string]string `json:"detail,omitempty"`
}

type Result struct {
	Starts bool    `json:"starts"`
	Reason *Reason `json:"reason,omitempty"`
	Events []Event `json:"events"`
	Issues []Issue `json:"issues"`
}

type Options struct {
	Locale string
}

const (
	KindTrigger       = "trigger"
	KindCheck         = "check"
	KindSay           = "say"
	KindEffect        = "effect"
	KindWait          = "wait"
	KindParallel      = "parallel"
	KindLoop          = "loop"
	KindSkip          = "skip"
	KindLightsRestore = "lights_restore"

	StatusOK      = "ok"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"
	StatusYes     = "yes"
	StatusNo      = "no"
)
