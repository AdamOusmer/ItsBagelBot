// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package data

import (
	"strconv"
	"strings"
)

const (
	SubjectLoyaltyEarned   = "data.loyalty.earned"
	SubjectLoyaltyCounters = "data.loyalty.counters"
)

// Changing CounterPartitions reroutes channels between ordered lanes: drain every partition first.
const CounterPartitions = 8

var (
	counterSubjects    = partitionSubjects(SubjectLoyaltyCounters)
	commandUseSubjects = partitionSubjects(SubjectCommandUsed)
	earnedSubjects     = partitionSubjects(SubjectLoyaltyEarned)
)

func CounterSubject(userID uint64) string {
	return counterSubjects[userID%CounterPartitions]
}

func CommandUseSubject(userID uint64) string {
	return commandUseSubjects[userID%CounterPartitions]
}

func EarnedSubject(userID uint64) string {
	return earnedSubjects[userID%CounterPartitions]
}

func partitionSubjects(prefix string) [CounterPartitions]string {
	var subjects [CounterPartitions]string
	for i := range subjects {
		subjects[i] = prefix + "." + strconv.Itoa(i)
	}
	return subjects
}

func Partitions(subject func(uint64) string) []string {
	subjects := make([]string, CounterPartitions)
	for i := range subjects {
		subjects[i] = subject(uint64(i))
	}
	return subjects
}

type CounterScope string

const (
	CounterScopeBot           = "bot"
	CounterScopeChannel       = "channel"
	CounterScopeViewer        = "viewer"
	CounterScopeCommand       = "command"
	CounterScopeViewerCommand = "viewer_command"
)

func (s CounterScope) ViewerScoped() bool {
	return s == CounterScopeViewer || s == CounterScopeViewerCommand
}

func (s CounterScope) CommandScoped() bool {
	return s == CounterScopeCommand || s == CounterScopeViewerCommand
}

func (s CounterScope) HasEntries() bool {
	return s.ViewerScoped() || s.CommandScoped()
}

func (s CounterScope) ChannelOwned() bool {
	return s == CounterScopeChannel || s.HasEntries()
}

const (
	CounterMessagesProcessed = "messages_processed"
	CounterEventsProcessed   = "events_processed"
)

const (
	CounterCommandsAnswered = "commands_answered"
	CounterModActionsTaken  = "mod_actions"
	CounterRewardsRedeemed  = "bagel_rewards_redeemed"
	CounterPointsRedeemed   = "bagel_points_redeemed"
)

const (
	TrialCounterPrefix   = "trial_"
	CounterTrialDecoded  = TrialCounterPrefix + "decoded"
	CounterTrialAnswered = TrialCounterPrefix + "answered"
	CounterTrialPromoted = TrialCounterPrefix + "promoted"
)

var systemCounterNames = []string{
	CounterMessagesProcessed,
	CounterEventsProcessed,
	CounterCommandsAnswered,
	CounterModActionsTaken,
	CounterRewardsRedeemed,
	CounterPointsRedeemed,
}

func SystemCounter(name string) bool {
	if strings.HasPrefix(name, TrialCounterPrefix) {
		return true
	}
	for _, n := range systemCounterNames {
		if n == name {
			return true
		}
	}
	return false
}

func SystemCounterNames() []string {
	return append([]string(nil), systemCounterNames...)
}

type LoyaltyEarnEntry struct {
	ViewerID     uint64 `json:"viewer_id"`
	ViewerLogin  string `json:"viewer_login,omitempty"`
	ViewerName   string `json:"viewer_name,omitempty"`
	Points       int64  `json:"points,omitempty"`
	WatchSeconds uint64 `json:"watch_seconds,omitempty"`
}

type LoyaltyEarnedDTO struct {
	AccountCreatedAt int64              `json:"account_created_at,omitempty"`
	StoredAt         int64              `json:"-"`
	BatchID          string             `json:"batch_id,omitempty"`
	UserID           uint64             `json:"user_id"`
	Entries          []LoyaltyEarnEntry `json:"entries"`
}

type CounterBumpEntry struct {
	Name        string `json:"name"`
	Scope       string `json:"scope,omitempty"`
	ViewerID    uint64 `json:"viewer_id,omitempty"`
	ViewerLogin string `json:"viewer_login,omitempty"`
	ViewerName  string `json:"viewer_name,omitempty"`
	Command     string `json:"command,omitempty"`
	Delta       int64  `json:"delta"`
}

type CounterBumpedDTO struct {
	BatchID  string             `json:"batch_id,omitempty"`
	UserID   uint64             `json:"user_id"`
	Bumps    []CounterBumpEntry `json:"bumps"`
	Channels []CounterChannel   `json:"channels,omitempty"`
}

// WatchAwardDTO is immutable, admission-fenced work accepted into the Valkey
// outbox. WindowID and Chunk remain stable across pagination/crash retries.
// It bypasses the loss-tolerant legacy earned accumulator.
type WatchAwardDTO struct {
	WindowStartedAtUnixMilli int64              `json:"window_started_at_unix_milli,omitempty"`
	AccountCreatedAt         int64              `json:"account_created_at"`
	UserID                   uint64             `json:"user_id"`
	Generation               string             `json:"generation"`
	LiveSession              string             `json:"live_session"`
	WindowID                 string             `json:"window_id"`
	Chunk                    uint32             `json:"chunk"`
	Entries                  []LoyaltyEarnEntry `json:"entries"`
}
