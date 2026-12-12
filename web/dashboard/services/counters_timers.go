// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/tmpl"

	"github.com/google/uuid"
)

const (
	timerMessageMax       = 500
	timerFetchTokenCap    = 3
	timerConditionMax     = 100
	timerWindowMin        = 1
	timerWindowMax        = 60
	timerIntervalMin      = 60
	timerIntervalMax      = 86_400
	timerIntervalDefault  = 600
	timerWindowDefault    = 5
	urlFetchTokenName     = "urlfetch"
	timerEndsAtLayoutJSON = "2006-01-02T15:04:05.000Z"
)

var timerEndsAtLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	time.RFC1123,
	time.RFC1123Z,
}

type TimerDef struct {
	ID                string `json:"id"`
	Message           string `json:"message"`
	IntervalSeconds   int    `json:"intervalSeconds"`
	Enabled           bool   `json:"enabled"`
	MinChatLines      int    `json:"minChatLines"`
	ChatWindowMinutes int    `json:"chatWindowMinutes"`
	AllowOffline      bool   `json:"allowOffline"`
	MaxFiresPerStream int    `json:"maxFiresPerStream"`
	EndsAt            string `json:"endsAt"`
}

type TimersView struct {
	Enabled bool
	Timers  []json.RawMessage
}

func parseEndsAt(raw any) string {
	text := strings.TrimSpace(JSString(raw))
	for _, layout := range timerEndsAtLayouts {
		if at, err := time.Parse(layout, text); err == nil {
			return at.UTC().Format(timerEndsAtLayoutJSON)
		}
	}
	return ""
}

func fetchDefKey(payload string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(payload), "!")))
}

func urlFetchNames(message string) []string {
	var names []string
	for _, token := range tmpl.Lex(message) {
		if token.Kind != tmpl.KindVar || token.Name != urlFetchTokenName {
			continue
		}
		name := fetchDefKey(token.Payload)
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func validTimerMessage(message string) bool {
	if message == "" {
		return false
	}
	return importer.UTF16Len(message) <= timerMessageMax && len(urlFetchNames(message)) <= timerFetchTokenCap
}

func ParseTimer(raw string) *TimerDef {
	var obj map[string]any
	if json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
		return nil
	}
	message := strings.TrimSpace(JSString(obj["message"]))
	if !validTimerMessage(message) {
		return nil
	}
	offline, _ := obj["allowOffline"].(bool)
	return &TimerDef{
		ID:                JSString(obj["id"]),
		Message:           message,
		IntervalSeconds:   ClampInt(obj["intervalSeconds"], timerIntervalMin, timerIntervalMax, timerIntervalDefault),
		Enabled:           !isFalse(obj["enabled"]),
		MinChatLines:      ClampInt(obj["minChatLines"], 0, timerConditionMax, 0),
		ChatWindowMinutes: ClampInt(obj["chatWindowMinutes"], timerWindowMin, timerWindowMax, timerWindowDefault),
		AllowOffline:      offline,
		MaxFiresPerStream: ClampInt(obj["maxFiresPerStream"], 0, timerConditionMax, 0),
		EndsAt:            parseEndsAt(obj["endsAt"]),
	}
}

func isFalse(raw any) bool {
	v, ok := raw.(bool)
	return ok && !v
}

func (s *Services) ReadTimers(ctx context.Context, userID twitchID) (TimersView, error) {
	blob, err := s.ReadModuleBlob(ctx, userID, catalog.ModTimers)
	if err != nil {
		return TimersView{}, err
	}
	timers := []json.RawMessage{}
	raw, _ := json.Marshal(blob.Configs["timers"])
	if json.Unmarshal(raw, &timers) != nil || timers == nil {
		timers = []json.RawMessage{}
	}
	return TimersView{Enabled: blob.Enabled, Timers: timers}, nil
}

func (s *Services) writeTimers(ctx context.Context, userID string, enabled bool, timers []json.RawMessage) error {
	var value any
	if len(timers) > 0 {
		value = timers
	}
	_, err := s.PatchModule(ctx, ModulePatch{UserID: userID, Name: catalog.ModTimers, IsEnabled: enabled, Partial: map[string]any{"timers": value}})
	return err
}

func timerRow(def TimerDef) (json.RawMessage, error) {
	return json.Marshal(def)
}

func timerID(row json.RawMessage) string {
	var head struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(row, &head)
	return head.ID
}

func (s *Services) CreateTimer(ctx context.Context, userID string, draft TimerDef, restore bool) error {
	if draft.ID == "" {
		draft.ID = uuid.NewString()
	}
	cur, err := s.ReadTimers(ctx, userID)
	if err != nil {
		return err
	}
	row, err := timerRow(draft)
	if err != nil {
		return err
	}
	enabled := cur.Enabled
	if !restore && len(cur.Timers) == 0 {
		enabled = true
	}
	return s.writeTimers(ctx, userID, enabled, append(cur.Timers, row))
}

func (s *Services) UpdateTimer(ctx context.Context, userID string, draft TimerDef) error {
	cur, err := s.ReadTimers(ctx, userID)
	if err != nil {
		return err
	}
	row, err := timerRow(draft)
	if err != nil {
		return err
	}
	for i, have := range cur.Timers {
		if timerID(have) == draft.ID {
			cur.Timers[i] = row
		}
	}
	return s.writeTimers(ctx, userID, cur.Enabled, cur.Timers)
}

func (s *Services) DeleteTimer(ctx context.Context, userID, id string) error {
	cur, err := s.ReadTimers(ctx, userID)
	if err != nil {
		return err
	}
	kept := make([]json.RawMessage, 0, len(cur.Timers))
	for _, have := range cur.Timers {
		if timerID(have) != id {
			kept = append(kept, have)
		}
	}
	return s.writeTimers(ctx, userID, cur.Enabled, kept)
}

func (s *Services) SetTimersEnabled(ctx context.Context, userID string, enabled bool) error {
	_, err := s.SetModuleEnabled(ctx, userID, catalog.ModTimers, enabled)
	return err
}
