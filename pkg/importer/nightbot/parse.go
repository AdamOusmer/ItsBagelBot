// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"fmt"
	"strings"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

const (
	codeCommandUnparseable    = "command_unparseable_skipped"
	codeCommandNameInvalid    = "command_name_invalid"
	codeCommandRegularWidened = "command_regular_widened"
	codeTimerUnparseable      = "timer_unparseable_skipped"
	codeTimerDisabledSkipped  = "timer_disabled_skipped"
	codeTimerVariableUnmapped = "timer_variable_unmapped"
	codeTimerMessageTruncated = "timer_message_truncated"
	codeTimerLineDropped      = "timer_message_line_dropped"
	codeAutomodRegexSkipped   = "automod_term_regex_skipped"
	codeAutomodTermsCapped    = "automod_terms_capped"
)

const lineWindowMinutes = 5

type state struct {
	diags     []importer.Diagnostic
	fetchDefs *importer.FetchDefs
}

func (s *state) skip(code, message string) {
	s.diags = append(s.diags, importer.WarnDiag(-1, code, message))
}

type notes struct {
	state *state
	index int
	kept  []string
}

func (n *notes) add(code, message string) {
	n.state.diags = append(n.state.diags, importer.WarnDiag(n.index, code, message))
	n.kept = append(n.kept, message)
}

func Parse(data []byte) (importer.ParseResult, error) {
	env, err := decodeEnvelope(data)
	if err != nil {
		return importer.ParseResult{}, err
	}
	st := &state{diags: []importer.Diagnostic{}, fetchDefs: importer.NewFetchDefs()}

	commands := collect(env.commands, st, parseCommandRow)
	timers := collect(env.timers, st, parseTimerRow)
	block := parseBlacklist(env.blacklist, st)

	var manifest importer.Manifest
	if len(commands) > 0 {
		manifest.Commands = commands
	}
	if st.fetchDefs.Len() > 0 {
		manifest.Fetches = st.fetchDefs.List()
	}
	if len(timers) > 0 {
		manifest.Timers = timers
	}
	if len(block) > 0 {
		manifest.Automod = &importer.AutomodTerms{Block: block}
	}
	return importer.ParseResult{Manifest: manifest, Diagnostics: st.diags}, nil
}

func collect[T any](rows []importer.Row, st *state, parseRow func(importer.Row, *notes) (T, bool)) []T {
	var out []T
	for _, row := range rows {
		if item, ok := parseRow(row, &notes{state: st, index: len(out)}); ok {
			out = append(out, item)
		}
	}
	return out
}

type command struct {
	name     string
	message  string
	level    string
	cooldown float64
}

func readCommand(row importer.Row, n *notes) (command, bool) {
	if !looksLikeCommand(row) {
		n.state.skip(codeCommandUnparseable, "skipped one Nightbot row that carries no name/message pair")
		return command{}, false
	}
	raw := importer.AsStr(row["name"])
	name := importer.NormalizeName(raw)
	if name == "" {
		message := fmt.Sprintf("command %s normalizes to an empty name; skipped", importer.Quote(raw))
		n.state.diags = append(n.state.diags, importer.ErrDiag(-1, codeCommandNameInvalid, message))
		return command{}, false
	}
	return command{
		name:     name,
		message:  importer.AsStr(row["message"]),
		level:    importer.AsStr(row["userLevel"]),
		cooldown: importer.ClampCooldown(float64(importer.TruncInt(row["coolDown"]))),
	}, true
}

func parseCommandRow(row importer.Row, n *notes) (importer.ManifestCommand, bool) {
	src, ok := readCommand(row, n)
	if !ok {
		return importer.ManifestCommand{}, false
	}
	cmd := importer.ManifestCommand{Name: src.name}
	cmd.Responses = commandResponses(src, n)
	cmd.Permission = commandPermission(src, n)
	if lines, _ := importer.CanonicalizeResponse(src.message, n.index); len(lines) > 0 {
		cmd.SourceResponses = lines
	}
	if src.cooldown > 0 {
		cmd.CooldownSeconds = src.cooldown
	}
	if len(n.kept) > 0 {
		cmd.Warnings = n.kept
	}
	return cmd, true
}

func commandPermission(src command, n *notes) catalog.Perm {
	perm, recognized := importer.MapPermission(src.level)
	if !recognized {
		n.add(
			importer.CodePermissionUnmapped,
			fmt.Sprintf("command %s requires user level %s, which has no equivalent here; widened to everyone", importer.Quote(src.name), importer.Quote(src.level)),
		)
	} else if strings.ToLower(importer.TrimJS(src.level)) == "regular" {
		n.add(
			codeCommandRegularWidened,
			fmt.Sprintf("command %s was limited to Nightbot regulars; there is no regular tier here, so it is open to everyone (widening)", importer.Quote(src.name)),
		)
	}
	return perm
}

