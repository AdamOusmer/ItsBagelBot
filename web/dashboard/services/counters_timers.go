// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	domain "ItsBagelBot/internal/domain/automation"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
	"ItsBagelBot/pkg/tmpl"

	"ItsBagelBot/web/console/platform/rpc"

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

func urlFetchNames(message string) []string {
	var names []string
	for _, token := range tmpl.Lex(message) {
		if token.Kind != tmpl.KindVar || token.Name != urlFetchTokenName {
			continue
		}
		name := tmpl.NormalizeName(token.Payload)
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
	id, message := JSString(obj["id"]), strings.TrimSpace(JSString(obj["message"]))
	if strings.HasPrefix(id, domain.TimerIDPrefix) || !validTimerMessage(message) {
		return nil
	}
	offline, _ := obj["allowOffline"].(bool)
	return &TimerDef{
		ID:                id,
		Message:           message,
		IntervalSeconds:   ClampInt(numberOf(obj, "intervalSeconds"), timerIntervalMin, timerIntervalMax, timerIntervalDefault),
		Enabled:           !isFalse(obj["enabled"]),
		MinChatLines:      ClampInt(numberOf(obj, "minChatLines"), 0, timerConditionMax, 0),
		ChatWindowMinutes: ClampInt(numberOf(obj, "chatWindowMinutes"), timerWindowMin, timerWindowMax, timerWindowDefault),
		AllowOffline:      offline,
		MaxFiresPerStream: ClampInt(numberOf(obj, "maxFiresPerStream"), 0, timerConditionMax, 0),
		EndsAt:            parseEndsAt(obj["endsAt"]),
	}
}

func numberOf(obj map[string]any, key string) any {
	if value, ok := obj[key]; ok {
		return value
	}
	return math.NaN()
}

func isFalse(raw any) bool {
	v, ok := raw.(bool)
	return ok && !v
}

func timersOf(blob ModuleBlob) TimersView {
	timers := []json.RawMessage{}
	raw, _ := json.Marshal(blob.Configs["timers"])
	if json.Unmarshal(raw, &timers) != nil || timers == nil {
		timers = []json.RawMessage{}
	}
	return TimersView{Enabled: blob.Enabled, Timers: timers}
}

func (s *Services) ReadTimers(ctx context.Context, userID twitchID) (TimersView, error) {
	blob, err := s.ReadModuleBlob(ctx, userID, catalog.ModTimers)
	if err != nil {
		return TimersView{}, err
	}
	view := timersOf(blob)
	for i, stored := range view.Timers {
		view.Timers[i] = completeTimer(stored)
	}
	return view, nil
}

func storedTimer(row json.RawMessage) *TimerDef {
	def := ParseTimer(string(row))
	if def == nil {
		return nil
	}
	var running struct {
		Enabled bool `json:"enabled"`
	}
	_ = json.Unmarshal(row, &running)
	def.Enabled = running.Enabled
	return def
}

func completeTimer(stored json.RawMessage) json.RawMessage {
	def := storedTimer(stored)
	if def == nil {
		return stored
	}
	row, err := timerRow(*def)
	if err != nil {
		return stored
	}
	return row
}

func (s *Services) editTimers(ctx context.Context, userID twitchID, edit func(*TimersView) error) error {
	return s.editModule(ctx, userID, catalog.ModTimers, func(rows []contract.ModuleView) (ModulePatch, error) {
		view := timersOf(ModuleBlobFromRows(rows, catalog.ModTimers))
		if err := edit(&view); err != nil {
			return ModulePatch{}, err
		}
		var value any
		if len(view.Timers) > 0 {
			value = view.Timers
		}
		return ModulePatch{IsEnabled: view.Enabled, Partial: map[string]any{"timers": value}}, nil
	})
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
	row, err := timerRow(draft)
	if err != nil {
		return err
	}
	return s.editTimers(ctx, userID, func(view *TimersView) error {
		if !restore && len(view.Timers) == 0 {
			view.Enabled = true
		}
		view.Timers = append(view.Timers, row)
		return nil
	})
}

func (s *Services) editTimer(ctx context.Context, userID twitchID, id string, edit func(json.RawMessage) (json.RawMessage, error)) error {
	return s.editTimers(ctx, userID, func(view *TimersView) (err error) {
		at := slices.IndexFunc(view.Timers, func(have json.RawMessage) bool { return timerID(have) == id })
		if at < 0 {
			return rpc.Refusal("timer does not exist", rpc.CodeNotFound)
		}
		view.Timers[at], err = edit(view.Timers[at])
		return err
	})
}

type TimerEdit struct {
	Opened string
	Draft  TimerDef
}

func (e TimerEdit) onto(stored json.RawMessage) (json.RawMessage, error) {
	opened, current := ParseTimer(e.Opened), storedTimer(stored)
	if opened == nil || current == nil {
		return timerRow(e.Draft)
	}
	if e.Draft.Enabled == opened.Enabled {
		e.Draft.Enabled = current.Enabled
	}
	opened.Enabled = current.Enabled
	if *opened != *current {
		return nil, rpc.Refusal("timer changed since it was opened", rpc.CodeConflict)
	}
	return timerRow(e.Draft)
}

func (s *Services) UpdateTimer(ctx context.Context, userID string, edit TimerEdit) error {
	return s.editTimer(ctx, userID, edit.Draft.ID, edit.onto)
}

func (s *Services) SetTimerEnabled(ctx context.Context, userID twitchID, id string, enabled bool) error {
	return s.editTimer(ctx, userID, id, func(stored json.RawMessage) (json.RawMessage, error) {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(stored, &fields); err != nil {
			return nil, err
		}
		fields["enabled"] = json.RawMessage(strconv.FormatBool(enabled))
		return json.Marshal(fields)
	})
}

func (s *Services) DeleteTimer(ctx context.Context, userID, id string) error {
	return s.editTimers(ctx, userID, func(view *TimersView) error {
		view.Timers = slices.DeleteFunc(view.Timers, func(have json.RawMessage) bool { return timerID(have) == id })
		return nil
	})
}

func (s *Services) SetTimersEnabled(ctx context.Context, userID string, enabled bool) error {
	_, err := s.SetModuleEnabled(ctx, userID, catalog.ModTimers, enabled)
	return err
}
