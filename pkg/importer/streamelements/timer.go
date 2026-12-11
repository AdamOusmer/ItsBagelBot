// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"errors"
	"math"
	"strings"

	"ItsBagelBot/pkg/importer"
)

const chatLineWindowMinutes = 5

var (
	errTimerMessage = errors.New("timer message must be a string or an array of strings/{text} objects")
	errTimerElement = errors.New("timer message array elements must be strings or {text} objects")
)

type timerSide struct {
	enabled  *bool
	interval float64
}

type botTimer struct {
	name      string
	text      string
	enabled   *bool
	online    timerSide
	offline   timerSide
	chatLines float64
}

type timerWindow struct {
	seconds                float64
	onlineOnly             bool
	offlineOnlyWidened     bool
	offlineIntervalDropped bool
}

func decodeBotTimer(entry any) (botTimer, error) {
	e, ok := entryObject(entry)
	if !ok {
		return botTimer{}, errors.New("timer entry must be an object")
	}
	text, err := timerText(e)
	if err != nil {
		return botTimer{}, err
	}
	return botTimer{
		name:      importer.AsStr(e["name"]),
		text:      text,
		enabled:   optionalFlag(e["enabled"]),
		online:    timerSideOf(e["online"]),
		offline:   timerSideOf(e["offline"]),
		chatLines: importer.NumOrZero(e["chatLines"]),
	}, nil
}

func timerSideOf(v any) timerSide {
	w := objectOrNil(v)
	return timerSide{enabled: optionalFlag(w["enabled"]), interval: importer.NumOrZero(w["interval"])}
}

func timerText(e map[string]any) (string, error) {
	messages, present := e["messages"]
	if !present {
		return flexText(e["message"])
	}
	list, ok := messages.([]any)
	if !ok {
		return "", errTimerMessage
	}
	parts := make([]string, 0, len(list))
	for _, m := range list {
		text, err := flexText(m)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n"), nil
}

func flexText(v any) (string, error) {
	switch t := v.(type) {
	case nil:
		return "", nil
	case string:
		return t, nil
	case []any:
		return joinTextElements(t)
	}
	return "", errTimerMessage
}

func joinTextElements(list []any) (string, error) {
	parts := make([]string, 0, len(list))
	for _, el := range list {
		text, err := textElement(el)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n"), nil
}

func textElement(el any) (string, error) {
	if s, ok := el.(string); ok {
		return s, nil
	}
	text, ok := objectOrNil(el)["text"].(string)
	if !ok {
		return "", errTimerElement
	}
	return text, nil
}

func (s *parseState) parseTimers(entries []any) {
	for _, entry := range entries {
		t, err := decodeBotTimer(entry)
		if err != nil {
			s.warn(-1, finding{codeTimerUnparseable, "skipped one unparseable StreamElements timer entry: " + err.Error()})
			continue
		}
		label := t.label()
		if problem, excluded := timerExclusion(t, label); excluded {
			s.warn(-1, problem)
			continue
		}
		s.appendTimer(t, label)
	}
}

func (t botTimer) label() string {
	if t.name != "" {
		return t.name
	}
	for _, line := range strings.Split(t.text, "\n") {
		if trimmed := importer.TrimJS(line); trimmed != "" {
			return trimmed
		}
	}
	return "(unnamed)"
}

func timerExclusion(t botTimer, label string) (finding, bool) {
	if !flag(t.enabled) {
		return finding{codeTimerDisabledSkipped, "timer " + importer.Quote(label) + " is disabled upstream and was skipped"}, true
	}
	if !flag(t.online.enabled) && !flag(t.offline.enabled) {
		return finding{codeTimerDisabledSkipped,
			"timer " + importer.Quote(label) + " has neither an online nor an offline window enabled upstream and was skipped"}, true
	}
	return finding{}, false
}

func (s *parseState) appendTimer(t botTimer, label string) {
	idx := len(s.manifest.Timers)
	window := windowOf(t)
	s.windowDiags(window, idx, label)

	text, warns := translateVariables(t.text, nil)
	for _, tok := range warns {
		s.warn(idx, finding{codeTimerVariableUnmapped, "timer message uses " + tok + ", " + unmappedClause(tok)})
	}

	lines, respDiags := importer.CanonicalizeResponse(text, idx)
	timerRetitle.apply(respDiags)
	s.diags = append(s.diags, respDiags...)

	timer := importer.ManifestTimer{
		Message:         strings.Join(lines, "\n"),
		IntervalSeconds: window.seconds,
		OnlineOnly:      new(window.onlineOnly),
	}
	chatLineGate(&timer, t)
	s.manifest.Timers = append(s.manifest.Timers, timer)

	if importer.TrimJS(timer.Message) == "" {
		s.fail(idx, finding{importer.CodeTimerMessageEmpty, "timer " + importer.Quote(label) + " has no usable message after translation"})
	}
}

func windowOf(t botTimer) timerWindow {
	if !flag(t.online.enabled) {
		return timerWindow{seconds: nonNegative(t.offline.interval * 60), offlineOnlyWidened: true}
	}
	both := t.offline.enabled != nil && *t.offline.enabled
	return timerWindow{
		seconds:                nonNegative(t.online.interval * 60),
		onlineOnly:             !both,
		offlineIntervalDropped: both && t.offline.interval != t.online.interval,
	}
}

func nonNegative(s float64) float64 {
	if s < 0 {
		return 0
	}
	return s
}

func (s *parseState) windowDiags(w timerWindow, idx int, label string) {
	if w.offlineOnlyWidened {
		s.warn(idx, finding{codeTimerOfflineOnlyWidened,
			"timer " + importer.Quote(label) + " runs only while offline upstream; it will now also post while live (widening)"})
		return
	}
	if w.offlineIntervalDropped {
		s.warn(idx, finding{codeTimerOfflineIntervalDrop,
			"timer " + importer.Quote(label) + " used a different interval while offline upstream; only the online interval was kept"})
	}
}

func chatLineGate(timer *importer.ManifestTimer, t botTimer) {
	lines := math.Trunc(t.chatLines)
	if lines <= 0 {
		return
	}
	timer.MinChatLines = wholeInt(lines)
	timer.ChatWindowMinutes = chatLineWindowMinutes
}
