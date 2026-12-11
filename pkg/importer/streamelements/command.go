// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"errors"
	"slices"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

type botCommand struct {
	command        string
	regex          string
	reply          string
	aliases        []string
	keywords       []string
	cooldownUser   float64
	cooldownGlobal float64
	responseType   string
	accessLevel    float64
	cost           float64
	enabled        *bool
	enabledOnline  *bool
	enabledOffline *bool
}

type commandDraft struct {
	c      botCommand
	name   string
	online bool
	perm   catalog.Perm
	lines  []string
}

func decodeBotCommand(entry any) (botCommand, error) {
	e, ok := entryObject(entry)
	if !ok {
		return botCommand{}, errors.New("command entry must be an object")
	}
	cooldown := objectOrNil(e["cooldown"])
	return botCommand{
		command:        importer.AsStr(e["command"]),
		regex:          importer.AsStr(e["regex"]),
		reply:          importer.AsStr(e["reply"]),
		aliases:        importer.StrList(e["aliases"]),
		keywords:       importer.StrList(e["keywords"]),
		cooldownUser:   importer.NumOrZero(cooldown["user"]),
		cooldownGlobal: importer.NumOrZero(cooldown["global"]),
		responseType:   importer.AsStr(e["type"]),
		accessLevel:    importer.NumOrZero(e["accessLevel"]),
		cost:           importer.NumOrZero(e["cost"]),
		enabled:        optionalFlag(e["enabled"]),
		enabledOnline:  optionalFlag(e["enabledOnline"]),
		enabledOffline: optionalFlag(e["enabledOffline"]),
	}, nil
}

func (s *parseState) parseCommands(entries []any) {
	for _, entry := range entries {
		c, err := decodeBotCommand(entry)
		if err != nil {
			s.warn(-1, finding{codeCommandUnparseable, "skipped one unparseable StreamElements command entry: " + err.Error()})
			continue
		}
		if problem, excluded := commandExclusion(c); excluded {
			s.warn(-1, problem)
			continue
		}
		s.appendCommand(c)
	}
}

func commandExclusion(c botCommand) (finding, bool) {
	if importer.TrimJS(c.regex) == "" {
		return finding{}, false
	}
	return finding{codeCommandRegexSkipped,
		"command " + importer.Quote(c.command) + " uses a regex trigger (" + c.regex + "); regex commands have no equivalent here and were skipped"}, true
}

func disabledUpstream(c botCommand) bool {
	if !flag(c.enabled) {
		return true
	}
	return !flag(c.enabledOnline) && !flag(c.enabledOffline)
}

func (n *noteSink) disabledNote(d *commandDraft) {
	if !disabledUpstream(d.c) {
		return
	}
	scope := ""
	if flag(d.c.enabled) {
		scope = " both online and offline"
	}
	n.add(finding{codeCommandDisabledImported,
		"command " + importer.Quote(d.name) + " is disabled" + scope + " upstream; imported turned off"})
}

func (s *parseState) appendCommand(c botCommand) {
	d := &commandDraft{c: c, name: importer.NormalizeName(c.command), online: flag(c.enabledOnline)}
	idx := len(s.manifest.Commands)
	sink := &noteSink{idx: idx, state: s, fetch: s.fetchSlotsFor(d)}

	sink.disabledNote(d)
	text := sink.lossyNotes(d)
	lines, respDiags := importer.CanonicalizeResponse(text, idx)
	d.lines = lines

	cmd := assembleCommand(d, sink)
	cmd.Disabled = disabledUpstream(c)
	s.manifest.Commands = append(s.manifest.Commands, cmd)
	s.diags = append(s.diags, respDiags...)
	s.emptyResponseError(d, idx)
	s.keywordsToTriggers(d)
}

func (n *noteSink) lossyNotes(d *commandDraft) string {
	if !d.online && flag(d.c.enabledOffline) {
		n.add(finding{codeCommandOfflineOnlyWidened,
			"command " + importer.Quote(d.name) + " runs only while offline upstream; imported as always available (widening)"})
	}
	n.responseTypeNote(d)
	if d.c.cost > 0 {
		n.add(finding{codeCommandCostUnsupported,
			"command " + importer.Quote(d.name) + " costs " + importer.JSNumber(d.c.cost) + " loyalty points upstream; loyalty gating is not supported, so it is free here"})
	}
	n.accessLevelNote(d)
	text, warns := translateVariables(d.c.reply, n.fetch)
	for _, tok := range warns {
		n.add(finding{importer.CodeVariableUnmapped, "response uses " + tok + ", " + unmappedClause(tok)})
	}
	return text
}

func (n *noteSink) responseTypeNote(d *commandDraft) {
	name := importer.Quote(d.name)
	switch importer.LowerJS(importer.TrimJS(d.c.responseType)) {
	case "", "say":
	case "reply":
		n.add(finding{codeCommandTypeReply, "command " + name + " replies natively upstream; it posts as a normal chat message here"})
	case "whisper":
		n.add(finding{codeCommandTypeWhisper, "command " + name + " whispered its response upstream; the response posts publicly here"})
	default:
		n.add(finding{codeCommandTypeUnknown,
			"command " + name + " has unknown response type " + importer.Quote(d.c.responseType) + "; posting as a normal chat message"})
	}
}

func (n *noteSink) accessLevelNote(d *commandDraft) {
	perm, recognized := mapAccessLevel(d.c.accessLevel)
	d.perm = perm
	if recognized {
		return
	}
	level := importer.JSNumber(d.c.accessLevel)
	n.add(finding{importer.CodePermissionUnmapped,
		"command " + importer.Quote(d.name) + " requires accessLevel " + level + " (" + levelLabel(d.c.accessLevel) + "), which has no equivalent here; widened to everyone"})
}

func assembleCommand(d *commandDraft, sink *noteSink) importer.ManifestCommand {
	sourceLines, _ := importer.CanonicalizeResponse(d.c.reply, sink.idx)
	aliases := collectAliases(d, sink)
	return importer.ManifestCommand{
		Name:                d.name,
		Responses:           d.lines,
		SourceResponses:     sourceLines,
		Aliases:             aliases,
		Permission:          d.perm,
		CooldownSeconds:     importer.ClampCooldown(d.c.cooldownGlobal),
		UserCooldownSeconds: importer.ClampCooldown(d.c.cooldownUser),
		OnlineOnly:          d.online && !flag(d.c.enabledOffline),
		Warnings:            sink.notes,
	}
}

func collectAliases(d *commandDraft, sink *noteSink) []string {
	var aliases []string
	for _, alias := range d.c.aliases {
		norm := importer.NormalizeName(alias)
		switch {
		case norm == "":
			sink.add(finding{codeCommandAliasDropped,
				"command " + importer.Quote(d.name) + " had alias " + importer.Quote(alias) + " that normalizes to nothing; dropped"})
		case norm == d.name:
			sink.add(finding{codeCommandAliasDropped, "command " + importer.Quote(d.name) + " listed itself as an alias; dropped"})
		case !slices.Contains(aliases, norm):
			aliases = append(aliases, norm)
		}
	}
	return aliases
}

func (s *parseState) emptyResponseError(d *commandDraft, idx int) {
	if len(d.lines) > 0 {
		return
	}
	text := "command " + importer.Quote(d.name) + " has no response"
	if importer.TrimJS(d.c.reply) != "" {
		text = "command " + importer.Quote(d.name) + " has no usable response after translation"
	}
	s.fail(idx, finding{importer.CodeResponseInvalid, text})
}
