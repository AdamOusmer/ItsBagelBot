// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

var fsShareRewrittenTrigger = []string{"reward", "event"}
var fsShareRewrittenCondition = []string{"users"}
var fsShareRewrittenAction = []string{"lights", "http_post", "http_get", "reward_update", "run"}

var fsShareReviewedTrigger = []string{"command", "timer", "manual", "countdown"}
var fsShareReviewedCondition = []string{"perm", "live", "cooldown", "chance", "counter", "points", "arg_regex", "category", "compare", "var", "follow", "account_age"}
var fsShareReviewedAction = []string{
	"chat", "pin", "announce", "speak", "reply", "timeout", "ban", "unban", "delete_message", "warn",
	"shield", "shoutout", "clip", "marker", "set_title", "set_game", "set_tags", "commercial",
	"points_add", "points_set", "counter_add", "counter_set", "redemption", "delay", "random_pick",
	"parallel", "if", "stop", "var_set", "var_add", "var_delete", "text", "math", "loop",
	"countdown_start", "countdown_add", "cooldown_add", "whisper", "poll", "poll_end", "prediction",
	"prediction_end", "raid", "raid_cancel", "mod", "vip", "clear_chat", "ad_snooze", "chat_mode",
	"unban_resolve", "branded_content", "points_spend", "countdown_stop", "cooldown_reset",
}

var fsShareableTrigger = fsSet(append(append([]string{}, fsShareRewrittenTrigger...), fsShareReviewedTrigger...)...)
var fsShareableCondition = fsSet(append(append([]string{}, fsShareRewrittenCondition...), fsShareReviewedCondition...)...)
var fsShareableAction = fsSet(append(append([]string{}, fsShareRewrittenAction...), fsShareReviewedAction...)...)

var fsReferenceTokens = map[string]SetupCode{
	"count":    SetupCodeCounter,
	"counter":  SetupCodeCounter,
	"urlfetch": SetupCodeFetch,
}

var fsLeadingSlash = regexp.MustCompile(`(?m)^\s*/`)
var fsSlashOpening = regexp.MustCompile(`(?im)^/+[a-z]`)
var fsBareSlashEnd = regexp.MustCompile(`(?:^|\n)/+$`)
var fsEmptyLineEnd = regexp.MustCompile(`(?:^|\n)$`)
var fsOptionBreak = regexp.MustCompile(`[,|]`)
var fsSlashVerb = regexp.MustCompile(`(?i)/[a-z]{1,32}`)

var fsFiltersWithChannelValues = fsSet("user", "login", "user_id", "reward", "reward_id")
var fsLoginTargetActions = fsSet("timeout", "ban", "unban", "warn", "shoutout", "points_add", "points_set", "raid", "mod", "vip", "whisper")
var fsTimeLeftReplies = []string{"left_reply", "ready_reply"}
var fsChatTextParams = map[string][]string{
	"chat":            {"text"},
	"reply":           {"text"},
	"announce":        {"text"},
	"clip":            {"reply"},
	"countdown_start": fsTimeLeftReplies,
	"cooldown":        fsTimeLeftReplies,
}
var fsPrivilegedActions = fsSet(
	"ban", "unban", "timeout", "warn", "commercial", "shield", "delete_message", "points_add",
	"points_set", "set_title", "set_game", "set_tags", "whisper", "poll", "poll_end", "prediction",
	"prediction_end", "raid", "raid_cancel", "mod", "vip", "clear_chat", "ad_snooze", "chat_mode",
	"unban_resolve", "branded_content", "points_spend",
)

var fsNamedParamNotes = map[string]SetupCode{"counter_add": SetupCodeCounter, "counter_set": SetupCodeCounter}

const fsUserIDKey = "allowed_user_id"

func fsNeutralUsers(params map[string]any) map[string]any {
	hadAllow := len(fsList(params["allow"]))+len(fsList(params["allow_ids"])) > 0
	if hadAllow {
		return map[string]any{"allow": []any{SetupLogin}}
	}
	return map[string]any{"deny": []any{SetupLogin}}
}

