// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

const (
	codeBuiltinSkipped      = "command_builtin_skipped"
	codeDisabledImported    = "command_disabled_imported"
	codeNameInvalid         = "command_name_invalid"
	codeActionPrefixDropped = "command_action_prefix_dropped"
	codeCommandsCapped      = "manifest_commands_capped"
	customType              = "custom"
	maxCommands             = importer.MaxCommands
)

var actionPrefixes = []string{".me ", "/me "}

type row struct {
	src  command
	name string
}

type state struct {
	diags      []importer.Diagnostic
	workBudget *workBudget
	fetchDefs  *importer.FetchDefs
	roleNames  map[string]string
	responses  map[string]string
}

func newState(env envelope) *state {
	st := &state{
		diags:      []importer.Diagnostic{},
		workBudget: newWorkBudget(),
		fetchDefs:  importer.NewFetchDefs(),
		roleNames:  map[string]string{},
		responses:  map[string]string{},
	}
	for _, r := range env.roles {
		st.roleNames[r.id] = r.name
	}
	for _, cmd := range env.commands {
		st.indexResponse(cmd)
	}
	return st
}

func (s *state) indexResponse(cmd command) {
	if cmd.kind != customType {
		return
	}
	for _, key := range append([]string{cmd.name}, cmd.aliases...) {
		norm := importer.NormalizeName(key)
		if _, taken := s.responses[norm]; norm != "" && !taken {
			s.responses[norm] = cmd.response
		}
	}
}

func (s *state) roleName(id string) string {
	if name, ok := s.roleNames[id]; ok {
		return name
	}
	return id
}

func (s *state) reference(name string) (string, bool) {
	response, ok := s.responses[importer.NormalizeName(name)]
	return response, ok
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
	env.commands = sortByName(env.commands)
	st := newState(env)

	commands, err := collect(env.commands, st)
	if err != nil {
		return importer.ParseResult{}, err
	}
	var manifest importer.Manifest
	if len(commands) > 0 {
		manifest.Commands = commands
	}
	if st.fetchDefs.Len() > 0 {
		manifest.Fetches = st.fetchDefs.List()
	}
	return importer.ParseResult{Manifest: manifest, Diagnostics: st.diags}, nil
}

func sortByName(rows []command) []command {
	sorted := slices.Clone(rows)
	collator := collate.New(language.English)
	slices.SortStableFunc(sorted, func(a, b command) int {
		if byName := collator.CompareString(importer.NormalizeName(a.name), importer.NormalizeName(b.name)); byName != 0 {
			return byName
		}
		return collator.CompareString(a.id, b.id)
	})
	return sorted
}

func collect(rows []command, st *state) ([]importer.ManifestCommand, error) {
	var out []importer.ManifestCommand
	for i, src := range rows {
		if len(out) >= maxCommands {
			st.skip(codeCommandsCapped, fmt.Sprintf("%d command(s) dropped past the %d-item import limit", len(rows)-i, maxCommands))
			break
		}
		item, ok, err := parseCommandRow(src, &notes{state: st, index: len(out)})
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, item)
		}
	}
	return out, nil
}

func parseCommandRow(src command, n *notes) (importer.ManifestCommand, bool, error) {
	r := row{src: src, name: importer.NormalizeName(src.name)}
	if refused(r, n.state) {
		return importer.ManifestCommand{}, false, nil
	}
	cmd := importer.ManifestCommand{Name: r.name}
	responses, err := commandResponses(r, n)
	if err != nil {
		return importer.ManifestCommand{}, false, err
	}
	cmd.Responses = responses
	cmd.Permission = commandPermission(r, n)
	return decorate(cmd, r, n), true, nil
}

func refused(r row, st *state) bool {
	if r.src.kind != customType {
		st.skip(codeBuiltinSkipped, fmt.Sprintf("%s is a built-in Fossabot command, not one of yours; skipped", importer.Quote(r.src.name)))
		return true
	}
	if importer.CommandNameProblem(r.name) != "" {
		message := fmt.Sprintf("command %s is not a usable command name; skipped", importer.Quote(r.src.name))
		st.diags = append(st.diags, importer.ErrDiag(-1, codeNameInvalid, message))
		return true
	}
	return false
}

func switchedOff(r row) bool {
	return !r.src.enabledOnline && !r.src.enabledOffline
}

func decorate(cmd importer.ManifestCommand, r row, n *notes) importer.ManifestCommand {
	if aliases := commandAliases(r, n); len(aliases) > 0 {
		cmd.Aliases = aliases
	}
	if cooldown := importer.ClampCooldown(float64(r.src.cooldownSeconds)); cooldown > 0 {
		cmd.CooldownSeconds = cooldown
	}
	if r.src.enabledOnline && !r.src.enabledOffline {
		cmd.OnlineOnly = true
	}
	if switchedOff(r) {
		cmd.Disabled = true
		n.add(codeDisabledImported, fmt.Sprintf("command %s is switched off upstream; imported turned off", importer.Quote(r.name)))
	}
	if len(n.kept) > 0 {
		cmd.Warnings = n.kept
	}
	if lines, _ := importer.CanonicalizeResponse(r.src.response, n.index); len(lines) > 0 {
		cmd.SourceResponses = lines
	}
	return cmd
}

