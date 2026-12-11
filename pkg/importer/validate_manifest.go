// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func ValidateManifest(m *Manifest) []Diagnostic {
	diags := []Diagnostic{}
	if m == nil {
		return diags
	}
	if IsEmptyStats(StatsOf(m)) && m.Automod == nil {
		diags = append(diags, WarnDiag(-1, CodeManifestEmpty, "manifest carries no items"))
	}
	diags = append(diags, walkKind(m.Commands, kindCommands, validateCommandItem)...)
	diags = append(diags, walkKind(m.Timers, kindTimers, validateTimerItem)...)
	diags = append(diags, walkKind(m.Triggers, kindTriggers, validateTriggerItem)...)
	diags = append(diags, walkKind(m.Quotes, kindQuotes, validateQuoteItem)...)
	if m.Automod != nil {
		diags = append(diags, automodDiags(m.Automod)...)
	}
	return diags
}

type collectionKind struct {
	noun         string
	limit        int
	overflowCode string
}

var (
	kindCommands = collectionKind{"commands", MaxCommands, CodeCommandTooMany}
	kindTimers   = collectionKind{"timers", MaxTimers, CodeTimerTooMany}
	kindTriggers = collectionKind{"triggers", MaxTriggers, CodeTriggerTooMany}
	kindQuotes   = collectionKind{"quotes", MaxQuotes, CodeQuoteTooMany}
)

func walkKind[T any](items []T, kind collectionKind, validate func(T, int) []Diagnostic) []Diagnostic {
	var out []Diagnostic
	for i, item := range items {
		if i >= kind.limit {
			message := fmt.Sprintf("only the first %d %s are imported", kind.limit, kind.noun)
			out = append(out, ErrDiag(i, kind.overflowCode, message))
			continue
		}
		out = append(out, validate(item, i)...)
	}
	return out
}

func automodDiags(terms *AutomodTerms) []Diagnostic {
	if len(terms.Block) <= MaxAutomodTerms && len(terms.Allow) <= MaxAutomodTerms {
		return nil
	}
	message := fmt.Sprintf("automod term lists truncated to %d entries per list at commit", MaxAutomodTerms)
	return []Diagnostic{WarnDiag(-1, CodeAutomodTermsTooMany, message)}
}

type commandItem struct {
	command ManifestCommand
	name    string
	index   int
}

func validateCommandItem(c ManifestCommand, index int) []Diagnostic {
	item := commandItem{command: c, name: NormalizeName(c.Name), index: index}
	var out []Diagnostic
	out = append(out, commandNameDiags(item)...)
	out = append(out, commandAliasDiags(item)...)
	out = append(out, commandResponseDiags(item)...)
	return append(out, commandTierDiags(c, index)...)
}

func commandNameDiags(item commandItem) []Diagnostic {
	problem := CommandNameProblem(item.name)
	if problem == "" {
		return nil
	}
	message := fmt.Sprintf("command name %s: %s", Quote(item.command.Name), problem)
	return []Diagnostic{ErrDiag(item.index, CodeNameInvalid, message)}
}

func commandAliasDiags(item commandItem) []Diagnostic {
	if len(item.command.Aliases) == 0 {
		return nil
	}
	normalized := make([]string, len(item.command.Aliases))
	for i, a := range item.command.Aliases {
		normalized[i] = NormalizeName(a)
	}
	problem := commandAliasesProblem(normalized)
	if problem == "" {
		return nil
	}
	message := fmt.Sprintf("aliases for %s: %s", Quote(item.name), problem)
	return []Diagnostic{ErrDiag(item.index, CodeAliasInvalid, message)}
}

func commandResponseDiags(item commandItem) []Diagnostic {
	if len(item.command.Responses) == 0 {
		return []Diagnostic{ErrDiag(item.index, CodeResponseInvalid, "command has no response")}
	}
	problem := commandResponseProblem(strings.Join(item.command.Responses, "\n"))
	if problem == "" {
		return nil
	}
	message := fmt.Sprintf("response for %s: %s", Quote(item.name), problem)
	return []Diagnostic{ErrDiag(item.index, CodeResponseInvalid, message)}
}