func fsNeutralCondition(condition map[string]any, path string, notes *[]SetupNote) map[string]any {
	typ := fsStr(condition["type"])
	if !fsShareableCondition[typ] {
		return fsWithParams(condition, map[string]any{})
	}
	params := fsParamsOf(condition)
	if typ == "users" {
		*notes = append(*notes, SetupNote{Code: SetupCodeUsersList, Path: path})
		return fsWithParams(condition, fsNeutralUsers(params))
	}
	if typ == "cooldown" {
		return fsNeutralCooldown(condition, path, notes)
	}
	if typ == "compare" {
		return fsNeutralCompare(condition, path, notes)
	}
	if typ == "counter" {
		*notes = append(*notes, SetupNote{Code: SetupCodeCounter, Path: path, Detail: fsStr(params["name"])})
	}
	return condition
}

func fsNeutralCooldown(condition map[string]any, path string, notes *[]SetupNote) map[string]any {
	params := fsClone(fsParamsOf(condition))
	for _, key := range fsSlashParams(condition, path, notes) {
		delete(params, key)
	}
	return fsWithParams(condition, params)
}

func fsNeutralFilters(filters map[string]any, path string, notes *[]SetupNote) map[string]any {
	out := map[string]any{}
	for _, key := range fsSortedKeys(filters) {
		value := filters[key]
		channelBound := fsFiltersWithChannelValues[key]
		if channelBound {
			*notes = append(*notes, SetupNote{Code: SetupCodeEventFilter, Path: path + "." + key})
			out[key] = setupFilterValue
		} else {
			out[key] = value
		}
	}
	return out
}

func fsHasEventFilters(typ string, filters any) bool {
	return typ == "event" && fsTruthy(filters)
}

func fsNeutralTrigger(def map[string]any, notes *[]SetupNote) map[string]any {
	trigger, _ := fsIsObject(def["trigger"])
	typ := fsStr(trigger["type"])
	params := fsParamsOf(trigger)
	if !fsShareableTrigger[typ] {
		out := fsClone(def)
		out["trigger"] = fsWithParams(trigger, map[string]any{})
		return out
	}
	if typ == "reward" {
		*notes = append(*notes, SetupNote{Code: SetupCodeRewardTrigger, Path: "trigger.params.reward_id"})
		newParams := fsClone(params)
		newParams["reward_id"] = setupRewardID
		out := fsClone(def)
		out["trigger"] = fsWithParams(trigger, newParams)
		return out
	}
	filtersVal := params["filters"]
	if !fsHasEventFilters(typ, filtersVal) {
		return def
	}
	filtersObj, _ := fsIsObject(filtersVal)
	newParams := fsClone(params)
	newParams["filters"] = fsNeutralFilters(filtersObj, "trigger.params.filters", notes)
	out := fsClone(def)
	out["trigger"] = fsWithParams(trigger, newParams)
	return out
}

func fsWritten(tok tmpl.Token) []string {
	if tok.Kind == tmpl.KindLiteral {
		return []string{tok.Text}
	}
	if cond, ok := tok.Cond(); ok {
		return []string{cond.Then, cond.Else}
	}
	if (Pure{}).Owns(tok) {
		return append(strings.Split(tok.Payload, ","), tok.Fallback)
	}
	return []string{tok.Fallback}
}

type fsWriting func(tok tmpl.Token) []string

func fsFlatTokens(text fsTemplate, written fsWriting) []tmpl.Token {
	return tmpl.Lex(tmpl.Unnest([]string{string(text)}, func(inner []tmpl.Token) []string {
		out := make([]string, len(inner))
		for i, tok := range inner {
			out[i] = fsNestedText(written(tok))
		}
		return out
	})[0])
}

func fsNestedText(written []string) string {
	options := fsOptionBreak.Split(strings.Join(written, ","), -1)
	return strings.Join(append(options, fsLineSoFar(options)), "\n")
}

func fsNamesViewer(params map[string]any) bool {
	return fsStr(params["who"]) == "user" || fsTemplateIn(params, "login").writesName()
}

