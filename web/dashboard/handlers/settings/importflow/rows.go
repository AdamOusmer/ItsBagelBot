// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/rpc"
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
	merged, _ := c.blob(catalog.ModTimers)["timers"].([]any)
	merged = append([]any{}, merged...)
	for _, idx := range targets {
		merged = append(merged, c.timerDef(c.manifest.Timers[idx], idx))
	}
	err := c.patchModule(ctx, catalog.ModTimers, map[string]any{"timers": merged})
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

type triggerRule struct {
	Phrase   string `json:"phrase"`
	Response string `json:"response"`
	Match    string `json:"match"`
	Enabled  bool   `json:"enabled"`
}

func appendTriggers(existing string, added []importer.ManifestTrigger) (string, error) {
	existing = importer.TrimJS(existing)
	if strings.HasPrefix(existing, "[") {
		return appendTriggerRules(existing, added)
	}
	lines := triggerLines(existing)
	for _, trigger := range added {
		lines = append(lines, importer.TrimJS(trigger.Phrase)+" => "+importer.TrimJS(trigger.Response))
	}
	rules := strings.Join(lines, "\n")
	if strings.HasPrefix(rules, "[") {
		return appendTriggerRules("[]", added)
	}
	return rules, nil
}

func appendTriggerRules(existing string, added []importer.ManifestTrigger) (string, error) {
	array, text := existing, ""
	if !json.Valid([]byte(existing)) {
		array, text, _ = strings.Cut(existing, "\n")
	}
	var stored []map[string]json.RawMessage
	if json.Unmarshal([]byte(array), &stored) != nil {
		return "", rpc.Refusal("saved trigger rules could not be read", rpc.CodeInvalid)
	}
	var rules []any
	for _, rule := range stored {
		rules = append(rules, rule)
	}
	for _, trigger := range append(textTriggers(text), added...) {
		rules = append(rules, triggerRule{Phrase: importer.TrimJS(trigger.Phrase), Response: importer.TrimJS(trigger.Response), Match: "word", Enabled: true})
	}
	encoded, err := json.Marshal(rules)
	return string(encoded), err
}

func textTriggers(text string) []importer.ManifestTrigger {
	var triggers []importer.ManifestTrigger
	for _, line := range triggerLines(text) {
		if phrase, response, found := strings.Cut(line, "=>"); found {
			triggers = append(triggers, importer.ManifestTrigger{Phrase: phrase, Response: response})
		}
	}
	return triggers
}

func triggerLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if importer.TrimJS(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func (c *commit) validTriggers() []int {
	var valid []int
	for _, idx := range c.eligible("triggers", len(c.manifest.Triggers)) {
		if c.triggerValid(idx, c.manifest.Triggers[idx]) {
			valid = append(valid, idx)
		}
	}
	return valid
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

func (c *commit) saveTriggers(ctx context.Context, landed []int) error {
	added := make([]importer.ManifestTrigger, len(landed))
	for i, idx := range landed {
		added[i] = c.manifest.Triggers[idx]
	}
	existing, _ := c.blob(catalog.ModTriggers)["rules"].(string)
	rules, err := appendTriggers(existing, added)
	if err != nil {
		return err
	}
	return c.patchModule(ctx, catalog.ModTriggers, map[string]any{"rules": rules})
}

func (c *commit) applyTriggers(ctx context.Context) error {
	landed := c.validTriggers()
	if len(landed) == 0 {
		return nil
	}
	err := c.saveTriggers(ctx, landed)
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