func commandAliases(r row, n *notes) []string {
	var out []string
	seen := map[string]struct{}{r.name: {}}
	for _, raw := range r.src.aliases {
		alias := importer.NormalizeName(raw)
		if importer.CommandNameProblem(alias) != "" {
			n.add(importer.CodeAliasInvalid, fmt.Sprintf("alias %s of command %s cannot be a command name here; dropped", importer.Quote(raw), importer.Quote(r.name)))
			continue
		}
		if _, dup := seen[alias]; dup {
			continue
		}
		seen[alias] = struct{}{}
		out = append(out, alias)
	}
	return out
}

type resolvedRoles struct {
	perm     catalog.Perm
	unmapped []string
}

func commandPermission(r row, n *notes) catalog.Perm {
	if len(r.src.roleIDs) == 0 {
		return catalog.PermEveryone
	}
	resolved := resolveRoles(r.src.roleIDs, n.state)
	if len(resolved.unmapped) > 0 {
		quoted := make([]string, len(resolved.unmapped))
		for i, label := range resolved.unmapped {
			quoted[i] = importer.Quote(label)
		}
		verb := "have"
		if len(quoted) == 1 {
			verb = "has"
		}
		n.add(
			importer.CodePermissionUnmapped,
			fmt.Sprintf("command %s is granted to %s, which %s no equivalent here; imported as %s", importer.Quote(r.name), strings.Join(quoted, ", "), verb, resolved.perm),
		)
	}
	return resolved.perm
}

func resolveRoles(ids []string, st *state) resolvedRoles {
	var unmapped []string
	best := catalog.Perm("")
	for _, id := range ids {
		label := st.roleName(id)
		perm, recognized := importer.MapPermission(label)
		if recognized {
			best = widest(best, perm)
		} else {
			unmapped = append(unmapped, label)
		}
	}
	if best == "" {
		best = catalog.PermEveryone
	}
	return resolvedRoles{perm: best, unmapped: unmapped}
}

func widest(current, next catalog.Perm) catalog.Perm {
	if current == "" || slices.Index(importer.PermTiers, next) < slices.Index(importer.PermTiers, current) {
		return next
	}
	return current
}

func commandResponses(r row, n *notes) ([]string, error) {
	sink := importer.MakeFetchSlotSink(importer.FetchSlugFossabot, r.name, n.state.fetchDefs, &n.state.diags)
	text := stripActionPrefix(r, n)
	translated, err := translateVariables(text, translationContext{sink: sink, lookup: n.state.reference, workBudget: n.state.workBudget})
	if err != nil {
		return nil, err
	}
	for _, tok := range translated.warns {
		n.add(importer.CodeVariableUnmapped, fmt.Sprintf("response uses %s, which has no equivalent; left as literal text", tok))
	}

	lines, diags := importer.CanonicalizeResponse(flattenControls(translated.text), n.index)
	n.state.diags = append(n.state.diags, diags...)
	if len(lines) == 0 {
		n.state.diags = append(n.state.diags, emptyResponseDiag(r, n))
	}
	return lines, nil
}

func emptyResponseDiag(r row, n *notes) importer.Diagnostic {
	message := fmt.Sprintf("command %s has no usable response after translation", importer.Quote(r.name))
	if importer.TrimJS(r.src.response) == "" {
		message = fmt.Sprintf("command %s has no response", importer.Quote(r.name))
	}
	return importer.ErrDiag(n.index, importer.CodeResponseInvalid, message)
}

func isFlattened(c rune) bool {
	switch {
	case c <= 0x09, c == 0x0b, c == 0x0c, c >= 0x0e && c <= 0x1f, c == 0x7f:
		return true
	}
	return false
}

func flattenControls(text string) string {
	return strings.Map(func(c rune) rune {
		if isFlattened(c) {
			return ' '
		}
		return c
	}, text)
}

func stripActionPrefix(r row, n *notes) string {
	lead := importer.TrimStartJS(r.src.response)
	lowered := importer.LowerJS(lead)
	for _, prefix := range actionPrefixes {
		if strings.HasPrefix(lowered, prefix) {
			n.add(
				codeActionPrefixDropped,
				fmt.Sprintf("command %s was posted as a %s chat action; the text comes over, the action styling does not", importer.Quote(r.name), strings.TrimSpace(prefix)),
			)
			return lead[len(prefix):]
		}
	}
	return r.src.response
}