func fsNeutralLogin(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	if !fsLoginTargetActions[fsStr(action["type"])] {
		return action
	}
	params := fsClone(fsParamsOf(action))
	delete(params, "user_id")
	withoutID := fsWithParams(action, params)
	if fsNamesViewer(params) {
		return fsAwaitingTarget(withoutID, path, notes)
	}
	return withoutID
}

func fsAwaitingTarget(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	*notes = append(*notes, SetupNote{Code: SetupCodeLoginTarget, Path: path + ".params.login"})
	params := fsClone(fsParamsOf(action))
	params["login"] = SetupLogin
	if _, chosen := params["who"]; chosen {
		params["who"] = "login"
	}
	return fsDisabled(action, params)
}

func fsNeutralExternal(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	rule, ok := fsExternalRules[fsStr(action["type"])]
	if !ok {
		return action
	}
	*notes = append(*notes, SetupNote{Code: rule.Code, Path: path})
	return fsDisabled(action, rule.Rewrite(fsParamsOf(action)))
}

func fsSlashParams(item map[string]any, path string, notes *[]SetupNote) []string {
	params := fsParamsOf(item)
	var keys []string
	for _, key := range fsChatTextParams[fsStr(item["type"])] {
		text := fsStr(params[key])
		if fsSlashText(text) {
			*notes = append(*notes, SetupNote{Code: SetupCodeSlashCommand, Path: path + ".params." + key, Detail: fsSlashVerb.FindString(text)})
			keys = append(keys, key)
		}
	}
	return keys
}

func fsNeutralSlash(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	return fsAwaitingSetup(action, fsSlashParams(action, path, notes), setupText)
}

func fsAwaitingSetup(action map[string]any, keys []string, marker string) map[string]any {
	if len(keys) == 0 {
		return action
	}
	out := fsClone(fsParamsOf(action))
	for _, key := range keys {
		out[key] = marker
	}
	return fsDisabled(action, out)
}

func fsNoteNamedReferences(action map[string]any, path string, notes *[]SetupNote) {
	typ := fsStr(action["type"])
	params := fsParamsOf(action)
	if code, ok := fsNamedParamNotes[typ]; ok {
		*notes = append(*notes, SetupNote{Code: code, Path: path, Detail: fsStr(params["name"])})
	}
	if fsPrivilegedActions[typ] {
		*notes = append(*notes, SetupNote{Code: SetupCodePrivilegedAction, Path: path, Detail: typ})
	}
}

func fsSlashText(text string) bool {
	if fsLeadingSlash.MatchString(text) {
		return true
	}
	line := ""
	for _, tok := range fsFlatTokens(fsTemplate(text), fsWritten) {
		readings := fsReadings(line, tok)
		if fsChoiceWithSlash(tok) || slices.ContainsFunc(readings, fsSlashOpening.MatchString) {
			return true
		}
		line = fsLineSoFar(readings)
	}
	return false
}

func fsReadings(line string, tok tmpl.Token) []string {
	out := fsWritten(tok)
	for i, text := range out {
		out[i] = line + text
	}
	return out
}

func fsLineSoFar(readings []string) string {
	switch {
	case slices.ContainsFunc(readings, fsBareSlashEnd.MatchString):
		return "/"
	case slices.ContainsFunc(readings, fsEmptyLineEnd.MatchString):
		return ""
	}
	return "-"
}

func fsChoiceWithSlash(tok tmpl.Token) bool {
	return tok.Kind == tmpl.KindVar && tok.Name == "choice" && tok.HasPayload && strings.Contains(tok.Raw, "/")
}

func fsTemplateNotes(value any, path string) []SetupNote {
	s, ok := value.(string)
	if !ok || !tmpl.HasBrace(s) {
		return nil
	}
	var notes []SetupNote
	for _, tok := range tmpl.Lex(s) {
		if tok.Kind != tmpl.KindVar || !tok.HasPayload {
			continue
		}
		if code, ok := fsReferenceTokens[tok.Name]; ok {
			notes = append(notes, SetupNote{Code: code, Path: path, Detail: tok.Payload})
		}
	}
	return notes
}

