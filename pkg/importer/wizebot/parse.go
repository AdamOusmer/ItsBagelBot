// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"ItsBagelBot/internal/domain/perm"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

const (
	codeRowUnparseable   = "command_unparseable_skipped"
	codeTypeUnsupported  = "command_type_unsupported_skipped"
	codeDuplicateSkipped = "command_duplicate_skipped"
	codeResponseEmpty    = "command_response_empty"
	codeCostDropped      = "command_cost_dropped"
	codeSoundDropped     = "command_sound_dropped"
	codeRandomFlattened  = "command_random_lines_flattened"
	codeCountRemapped    = "command_count_remapped"
)

var (
	labelSpan         = regexp.MustCompile(`(?i)<span[^>]*>((?s:.*?))</span>`)
	htmlTag           = regexp.MustCompile(`<[^>]*>`)
	followerQualifier = regexp.MustCompile(importer.ReSpace + `+\([^)]*\)$`)
)

type candidate struct {
	row         wbRow
	name        string
	nameKey     []uint16
	aliasTokens []string
	typ         string
}

type notes struct {
	pending []importer.Diagnostic
	kept    []string
}

func (n *notes) add(code, message string) {
	n.pending = append(n.pending, importer.WarnDiag(-1, code, message))
	n.kept = append(n.kept, message)
}

func (n *notes) carry(diags []importer.Diagnostic) {
	n.pending = append(n.pending, diags...)
}

type parser struct {
	diags []importer.Diagnostic
}

func (p *parser) warn(code, message string) {
	p.diags = append(p.diags, importer.WarnDiag(-1, code, message))
}

func (p *parser) fail(code, message string) {
	p.diags = append(p.diags, importer.ErrDiag(-1, code, message))
}

func (p *parser) flush(n *notes, index int) {
	for _, d := range n.pending {
		d.ItemIndex = index
		p.diags = append(p.diags, d)
	}
}

func Parse(data []byte) (importer.ParseResult, error) {
	env, err := decodeEnvelope(data)
	if err != nil {
		return importer.ParseResult{}, err
	}
	p := &parser{}
	if env.malformed > 0 {
		p.warn(codeRowUnparseable, fmt.Sprintf(
			"skipped %d Wizebot row(s) that carry no readable command columns", env.malformed))
	}
	commands := p.collectCommands(p.pickRows(env.rows))
	return importer.ParseResult{Manifest: importer.Manifest{Commands: commands}, Diagnostics: p.diags}, nil
}

func (p *parser) pickRows(rows []wbRow) []candidate {
	var named []candidate
	for _, row := range rows {
		if c, ok := p.readCandidate(row); ok {
			named = append(named, c)
		}
	}
	supported := slices.DeleteFunc(named, func(c candidate) bool { return !p.keepType(c) })
	slices.SortStableFunc(supported, compareNames)
	return p.dropDuplicates(supported)
}

func (p *parser) readCandidate(row wbRow) (candidate, bool) {
	tokens := importer.FieldsJS(decodeEntities(row.aliases))
	name := ""
	if len(tokens) > 0 {
		name = importer.NormalizeName(tokens[0])
	}
	if name == "" {
		p.fail(importer.CodeNameInvalid, fmt.Sprintf("command %s normalizes to an empty name; skipped", importer.Quote(row.aliases)))
		return candidate{}, false
	}
	return candidate{row: row, name: name, nameKey: utf16.Encode([]rune(name)), aliasTokens: tokens[1:], typ: strings.ToUpper(importer.TrimJS(row.typ))}, true
}

func (p *parser) keepType(c candidate) bool {
	if c.typ == "SAY" || c.typ == "SAY_RANDOM" {
		return true
	}
	p.warn(codeTypeUnsupported, fmt.Sprintf(
		"command %s is a %s command, which posts no chat text; skipped", importer.Quote("!"+c.name), c.typ))
	return false
}

func compareNames(a, b candidate) int {
	return slices.Compare(a.nameKey, b.nameKey)
}

func (p *parser) dropDuplicates(cands []candidate) []candidate {
	seen := map[string]bool{}
	var out []candidate
	for _, c := range cands {
		if seen[c.name] {
			p.warn(codeDuplicateSkipped, fmt.Sprintf(
				"command %s appears more than once upstream (names are case sensitive there, not here); kept the first, skipped the rest",
				importer.Quote("!"+c.name)))
			continue
		}
		seen[c.name] = true
		out = append(out, c)
	}
	return out
}

func (p *parser) collectCommands(cands []candidate) []importer.ManifestCommand {
	var out []importer.ManifestCommand
	for _, c := range cands {
		n := &notes{}
		cmd, ok := p.buildCommand(c, n)
		if !ok {
			continue
		}
		p.flush(n, len(out))
		out = append(out, cmd)
	}
	return out
}

