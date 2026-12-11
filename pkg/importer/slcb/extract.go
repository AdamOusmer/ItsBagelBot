// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"ItsBagelBot/pkg/importer"
)

var (
	commandNameColumns     = []string{"name", "commandname", "command"}
	commandResponseColumns = []string{"response", "responsetext", "commandresponse"}
	commandPermColumns     = []string{"permission", "permissionname", "permlvl", "permlevel"}
	commandCooldownColumns = []string{"cooldown", "cooldownseconds", "globalcooldown"}
	commandEnabledColumns  = []string{"enabled", "active", "isenabled"}
	commandTypeColumns     = []string{"type", "commandtype"}

	timerMessageColumns = []string{"message", "response", "text"}
	timerMinutesColumns = []string{"interval", "intervalminutes", "intervalmins"}
	timerSecondsColumns = []string{"intervalseconds", "intervalsec"}

	quoteTextColumns   = []string{"quote", "quotetext", "text", "message"}
	quoteDateColumns   = []string{"date", "createdate", "creationdate", "createdat", "datetime"}
	quoteAuthorColumns = []string{"addedby", "author", "creator"}
)

const defaultTimerIntervalSeconds = 600

type sectionContext struct {
	request   context.Context
	db        *database
	tables    map[string]string
	diags     []importer.Diagnostic
	fetchDefs *importer.FetchDefs
}

func missingTableNotes(tables map[string]string) []importer.Diagnostic {
	sections := []struct {
		label      string
		candidates []string
	}{
		{"commands", commandTableCandidates},
		{"timers", timerTableCandidates},
		{"quotes", quoteTableCandidates},
	}
	var notes []importer.Diagnostic
	for _, section := range sections {
		if findTable(tables, section.candidates) == "" {
			notes = append(notes, manifestWarn("no \""+section.label+"\" table found in Chatbot.db; that section was skipped"))
		}
	}
	return notes
}

func manifestWarn(message string) importer.Diagnostic {
	return importer.WarnDiag(-1, codeManifestSourceNote, message)
}

func reindex(diags []importer.Diagnostic, idx int) {
	for i := range diags {
		diags[i].ItemIndex = idx
	}
}

type tableSource struct {
	tables  []string
	columns []string
}

var (
	commandSource = tableSource{commandTableCandidates, slices.Concat(commandNameColumns, commandResponseColumns, commandPermColumns, commandCooldownColumns, commandEnabledColumns, commandTypeColumns)}
	timerSource   = tableSource{timerTableCandidates, slices.Concat(timerMessageColumns, timerMinutesColumns, timerSecondsColumns)}
	quoteSource   = tableSource{quoteTableCandidates, slices.Concat(quoteTextColumns, quoteDateColumns, quoteAuthorColumns)}
)

func readTable(ctx *sectionContext, source tableSource) []row {
	table := findTable(ctx.tables, source.tables)
	if table == "" {
		return nil
	}
	rows, stop, err := ctx.db.selectAll(ctx.request, table, source.columns)
	if err != nil {
		ctx.diags = append(ctx.diags, manifestWarn("could not read the \""+string(table)+"\" table: "+jsError(err)))
		return nil
	}
	switch stop {
	case scanRowCap:
		limit := strconv.Itoa(maxScanRows)
		ctx.diags = append(ctx.diags, manifestWarn("the \""+string(table)+"\" table has more than "+limit+" rows; only the first "+limit+" were imported"))
	case scanByteCap:
		ctx.diags = append(ctx.diags, manifestWarn("the \""+string(table)+"\" table holds too much text; only the first "+strconv.Itoa(len(rows))+" rows were imported"))
	}
	return rows
}