func fsNoteTemplateTokens(params map[string]any, path string, notes *[]SetupNote) {
	for _, key := range fsSortedKeys(params) {
		*notes = append(*notes, fsTemplateNotes(params[key], path+".params."+key)...)
	}
}

func fsNoteBlanked(action map[string]any, path string, notes *[]SetupNote) {
	enabled, isBool := action["enabled"].(bool)
	if !isBool || enabled {
		return
	}
	if _, external := fsExternalRules[fsStr(action["type"])]; external {
		return
	}
	params := fsParamsOf(action)
	for _, key := range fsSortedKeys(params) {
		if fsStr(params[key]) == setupText {
			*notes = append(*notes, SetupNote{Code: SetupCodeSecretRemoved, Path: path})
			return
		}
	}
}

func fsNeutralIfCondition(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	if fsStr(action["type"]) != "if" {
		return action
	}
	params := fsParamsOf(action)
	cond, _ := fsIsObject(params["condition"])
	newCond := fsNeutralCondition(cond, path+".params.condition", notes)
	out := fsClone(params)
	out["condition"] = newCond
	return fsWithParams(action, out)
}

func fsNeutralAction(action map[string]any, path string, notes *[]SetupNote) map[string]any {
	typ := fsStr(action["type"])
	if !fsShareableAction[typ] {
		return fsDisabled(action, map[string]any{})
	}
	fsNoteNamedReferences(action, path, notes)
	fsNoteTemplateTokens(fsParamsOf(action), path, notes)
	fsNoteBlanked(action, path, notes)
	external := fsNeutralExternal(action, path, notes)
	withCondition := fsNeutralIfCondition(external, path, notes)
	withLogin := fsNeutralLogin(withCondition, path, notes)
	return fsNeutralSlash(withLogin, path, notes)
}

func fsJoinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func fsWithoutUserIDs(value any, path string, notes *[]SetupNote) any {
	if arr, ok := value.([]any); ok {
		return fsUserIDsInList(arr, path, notes)
	}
	if obj, ok := fsIsObject(value); ok {
		return fsUserIDsInObject(obj, path, notes)
	}
	return value
}

func fsUserIDsInList(arr []any, path string, notes *[]SetupNote) []any {
	out := make([]any, len(arr))
	for i, item := range arr {
		out[i] = fsWithoutUserIDs(item, fmt.Sprintf("%s[%d]", path, i), notes)
	}
	return out
}

func fsUserIDsInObject(obj map[string]any, path string, notes *[]SetupNote) map[string]any {
	out := map[string]any{}
	for _, key := range fsSortedKeys(obj) {
		if key == fsUserIDKey {
			*notes = append(*notes, SetupNote{Code: SetupCodeUsersList, Path: fsJoinPath(path, key)})
			continue
		}
		out[key] = fsWithoutUserIDs(obj[key], fsJoinPath(path, key), notes)
	}
	return out
}

type fsRunRule func(action map[string]any, path string, notes *[]SetupNote) map[string]any

type fsNeutralRules struct {
	run  fsRunRule
	kept fsKeptNames
}

func fsNeutralDefinition(source map[string]any, rules fsNeutralRules) (map[string]any, []SetupNote) {
	var notes []SetupNote
	cleaned, _ := fsWithoutUserIDs(source, "", &notes).(map[string]any)
	triggered := fsNeutralTrigger(cleaned, &notes)
	conditions := fsList(triggered["conditions"])
	newConditions := make([]any, len(conditions))
	for i, c := range conditions {
		cond, _ := fsIsObject(c)
		newConditions[i] = fsNeutralCondition(cond, fmt.Sprintf("conditions[%d]", i), &notes)
	}
	base := fsClone(triggered)
	base["conditions"] = newConditions
	walked := fsMapDefinitionActions(base, func(action map[string]any, path string) map[string]any {
		if fsStr(action["type"]) == "run" {
			return rules.run(action, path, &notes)
		}
		return rules.kept.neutral(fsNeutralAction(action, path, &notes), path, &notes)
	})
	return fsCompactDefinition(walked), fsDedupeNotes(notes)
}