func (p *parser) buildCommand(c candidate, n *notes) (importer.ManifestCommand, bool) {
	responses := responseLines(c, n)
	if len(responses) == 0 {
		p.warn(codeResponseEmpty, fmt.Sprintf(
			"command %s publishes no text on the streaming website; skipped", importer.Quote("!"+c.name)))
		return importer.ManifestCommand{}, false
	}

	reportCost(c, n)
	reportSound(c, n)

	cmd := importer.ManifestCommand{Name: c.name, Responses: responses, Permission: permissionOf(c, n)}
	cmd.Aliases = aliasList(c, n)
	cmd.Warnings = n.kept
	cmd.SourceResponses, _ = importer.CanonicalizeResponse(decodeEntities(c.row.text), -1)
	return cmd, true
}

func responseLines(c candidate, n *notes) []string {
	translated := translateTags(decodeEntities(c.row.text))
	for _, tag := range translated.warns {
		n.add(importer.CodeVariableUnmapped,
			"response uses "+tag+", which has no equivalent here; left as literal text")
	}
	if translated.countRemapped {
		n.add(codeCountRemapped,
			"response uses $(cmd_count), imported as {count}: it now counts this command’s own runs from zero, not the running total Wizebot showed")
	}

	lines, diags := importer.CanonicalizeResponse(translated.text, -1)
	n.carry(diags)
	reportRandomLines(c, len(lines), n)
	return lines
}

func reportRandomLines(c candidate, lineCount int, n *notes) {
	if c.typ != "SAY_RANDOM" || lineCount < 2 {
		return
	}
	n.add(codeRandomFlattened, fmt.Sprintf(
		"command %s picked one of its %d lines at random upstream; all of them are posted here",
		importer.Quote("!"+c.name), lineCount))
}

func aliasList(c candidate, n *notes) []string {
	var out []string
	for _, token := range c.aliasTokens {
		alias := importer.NormalizeName(token)
		if alias == "" {
			n.add(importer.CodeAliasInvalid, fmt.Sprintf("alias %s normalizes to an empty name; dropped", importer.Quote(token)))
			continue
		}
		if alias == c.name || slices.Contains(out, alias) {
			continue
		}
		out = append(out, alias)
	}
	return out
}

func reportCost(c candidate, n *notes) {
	cost := importer.TrimJS(c.row.cost)
	if cost == "" || cost == "-" {
		return
	}
	n.add(codeCostDropped, fmt.Sprintf(
		"command %s cost %s upstream; imported commands are free to run", importer.Quote("!"+c.name), costPhrase(cost)))
}

func costPhrase(cost string) string {
	amount := cost[1:]
	switch cost[0] {
	case 'C':
		return amount + " channel currency"
	case 'B':
		return amount + " bits"
	}
	return importer.Quote(cost)
}

func reportSound(c candidate, n *notes) {
	if !c.row.sound {
		return
	}
	n.add(codeSoundDropped, fmt.Sprintf(
		"command %s also played a sound on stream; only its chat text is imported", importer.Quote("!"+c.name)))
}

func permissionOf(c candidate, n *notes) catalog.Perm {
	perms := make([]catalog.Perm, 0, 1)
	for _, label := range permissionLabels(c.row.permHTML) {
		perm, recognized := importer.MapPermission(label)
		if !recognized {
			n.add(importer.CodePermissionUnmapped, fmt.Sprintf(
				"command %s was limited to %s upstream, which has no equivalent here; widened to everyone",
				importer.Quote("!"+c.name), importer.Quote(label)))
		}
		perms = append(perms, perm)
	}
	return mostPermissive(perms)
}

func permissionLabels(html string) []string {
	var chips []string
	for _, m := range labelSpan.FindAllStringSubmatch(html, -1) {
		chips = append(chips, cleanLabel(m[1]))
	}
	if len(chips) == 0 {
		chips = []string{cleanLabel(html)}
	}
	return slices.DeleteFunc(chips, func(label string) bool { return label == "" })
}

func cleanLabel(raw string) string {
	text := raw
	for prev := ""; prev != text; {
		prev = text
		text = htmlTag.ReplaceAllString(text, "")
	}
	label := importer.TrimJS(decodeEntities(text))
	return importer.TrimJS(followerQualifier.ReplaceAllString(label, ""))
}

func mostPermissive(perms []catalog.Perm) catalog.Perm {
	if len(perms) == 0 {
		return catalog.PermEveryone
	}
	best := perm.Broadcaster.Rank()
	for _, level := range perms {
		best = min(best, level.Rank())
	}
	return perm.Levels()[best]
}