func extractCommands(ctx *sectionContext) []importer.ManifestCommand {
	var entries []importer.ManifestCommand
	var allWarns [][]importer.Diagnostic
	for _, r := range readTable(ctx, commandSource) {
		if isJunkCommandRow(r) {
			continue
		}
		cmd, warns := buildCommandRow(r, ctx)
		entries = append(entries, cmd)
		allWarns = append(allWarns, warns)
	}
	return orderStable(entries, allWarns, func(c importer.ManifestCommand) string { return importer.NormalizeName(c.Name) }, &ctx.diags)
}

func isJunkCommandRow(r row) bool {
	name, present := r.first(commandNameColumns)
	return !present || importer.TrimJS(name) == ""
}

func isDisabledCommandRow(r row) bool {
	enabled, present := r.first(commandEnabledColumns)
	if !present {
		return false
	}
	switch importer.LowerJS(importer.TrimJS(enabled)) {
	case "1", "true", "yes":
		return false
	}
	return true
}

func buildCommandRow(r row, ctx *sectionContext) (importer.ManifestCommand, []importer.Diagnostic) {
	nameRaw, _ := r.first(commandNameColumns)
	normName := importer.NormalizeName(nameRaw)
	response, _ := r.first(commandResponseColumns)

	sink := importer.MakeFetchSlotSink(importer.FetchSlugSlcb, normName, ctx.fetchDefs, &ctx.diags)
	res := translateVariables(response, normName, sink)
	lines, canonDiags := importer.CanonicalizeResponse(res.text, 0)

	sourceLines, _ := importer.CanonicalizeResponse(response, 0)
	cmd := importer.ManifestCommand{Name: nameRaw, Responses: lines}
	if len(sourceLines) > 0 {
		cmd.SourceResponses = sourceLines
	}
	warns := slices.Concat(res.diags, canonDiags)

	warns = applyRowPermission(r, &cmd, warns)
	applyRowCooldown(r, &cmd)
	warns = applyRowDisabled(r, &cmd, warns)

	quotedName := importer.Quote(normName)
	if res.external || strings.Contains(importer.LowerJS(r.valueOf(commandTypeColumns)), "script") {
		warns = append(warns, importer.WarnDiag(-1, codeScriptDependent,
			"command "+quotedName+" depends on a script or external API/file call; that part stays literal text until re-implemented here"))
	}
	if len(lines) == 0 {
		warns = append(warns, importer.ErrDiag(-1, importer.CodeResponseInvalid,
			"command "+quotedName+" has no usable response after normalization"))
	}
	return cmd, warns
}

func applyRowDisabled(r row, cmd *importer.ManifestCommand, warns []importer.Diagnostic) []importer.Diagnostic {
	if !isDisabledCommandRow(r) {
		return warns
	}
	cmd.Disabled = true
	return append(warns, importer.WarnDiag(-1, codeCommandDisabledImport,
		"command "+importer.Quote(importer.NormalizeName(cmd.Name))+" is disabled upstream; imported turned off"))
}

func applyRowPermission(r row, cmd *importer.ManifestCommand, warns []importer.Diagnostic) []importer.Diagnostic {
	raw, present := r.first(commandPermColumns)
	if !present {
		return warns
	}
	perm, diags := mapPermissionSLCB(raw)
	cmd.Permission = perm
	return append(warns, diags...)
}

func applyRowCooldown(r row, cmd *importer.ManifestCommand) {
	raw, present := r.first(commandCooldownColumns)
	if !present {
		return
	}
	secs, ok := parseDecimalInt(importer.TrimJS(raw))
	if clamped := importer.ClampCooldown(float64(secs)); ok && clamped > 0 {
		cmd.CooldownSeconds = clamped
	}
}

type timerRow struct {
	entry     importer.ManifestTimer
	warns     []importer.Diagnostic
	defaulted bool
}