var fsArmKeys = fsSet("then", "else", "actions", "branches", "on_ok", "on_failure")

type fsScrubAt struct {
	Type  string
	Found *[]ScrubNote
}

func fsScrubString(text, path string, at fsScrubAt) string {
	scrubbed := ScrubSecrets(text)
	for _, kind := range scrubbed.Kinds {
		*at.Found = append(*at.Found, ScrubNote{Path: path, Type: at.Type, Kind: kind})
	}
	return scrubbed.Text
}

func fsScrubValue(value any, path string, at fsScrubAt) any {
	switch v := value.(type) {
	case string:
		return fsScrubString(v, path, at)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = fsScrubValue(item, fmt.Sprintf("%s[%d]", path, i), at)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for _, key := range fsSortedKeys(v) {
			out[key] = fsScrubValue(v[key], path+"."+key, at)
		}
		return out
	default:
		return value
	}
}

func fsScrubParams(params map[string]any, path string, at fsScrubAt) map[string]any {
	out := make(map[string]any, len(params))
	for _, key := range fsSortedKeys(params) {
		if fsArmKeys[key] {
			out[key] = params[key]
		} else {
			out[key] = fsScrubValue(params[key], path+"."+key, at)
		}
	}
	return out
}

func fsEmptiedKeys(before, after map[string]any) []string {
	var keys []string
	for _, key := range fsSortedKeys(before) {
		if strings.TrimSpace(fsStr(before[key])) != "" && strings.TrimSpace(fsStr(after[key])) == "" {
			keys = append(keys, key)
		}
	}
	return keys
}

func fsScrubOwned(item map[string]any, path string, found *[]ScrubNote) map[string]any {
	params, ok := fsIsObject(item["params"])
	if !ok {
		return item
	}
	scrubbedParams := fsScrubParams(params, path+".params", fsScrubAt{Type: fsStr(item["type"]), Found: found})
	return fsWithParams(item, scrubbedParams)
}

func fsScrubAction(action map[string]any, path string, found *[]ScrubNote, notes *[]SetupNote) map[string]any {
	before, ok := fsIsObject(action["params"])
	if !ok {
		return action
	}
	params := fsScrubParams(before, path+".params", fsScrubAt{Type: fsStr(action["type"]), Found: found})
	emptied := fsEmptiedKeys(before, params)
	if len(emptied) == 0 {
		return fsWithParams(action, params)
	}
	*notes = append(*notes, SetupNote{Code: SetupCodeSecretRemoved, Path: path})
	for _, key := range emptied {
		params[key] = setupText
	}
	return fsDisabled(action, params)
}

func fsScrubDefinition(def map[string]any, notes *[]SetupNote) (map[string]any, []ScrubNote) {
	var found []ScrubNote
	trigger, _ := fsIsObject(def["trigger"])
	newTrigger := fsScrubOwned(trigger, "trigger", &found)
	conditions := fsList(def["conditions"])
	newConditions := make([]any, len(conditions))
	for i, c := range conditions {
		cond, _ := fsIsObject(c)
		newConditions[i] = fsScrubOwned(cond, fmt.Sprintf("conditions[%d]", i), &found)
	}
	base := fsClone(def)
	base["trigger"] = newTrigger
	base["conditions"] = newConditions
	walked := fsMapDefinitionActions(base, func(action map[string]any, path string) map[string]any {
		return fsScrubAction(action, path, &found, notes)
	})
	return fsCompactDefinition(walked), found
}

func fsHasRestriction(row FlowExportRow, def map[string]any) bool {
	if row.Restricted {
		return true
	}
	trigger, _ := fsIsObject(def["trigger"])
	params := fsParamsOf(trigger)
	return fsStr(params[fsUserIDKey]) != ""
}

