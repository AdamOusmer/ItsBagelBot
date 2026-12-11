// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
)

type gateField struct {
	label string
	min   int
	max   int
}

var (
	minLinesField = gateField{label: "minimum chat lines", min: 0, max: 100}
	windowField   = gateField{label: "chat window (minutes)", min: 1, max: 60}
)

func errText(err error) string { return "Error: " + err.Error() }

func decodeConfigs(raw []byte) map[string]any {
	out := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func timerLabel(t importer.ManifestTimer) string {
	return kit.UTF16Prefix(importer.TrimJS(t.Message), maxLabelLength)
}

func triggerLabel(t importer.ManifestTrigger) string {
	return kit.UTF16Prefix(importer.TrimJS(t.Phrase), maxLabelLength)
}

func quoteLabel(q importer.ManifestQuote) string {
	return kit.UTF16Prefix(importer.TrimJS(q.Text), maxLabelLength)
}

func (c *commit) clampGate(field gateField, value, idx int) int {
	bounded := min(max(value, field.min), field.max)
	if bounded != value {
		message := fmt.Sprintf("timer %q %s %d clamped to %d", timerLabel(c.manifest.Timers[idx]), field.label, value, bounded)
		c.diags = append(c.diags, importer.WarnDiag(idx, importer.CodeTimerGateClamped, message))
	}
	return bounded
}

func (c *commit) clampInterval(requested float64, idx int) float64 {
	interval := min(max(requested, importer.MinTimerIntervalSeconds), maxTimerInterval)
	if interval != requested {
		floor := ""
		if interval == importer.MinTimerIntervalSeconds {
			floor = " (engine floor)"
		}
		message := fmt.Sprintf("timer %q interval %ss clamped to %ss%s", timerLabel(c.manifest.Timers[idx]), importer.JSNumber(requested), importer.JSNumber(interval), floor)
		c.diags = append(c.diags, importer.WarnDiag(idx, importer.CodeIntervalClamped, message))
	}
	return interval
}

func (c *commit) timerDef(t importer.ManifestTimer, idx int) map[string]any {
	window := t.ChatWindowMinutes
	if window == 0 {
		window = defaultChatWindow
	}
	interval := c.clampInterval(t.IntervalSeconds, idx)
	minLines := c.clampGate(minLinesField, t.MinChatLines, idx)
	chatWindow := c.clampGate(windowField, window, idx)
	return map[string]any{
		"id": uuid.NewString(), "message": importer.TrimJS(t.Message), "intervalSeconds": interval,
		"enabled": true, "minChatLines": minLines, "chatWindowMinutes": chatWindow,
		"allowOffline": t.OnlineOnly != nil && !*t.OnlineOnly, "maxFiresPerStream": 0, "endsAt": "",
	}
}

func (c *commit) applyTimers(ctx context.Context) error {
	targets := c.eligible("timers", len(c.manifest.Timers))
	if len(targets) == 0 {
		return nil
	}
	merged, _ := c.blob("timers")["timers"].([]any)
	merged = append([]any{}, merged...)
	for _, idx := range targets {
		merged = append(merged, c.timerDef(c.manifest.Timers[idx], idx))
	}
	err := c.store.PatchModule(ctx, c.userID, ModulePatch{Name: "timers", Configs: map[string]any{"timers": merged}})
	if err == nil {
		c.applied.Timers += len(targets)
		return nil
	}
	for _, idx := range targets {
		if failure := c.failRow(rowRef{importer.FailedTimer, timerLabel(c.manifest.Timers[idx]), idx}, importer.ReasonModule, err); failure != nil {
			return failure
		}
	}
	return nil
}

func triggerLineProblem(t importer.ManifestTrigger) string {
	phrase, response := importer.TrimJS(t.Phrase), importer.TrimJS(t.Response)
	switch {
	case strings.Contains(phrase, "\n") || strings.Contains(response, "\n"):
		return "phrase and response must be single-line"
	case strings.HasPrefix(phrase, "#"):
		return "phrase must not start with '#' (comment marker)"
	case strings.Contains(phrase, "=>"):
		return "phrase must not contain \"=>\" (rule separator)"
	}
	return ""
}

func (c *commit) triggerLines(existing string) ([]string, []int) {
	lines := existingTriggerLines(existing)
	var landed []int
	for _, idx := range c.eligible("triggers", len(c.manifest.Triggers)) {
		trigger := c.manifest.Triggers[idx]
		if !c.triggerValid(idx, trigger) {
			continue
		}
		lines = append(lines, importer.TrimJS(trigger.Phrase)+" => "+importer.TrimJS(trigger.Response))
		landed = append(landed, idx)
	}
	return lines, landed
}

func existingTriggerLines(existing string) []string {
	var lines []string
	for _, line := range strings.Split(importer.TrimJS(existing), "\n") {
		if importer.TrimJS(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func (c *commit) triggerValid(idx int, trigger importer.ManifestTrigger) bool {
	problem := triggerLineProblem(trigger)
	if problem == "" {
		return true
	}
	c.diags = append(c.diags, importer.ErrDiag(idx, importer.CodeTriggerInvalid, problem))
	c.failures = append(c.failures, importer.FailedItem{Kind: importer.FailedTrigger, Name: triggerLabel(trigger), Reason: importer.ReasonInvalid})
	return false
}

func (c *commit) applyTriggers(ctx context.Context) error {
	if len(c.eligible("triggers", len(c.manifest.Triggers))) == 0 {
		return nil
	}
	existing, _ := c.blob("triggers")["rules"].(string)
	lines, landed := c.triggerLines(existing)
	if len(landed) == 0 {
		return nil
	}
	err := c.store.PatchModule(ctx, c.userID, ModulePatch{Name: "triggers", Configs: map[string]any{"rules": strings.Join(lines, "\n")}})
	if err == nil {
		c.applied.Triggers += len(landed)
		return nil
	}
	for _, idx := range landed {
		if failure := c.failRow(rowRef{importer.FailedTrigger, triggerLabel(c.manifest.Triggers[idx]), idx}, importer.ReasonModule, err); failure != nil {
			return failure
		}
	}
	return nil
}

type mergedTerms struct {
	value string
	diags []importer.Diagnostic
}

func splitTermList(s string) []string {
	if importer.TrimJS(s) == "" {
		return nil
	}
	var terms []string
	for _, part := range strings.Split(s, ",") {
		if trimmed := importer.TrimJS(part); trimmed != "" {
			terms = append(terms, trimmed)
		}
	}
	return terms
}

func mergeTermList(existing, imported []string) mergedTerms {
	terms := append([]string{}, existing...)
	seen := map[string]bool{}
	for _, term := range terms {
		seen[importer.LowerJS(term)] = true
	}
	dropped := 0
	for _, raw := range imported {
		term := importer.TrimJS(raw)
		key := importer.LowerJS(term)
		if term == "" || seen[key] {
			continue
		}
		seen[key] = true
		if len(terms) >= importer.MaxAutomodTerms {
			dropped++
		} else {
			terms = append(terms, term)
		}
	}
	merged := mergedTerms{value: strings.Join(terms, ",")}
	if dropped > 0 {
		message := fmt.Sprintf("%d term(s) dropped past the %d-term limit", dropped, importer.MaxAutomodTerms)
		merged.diags = []importer.Diagnostic{importer.WarnDiag(-1, importer.CodeAutomodTermsTooMany, message)}
	}
	return merged
}