func extractTimers(ctx *sectionContext) []importer.ManifestTimer {
	var entries []importer.ManifestTimer
	var allWarns [][]importer.Diagnostic
	defaultedInterval := false
	for _, r := range readTable(ctx, timerSource) {
		t, ok := parseTimerRow(r)
		if !ok {
			continue
		}
		defaultedInterval = defaultedInterval || t.defaulted
		entries = append(entries, t.entry)
		allWarns = append(allWarns, t.warns)
	}

	sorted := orderStable(entries, allWarns, func(t importer.ManifestTimer) string { return t.Message }, &ctx.diags)

	if defaultedInterval {
		ctx.diags = append(ctx.diags, manifestWarn(
			"Chatbot.db stores the timer interval globally, not per timer; every imported timer defaults to "+
				strconv.Itoa(defaultTimerIntervalSeconds)+"s, adjust in the dashboard"))
	}
	return sorted
}

func parseTimerRow(r row) (timerRow, bool) {
	message, present := r.first(timerMessageColumns)
	if !present || importer.TrimJS(message) == "" {
		return timerRow{}, false
	}

	seconds, known := timerInterval(r)
	if !known {
		seconds = defaultTimerIntervalSeconds
	}

	res := translateVariables(message, "", nil)
	translated := importer.TrimJS(res.text)
	if translated == "" {
		return timerRow{}, false
	}
	return timerRow{
		entry:     importer.ManifestTimer{Message: translated, IntervalSeconds: float64(seconds)},
		warns:     slices.Clone(res.diags),
		defaulted: !known,
	}, true
}

func timerInterval(r row) (int, bool) {
	if minutes, ok := positiveInt(r.valueOf(timerMinutesColumns)); ok {
		return minutes * 60, true
	}
	return positiveInt(r.valueOf(timerSecondsColumns))
}

func positiveInt(raw string) (int, bool) {
	n, ok := parseDecimalInt(importer.TrimJS(raw))
	return n, ok && n > 0
}

type quoteRow struct {
	entry importer.ManifestQuote
	warns []importer.Diagnostic
}

func extractQuotes(ctx *sectionContext) []importer.ManifestQuote {
	var entries []importer.ManifestQuote
	var allWarns [][]importer.Diagnostic
	for _, r := range readTable(ctx, quoteSource) {
		parsed, ok := parseQuoteRow(r)
		if !ok {
			continue
		}
		entries = append(entries, parsed.entry)
		allWarns = append(allWarns, parsed.warns)
	}
	return orderStable(entries, allWarns, func(q importer.ManifestQuote) string { return q.Text }, &ctx.diags)
}

func parseQuoteRow(r row) (quoteRow, bool) {
	raw, present := r.first(quoteTextColumns)
	text := importer.TrimJS(raw)
	if !present || text == "" {
		return quoteRow{}, false
	}

	q := importer.ManifestQuote{Text: text}
	var warns []importer.Diagnostic

	if author, ok := r.first(quoteAuthorColumns); ok {
		q.AddedBy = importer.TrimJS(author)
	}
	if date, ok := r.first(quoteDateColumns); ok {
		if ts, parsed := parseQuoteDate(date); parsed {
			q.CreatedAt = ts
		} else {
			warns = append(warns, quoteDateDiag(date))
		}
	}
	return quoteRow{entry: q, warns: warns}, true
}

func quoteDateDiag(dateRaw string) importer.Diagnostic {
	return importer.WarnDiag(-1, codeQuoteDateUnparsed,
		"quote date "+importer.Quote(dateRaw)+" uses a format this importer does not know; imported without a date")
}

func utf16Key(s string) []uint16 {
	return utf16.Encode([]rune(s))
}

func orderStable[T any](items []T, warns [][]importer.Diagnostic, key func(T) string, sink *[]importer.Diagnostic) []T {
	keys := make([][]uint16, len(items))
	order := make([]int, len(items))
	for i, item := range items {
		keys[i] = utf16Key(key(item))
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return slices.Compare(keys[order[a]], keys[order[b]]) < 0
	})
	sorted := make([]T, 0, len(items))
	for slot, i := range order {
		sorted = append(sorted, items[i])
		reindex(warns[i], slot)
		*sink = append(*sink, warns[i]...)
	}
	return sorted
}