func commandResponses(src command, n *notes) []string {
	sink := importer.MakeFetchSlotSink(importer.FetchSlugNightbot, src.name, n.state.fetchDefs, &n.state.diags)
	translated := translateVariables(src.message, sink)
	for _, tok := range translated.Warns {
		n.add(importer.CodeVariableUnmapped, fmt.Sprintf("response uses %s, which has no equivalent; left as literal text", tok))
	}
	if translated.JSONFetch {
		n.add(
			importer.CodeVariableUnmapped,
			fmt.Sprintf("command %s fetched JSON and picked fields out of it with $(eval …); the imported definition returns the whole response until you set a JSON path under Commands → Fetch definitions", importer.Quote(src.name)),
		)
	}

	lines, diags := importer.CanonicalizeResponse(translated.Text, n.index)
	n.state.diags = append(n.state.diags, diags...)
	if len(lines) == 0 {
		n.state.diags = append(n.state.diags, emptyResponseDiag(src, n.index))
	}
	return lines
}

func emptyResponseDiag(src command, idx int) importer.Diagnostic {
	message := fmt.Sprintf("command %s has no usable response after translation", importer.Quote(src.name))
	if importer.TrimJS(src.message) == "" {
		message = fmt.Sprintf("command %s has no response", importer.Quote(src.name))
	}
	return importer.ErrDiag(idx, importer.CodeResponseInvalid, message)
}

type timer struct {
	label           string
	message         string
	intervalMinutes float64
	lineGate        int
	enabled         bool
}

func readTimer(row importer.Row, n *notes) (timer, bool) {
	if !looksLikeTimer(row) {
		n.state.skip(codeTimerUnparseable, "skipped one Nightbot timer row that carries no message/interval pair")
		return timer{}, false
	}
	label := importer.TrimJS(importer.AsStr(row["name"]))
	if label == "" {
		label = "(unnamed)"
	}
	enabled, isBool := row["enabled"].(bool)
	return timer{
		label:           label,
		message:         importer.AsStr(row["message"]),
		intervalMinutes: importer.NumOrZero(row["interval"]),
		lineGate:        importer.TruncInt(row["lines"]),
		enabled:         enabled || !isBool,
	}, true
}

func parseTimerRow(row importer.Row, n *notes) (importer.ManifestTimer, bool) {
	src, ok := readTimer(row, n)
	if !ok {
		return importer.ManifestTimer{}, false
	}
	if !src.enabled {
		n.state.skip(codeTimerDisabledSkipped, fmt.Sprintf("timer %s is disabled upstream and was skipped", importer.Quote(src.label)))
		return importer.ManifestTimer{}, false
	}

	message := timerMessage(src, n)
	if importer.TrimJS(message) == "" {
		text := fmt.Sprintf("timer %s has no usable message after translation", importer.Quote(src.label))
		n.state.diags = append(n.state.diags, importer.ErrDiag(n.index, importer.CodeTimerMessageEmpty, text))
	}

	onlineOnly := true
	out := importer.ManifestTimer{
		Message:         message,
		IntervalSeconds: float64(max(0, importer.ClampTrunc(src.intervalMinutes*60))),
		OnlineOnly:      &onlineOnly,
	}
	if src.lineGate > 0 {
		out.MinChatLines = src.lineGate
		out.ChatWindowMinutes = lineWindowMinutes
	}
	return out, true
}

func timerMessage(src timer, n *notes) string {
	translated := translateVariables(src.message, nil)
	for _, tok := range translated.Warns {
		message := fmt.Sprintf("timer message uses %s, which has no equivalent; left as literal text", tok)
		n.state.diags = append(n.state.diags, importer.WarnDiag(n.index, codeTimerVariableUnmapped, message))
	}

	lines, diags := importer.CanonicalizeResponse(translated.Text, n.index)
	for _, d := range diags {
		n.state.diags = append(n.state.diags, asTimerDiag(d))
	}
	return strings.Join(lines, "\n")
}

func asTimerDiag(d importer.Diagnostic) importer.Diagnostic {
	switch d.Code {
	case importer.CodeResponseTruncated:
		d.Code = codeTimerMessageTruncated
	case importer.CodeResponseLineDropped:
		d.Code = codeTimerLineDropped
	}
	return d
}

func parseBlacklist(terms []string, st *state) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, raw := range terms {
		term := importer.TrimJS(raw)
		key := importer.LowerJS(term)
		if _, dup := seen[key]; term == "" || dup {
			continue
		}
		if strings.HasPrefix(term, "~/") {
			st.skip(codeAutomodRegexSkipped, fmt.Sprintf("blacklist entry %s is a regex pattern; automod matches literal terms, so it was skipped", importer.Quote(term)))
			continue
		}
		seen[key] = struct{}{}
		out = append(out, term)
	}
	return capTerms(out, st)
}

func capTerms(terms []string, st *state) []string {
	if len(terms) <= importer.MaxAutomodTerms {
		return terms
	}
	st.skip(
		codeAutomodTermsCapped,
		fmt.Sprintf("%d blacklist terms dropped past the %d-term limit", len(terms)-importer.MaxAutomodTerms, importer.MaxAutomodTerms),
	)
	return terms[:importer.MaxAutomodTerms]
}