func fsRestrictedDefinition(row FlowExportRow, def map[string]any) map[string]any {
	if !fsHasRestriction(row, def) {
		return def
	}
	out := fsClone(def)
	conditions := append([]any{}, fsList(def["conditions"])...)
	conditions = append(conditions, map[string]any{"type": "users", "params": map[string]any{"allow": []any{SetupLogin}}})
	out["conditions"] = conditions
	return out
}

func fsExportRow(row FlowExportRow, ref string, rules fsNeutralRules) (FlowFileEntry, []SetupNote, []ScrubNote) {
	def := fsToMap(row.Definition)
	restricted := fsRestrictedDefinition(row, def)
	source := fsMapDefinitionActions(restricted, func(action map[string]any, path string) map[string]any {
		if fsIsSetupRunPlaceholder(action) {
			return map[string]any{"type": "run", "params": map[string]any{"automation_id": setupRunTarget}, "enabled": false}
		}
		return action
	})
	neutralDef, neutralSetup := fsNeutralDefinition(source, rules)
	scrubbedDef, scrubbed := fsScrubDefinition(neutralDef, &neutralSetup)
	nameFound := []ScrubNote{}
	name := strings.TrimSpace(fsScrubString(row.Name, "name", fsScrubAt{Type: "name", Found: &nameFound}))
	definition, _ := fsToDefinition(scrubbedDef)
	entry := FlowFileEntry{Ref: ref, Name: name, Definition: definition}
	return entry, neutralSetup, append(nameFound, scrubbed...)
}

func fsExportIssues(entry FlowFileEntry) []Issue {
	return fsConcatIssues(domain.ValidateName(entry.Name), domain.Validate(entry.Definition))
}

func ExportFlows(rows []FlowExportRow) FlowExport {
	rules := fsExportRules(rows)
	report := make([]FlowExportReport, 0, len(rows))
	var flows []FlowFileEntry
	for i, row := range rows {
		entry, rowReport := fsExportReported(row, fsExportRef(i), rules)
		report = append(report, rowReport)
		if len(rowReport.Issues) == 0 {
			flows = append(flows, entry)
		}
	}
	return FlowExport{File: FlowFile{Format: FlowFileFormat, Version: FlowFileVersion, Flows: flows}, Report: report}
}

func fsExportRef(i int) string { return fmt.Sprintf("f%d", i+1) }

func fsExportRules(rows []FlowExportRow) fsNeutralRules {
	refs := fsExportRefs(rows)
	defs := make([]Definition, len(rows))
	for i, row := range rows {
		defs[i] = row.Definition
	}
	run := func(action map[string]any, path string, notes *[]SetupNote) map[string]any {
		params := fsParamsOf(action)
		target, ok := refs[fsStr(params["automation_id"])]
		if ok {
			return fsWithParams(action, map[string]any{"automation_id": target})
		}
		*notes = append(*notes, SetupNote{Code: SetupCodeRunTarget, Path: path})
		return fsDisabled(action, map[string]any{"automation_id": setupRunTarget})
	}
	return fsNeutralRules{run: run, kept: fsNamesReadByLogins(defs)}
}

func fsExportRefs(rows []FlowExportRow) map[string]string {
	refs := map[string]string{}
	for i, row := range rows {
		if row.ID != "" {
			refs[row.ID] = fsExportRef(i)
		}
	}
	return refs
}

func fsExportReported(row FlowExportRow, ref string, rules fsNeutralRules) (FlowFileEntry, FlowExportReport) {
	entry, setup, scrubbed := fsExportRow(row, ref, rules)
	issues := fsExportIssues(entry)
	return entry, FlowExportReport{Name: entry.Name, Setup: fsDedupeNotes(setup), Scrubbed: scrubbed, Issues: issues}
}

func SerializeFlowFile(f FlowFile) string {
	pretty, err := codec.MarshalIndentUnescaped(f, "", "  ")
	if err == nil {
		out := string(pretty) + "\n"
		if len(out) <= MaxFlowFileBytes {
			return out
		}
	}
	compact, _ := codec.MarshalUnescaped(f)
	return string(compact) + "\n"
}
