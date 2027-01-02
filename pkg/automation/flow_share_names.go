// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/tmpl"
)

const (
	fsPersonMark  = "\x00"
	fsNameMark    = "name"
	fsAddedNumber = "added"
	fsTitleKept   = "title"
	fsGameKept    = "game"
	fsAnyKeptName = ""
)

var fsLoginDecoration = regexp.MustCompile(`[@\s]`)
var fsLookupTokens = fsSet("title", "game", "uptime", "followage", "accountage", PointsToken, "watchtime")
var fsNeverViewerTokens = fsSet("counter", "count", PointsToken, "watchtime", "event.name", "event.reward", "event.cost")
var fsPersonTokens = fsSet("user", "sender", "user.id", "userid", "user.login", "touser", "target", "event.user", "event.login", "event.user_id")
var fsKeptTokens = map[string]string{
	localTokenName:     localTokenName,
	varTokenName:       varTokenName,
	viewerVarTokenName: viewerVarTokenName,
	"title":            fsTitleKept,
	"event.title":      fsTitleKept,
	"game":             fsGameKept,
	"event.category":   fsGameKept,
}
var fsVariableTokens = map[string]string{
	domain.VariableScopeChannel: varTokenName,
	domain.VariableScopeViewer:  viewerVarTokenName,
}
var fsCompareSides = map[string]string{"left": "right", "right": "left"}

type fsTemplate string

func fsTemplateIn(params map[string]any, key string) fsTemplate {
	return fsTemplate(fsStr(params[key]))
}

func (t fsTemplate) writes(written fsWriting, wanted func(string) bool) bool {
	return slices.ContainsFunc(fsFlatTokens(t, written), func(tok tmpl.Token) bool {
		return slices.ContainsFunc(written(tok), wanted)
	})
}

func (t fsTemplate) writesName() bool { return t.writes(fsNamesIn, fsHoldsName) }

func fsHoldsName(text string) bool { return fsLoginDecoration.ReplaceAllString(text, "") != "" }

func (t fsTemplate) writesPerson() bool { return t.writes(fsPersonsIn, fsHoldsPerson) }

func (t fsTemplate) keptNames() []string {
	var names []string
	reading := func(tok tmpl.Token) []string {
		if kept, ok := fsKeptTokens[tok.Name]; ok {
			names = append(names, kept+":"+fsKeptPayload(tok))
		}
		return fsNamesIn(tok)
	}
	for _, tok := range fsFlatTokens(t, reading) {
		reading(tok)
	}
	return names
}

func fsKeptPayload(tok tmpl.Token) string {
	builtFromTokens := strings.Contains(tok.Payload, "\n")
	if builtFromTokens {
		return fsAnyKeptName
	}
	return strings.ToLower(tok.Payload)
}

func fsNamesIn(tok tmpl.Token) []string {
	out := fsTypedIn(tok)
	if fsNeverViewerTokens[tok.Name] {
		return append(out, fsNameMark)
	}
	return out
}

func fsTypedIn(tok tmpl.Token) []string {
	out := fsWritten(tok)
	if cond, ok := tok.Cond(); ok {
		return append(append(out, cond.Want), fsTypedIn(cond.Ref)...)
	}
	if fsLookupTokens[tok.Name] {
		return append(out, tok.Payload)
	}
	return out
}

func fsPersonsIn(tok tmpl.Token) []string {
	if fsPersonTokens[tok.Name] {
		return []string{fsPersonMark}
	}
	return fsWritten(tok)
}

func fsHoldsPerson(text string) bool { return strings.Contains(text, fsPersonMark) }

func fsNeutralCompare(condition map[string]any, path string, notes *[]SetupNote) map[string]any {
	params := fsParamsOf(condition)
	out := fsClone(params)
	for side, other := range fsCompareSides {
		if fsTemplateIn(params, side).writesName() && fsTemplateIn(params, other).writesPerson() {
			*notes = append(*notes, SetupNote{Code: SetupCodeUsersList, Path: path})
			out[side] = SetupLogin
		}
	}
	return fsWithParams(condition, out)
}

type fsKept struct {
	token string
	name  string
	texts []string
	reads []string
}

func fsKeptBy(action map[string]any) fsKept {
	params := fsParamsOf(action)
	switch fsStr(action["type"]) {
	case "var_set":
		return fsKept{token: fsVariableTokens[fsStr(params["scope"])], name: fsStr(params["name"]), texts: []string{"value"}}
	case "var_add":
		return fsKept{token: fsVariableTokens[fsStr(params["scope"])], name: fsStr(params["name"]), reads: []string{fsAddedNumber}}
	case "text":
		return fsKept{token: localTokenName, name: fsStr(params["save_as"]), texts: fsTextOutputs(params)}
	case "math":
		return fsKept{token: localTokenName, name: fsStr(params["save_as"]), texts: []string{"expression"}}
	case "set_title":
		return fsKept{token: fsTitleKept, texts: []string{"title"}}
	case "set_game":
		return fsKept{token: fsGameKept, texts: []string{"game"}}
	}
	return fsKept{}
}

func fsTextOutputs(params map[string]any) []string {
	if fsStr(params["op"]) == domain.TextOpReplace {
		return []string{"input", "arg2"}
	}
	return []string{"input"}
}

func (k fsKept) names() []string {
	return []string{k.token + ":" + fsAnyKeptName, k.token + ":" + strings.ToLower(k.name)}
}

func (k fsKept) feed(feeds map[string][]string, params map[string]any) {
	reads := k.reads
	for _, key := range k.texts {
		reads = append(reads, fsTemplateIn(params, key).keptNames()...)
	}
	for _, name := range k.names() {
		feeds[name] = append(feeds[name], reads...)
	}
}

type fsKeptNames struct {
	feeds map[string][]string
	read  map[string]bool
}

func fsNamesReadByLogins(defs []Definition) fsKeptNames {
	var reads []string
	feeds := map[string][]string{}
	for _, def := range defs {
		fsMapDefinitionActions(fsToMap(def), func(action map[string]any, _ string) map[string]any {
			params := fsParamsOf(action)
			reads = append(reads, fsTemplateIn(params, "login").keptNames()...)
			fsKeptBy(action).feed(feeds, params)
			return action
		})
	}
	return fsKeptNames{feeds: feeds, read: fsReachedNames(reads, feeds)}
}

func fsReachedNames(reads []string, feeds map[string][]string) map[string]bool {
	names := map[string]bool{}
	for len(reads) > 0 {
		name := reads[0]
		reads = reads[1:]
		if !names[name] {
			names[name] = true
			reads = append(reads, feeds[name]...)
		}
	}
	return names
}

func (n fsKeptNames) targetsAddedNumber(params map[string]any) bool {
	return fsReachedNames(fsTemplateIn(params, "login").keptNames(), n.feeds)[fsAddedNumber]
}

func (n fsKeptNames) neutral(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	params := fsParamsOf(action)
	if n.targetsAddedNumber(params) {
		return fsAwaitingTarget(action, path, notes)
	}
	kept := fsKeptBy(action)
	if !slices.ContainsFunc(kept.names(), func(name string) bool { return n.read[name] }) {
		return action
	}
	keys := slices.DeleteFunc(kept.texts, func(key string) bool { return !fsTemplateIn(params, key).writesName() })
	for _, key := range keys {
		*notes = append(*notes, SetupNote{Code: SetupCodeLoginTarget, Path: path + ".params." + key})
	}
	return fsAwaitingSetup(action, keys, SetupLogin)
}
