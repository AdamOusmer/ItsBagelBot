// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import "ItsBagelBot/pkg/catalog"

type Source string

const (
	SourceStreamElements Source = "streamelements"
	SourceFossabot       Source = "fossabot"
	SourceMoobot         Source = "moobot"
	SourceNightbot       Source = "nightbot"
	SourceStreamlabs     Source = "streamlabs_desktop"
	SourceWizebot        Source = "wizebot"
)

var Sources = []Source{
	SourceStreamElements,
	SourceFossabot,
	SourceMoobot,
	SourceNightbot,
	SourceStreamlabs,
	SourceWizebot,
}

type Severity string

const (
	SeverityWarn  Severity = "warn"
	SeverityError Severity = "error"
)

type Diagnostic struct {
	Severity  Severity `json:"severity"`
	ItemIndex int      `json:"item_index"`
	Code      string   `json:"code"`
	Message   string   `json:"message"`
}

type ManifestCommand struct {
	Name                string       `json:"name"`
	Aliases             []string     `json:"aliases,omitempty"`
	Responses           []string     `json:"responses,omitzero"`
	SourceResponses     []string     `json:"source_responses,omitempty"`
	Permission          catalog.Perm `json:"permission,omitempty"`
	CooldownSeconds     float64      `json:"cooldown_seconds,omitempty"`
	UserCooldownSeconds float64      `json:"user_cooldown_seconds,omitempty"`
	OnlineOnly          bool         `json:"online_only,omitempty"`
	Disabled            bool         `json:"disabled,omitempty"`
	Warnings            []string     `json:"warnings,omitempty"`
}

type ManifestTimer struct {
	Message           string  `json:"message"`
	IntervalSeconds   float64 `json:"interval_seconds"`
	OnlineOnly        *bool   `json:"online_only,omitempty"`
	MinChatLines      int     `json:"min_chat_lines,omitempty"`
	ChatWindowMinutes int     `json:"chat_window_minutes,omitempty"`
}

type ManifestTrigger struct {
	Phrase   string `json:"phrase"`
	Response string `json:"response"`
}

type ManifestQuote struct {
	Text      string `json:"text"`
	AddedBy   string `json:"added_by,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

type ManifestFetch struct {
	Name     string   `json:"name"`
	URL      string   `json:"url,omitempty"`
	JSONPath []string `json:"json_path,omitempty"`
	Source   Source   `json:"source"`
}

type AutomodTerms struct {
	Block []string `json:"block,omitempty"`
	Allow []string `json:"allow,omitempty"`
}

type Manifest struct {
	Commands []ManifestCommand `json:"commands,omitempty"`
	Timers   []ManifestTimer   `json:"timers,omitempty"`
	Triggers []ManifestTrigger `json:"triggers,omitempty"`
	Quotes   []ManifestQuote   `json:"quotes,omitempty"`
	Fetches  []ManifestFetch   `json:"fetches,omitempty"`
	Automod  *AutomodTerms     `json:"automod,omitempty"`
}

type CollisionRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

type Stats struct {
	Commands int `json:"commands"`
	Timers   int `json:"timers"`
	Triggers int `json:"triggers"`
	Quotes   int `json:"quotes"`
}

const (
	MaxCommands = 2000
	MaxTimers   = 300
	MaxTriggers = 1000
	MaxQuotes   = 5000
)

type PreviewResponse struct {
	Manifest    *Manifest      `json:"manifest,omitempty"`
	Diagnostics []Diagnostic   `json:"diagnostics"`
	Collisions  []CollisionRef `json:"collisions,omitempty"`
	Stats       Stats          `json:"stats"`
	Error       string         `json:"error,omitempty"`
}

type FailedKind string

const (
	FailedCommand FailedKind = "command"
	FailedTimer   FailedKind = "timer"
	FailedTrigger FailedKind = "trigger"
	FailedQuote   FailedKind = "quote"
	FailedAutomod FailedKind = "automod"
)

type FailedReason string

const (
	ReasonRejected FailedReason = "rejected"
	ReasonInvalid  FailedReason = "invalid"
	ReasonModule   FailedReason = "module"
)

type FailedItem struct {
	Kind   FailedKind   `json:"kind"`
	Name   string       `json:"name"`
	Reason FailedReason `json:"reason"`
}

type CommitResponse struct {
	Applied     Stats          `json:"applied"`
	Skipped     []CollisionRef `json:"skipped"`
	Failed      []FailedItem   `json:"failed,omitempty"`
	AuditID     int            `json:"audit_id,omitempty"`
	Diagnostics []Diagnostic   `json:"diagnostics"`
	Error       string         `json:"error,omitempty"`
}

type ParseResult struct {
	Manifest    Manifest
	Diagnostics []Diagnostic
}