func commandTierDiags(c ManifestCommand, index int) []Diagnostic {
	var out []Diagnostic
	if c.Permission != "" && !slices.Contains(PermTiers, c.Permission) {
		message := fmt.Sprintf("permission %s is not one of everyone/sub/vip/mod/lead_mod/broadcaster", Quote(string(c.Permission)))
		out = append(out, ErrDiag(index, CodePermissionUnmapped, message))
	}
	cooldowns := []struct {
		label   string
		seconds float64
	}{{"cooldown", c.CooldownSeconds}, {"per-user cooldown", c.UserCooldownSeconds}}
	for _, cd := range cooldowns {
		if cd.seconds > MaxCooldownSeconds {
			message := fmt.Sprintf("%s %ss clamped to %ds at commit", cd.label, JSNumber(cd.seconds), MaxCooldownSeconds)
			out = append(out, WarnDiag(index, CodeCooldownClamped, message))
		}
	}
	return out
}

const nameRule = "command name must be 1-64 printable ASCII characters without spaces"

func CommandNameProblem(name string) string {
	if !validNameLength(name) || !printableASCII(name) {
		return nameRule
	}
	return ""
}

func validNameLength(name string) bool {
	return len(name) > 0 && len(name) <= maxCommandNameLen
}

func printableASCII(name string) bool {
	for i := 0; i < len(name); i++ {
		if name[i] <= 0x20 || name[i] > 0x7e {
			return false
		}
	}
	return true
}

const aliasRule = "aliases must each be a valid command name, unique, and at most 25 in total"

func commandAliasesProblem(aliases []string) string {
	if len(aliases) > maxCommandAliases {
		return aliasRule
	}
	seen := map[string]struct{}{}
	for _, alias := range aliases {
		if aliasTaken(alias, seen) {
			return aliasRule
		}
		seen[LowerJS(alias)] = struct{}{}
	}
	return ""
}

func aliasTaken(alias string, seen map[string]struct{}) bool {
	if CommandNameProblem(alias) != "" {
		return true
	}
	_, hit := seen[LowerJS(alias)]
	return hit
}

const responseRule = "command response must be 1-5 lines, each 1-500 characters without control characters"

func commandResponseProblem(response string) string {
	if len(response) == 0 {
		return responseRule
	}
	lines := strings.Split(response, "\n")
	if len(lines) > MaxResponseLines {
		return responseRule
	}
	if slices.ContainsFunc(lines, invalidResponseLine) {
		return responseRule
	}
	return ""
}

func invalidResponseLine(line string) bool {
	if len(line) == 0 || len(line) > MaxResponseLineBytes {
		return true
	}
	return hasControlChars(line)
}

func hasControlChars(line string) bool {
	for _, r := range line {
		if r < 0x20 {
			return true
		}
	}
	return false
}

func validateTimerItem(t ManifestTimer, index int) []Diagnostic {
	var out []Diagnostic
	if TrimJS(t.Message) == "" {
		out = append(out, ErrDiag(index, CodeTimerMessageEmpty, "timer has no message"))
	}
	if t.IntervalSeconds < MinTimerIntervalSeconds {
		message := fmt.Sprintf("interval %ss clamped to %ds at commit (engine floor)", JSNumber(t.IntervalSeconds), MinTimerIntervalSeconds)
		out = append(out, WarnDiag(index, CodeIntervalClamped, message))
	}
	return append(out, timerGateDiags(t, index)...)
}

func timerGateDiags(t ManifestTimer, index int) []Diagnostic {
	fields := []struct {
		key   string
		value int
	}{{"min_chat_lines", t.MinChatLines}, {"chat_window_minutes", t.ChatWindowMinutes}}
	var out []Diagnostic
	for _, f := range fields {
		if f.value < 0 {
			message := "timer " + f.key + " must be a non-negative number; got " + strconv.Itoa(f.value)
			out = append(out, ErrDiag(index, CodeTimerGateInvalid, message))
		}
	}
	return out
}

func validateTriggerItem(tr ManifestTrigger, index int) []Diagnostic {
	if TrimJS(tr.Phrase) != "" && TrimJS(tr.Response) != "" {
		return nil
	}
	message := "trigger needs both a phrase and a response; got phrase=" + Quote(tr.Phrase)
	return []Diagnostic{ErrDiag(index, CodeTriggerInvalid, message)}
}

func validateQuoteItem(qt ManifestQuote, index int) []Diagnostic {
	var out []Diagnostic
	text := TrimJS(qt.Text)
	if text == "" || len(text) > maxQuoteTextLen {
		message := fmt.Sprintf("quote text must be 1-%d bytes", maxQuoteTextLen)
		out = append(out, ErrDiag(index, CodeQuoteTextInvalid, message))
	}
	if qt.CreatedAt != "" && !isRFC3339(qt.CreatedAt) {
		out = append(out, ErrDiag(index, CodeQuoteDateInvalid, "created_at must be RFC 3339 (e.g. 2026-01-31T12:00:00Z)"))
	}
	return out
}
