// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"sort"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

const (
	FlowFileFormat   = "itsbagelbot.flows"
	FlowFileVersion  = 1
	MaxFlowsPerFile  = domain.MaxAutomationsPerChannel
	MaxFlowFileBytes = 32 * 1024 * 1024
)

type SetupCode string

const (
	SetupCodeRewardTrigger    SetupCode = "reward_trigger"
	SetupCodeEventFilter      SetupCode = "event_filter"
	SetupCodeUsersList        SetupCode = "users_list"
	SetupCodeLoginTarget      SetupCode = "login_target"
	SetupCodeHTTPTarget       SetupCode = "http_target"
	SetupCodeRewardTarget     SetupCode = "reward_target"
	SetupCodeLightsTarget     SetupCode = "lights_target"
	SetupCodeSlashCommand     SetupCode = "slash_command"
	SetupCodeSecretRemoved    SetupCode = "secret_removed"
	SetupCodeRunRemoved       SetupCode = "run_removed"
	SetupCodeRunTargetSimple  SetupCode = "run_target_simple"
	SetupCodeRunLinked        SetupCode = "run_linked"
	SetupCodeLinkFailed       SetupCode = "link_failed"
	SetupCodeCounter          SetupCode = "counter"
	SetupCodeFetch            SetupCode = "fetch"
	SetupCodeCommandInUse     SetupCode = "command_in_use"
	SetupCodePrivilegedAction SetupCode = "privileged_action"
	SetupCodeTimerUnowned     SetupCode = "timer_unowned"
	SetupCodeRunTarget        SetupCode = "run_target"
)

var fsReviewOnly = map[SetupCode]bool{
	SetupCodeRunLinked:        true,
	SetupCodeCounter:          true,
	SetupCodeFetch:            true,
	SetupCodeCommandInUse:     true,
	SetupCodePrivilegedAction: true,
	SetupCodeTimerUnowned:     true,
}

func NeedsSetup(note SetupNote) bool { return !fsReviewOnly[note.Code] }

type SetupNote struct {
	Code   SetupCode `json:"code"`
	Path   string    `json:"path"`
	Detail string    `json:"detail,omitempty"`
}

type FlowFileEntry struct {
	Ref        string     `json:"ref"`
	Name       string     `json:"name"`
	Definition Definition `json:"definition"`
}

type FlowFile struct {
	Format  string          `json:"format"`
	Version int             `json:"version"`
	Flows   []FlowFileEntry `json:"flows"`
}

type FlowExportRow struct {
	ID         string     `json:"id,omitempty"`
	Name       string     `json:"name"`
	Definition Definition `json:"definition"`
	Restricted bool       `json:"restricted,omitempty"`
}

type ScrubNote struct {
	Path string    `json:"path"`
	Type string    `json:"type"`
	Kind ScrubKind `json:"kind"`
}

type FlowExportReport struct {
	Name     string      `json:"name"`
	Setup    []SetupNote `json:"setup"`
	Scrubbed []ScrubNote `json:"scrubbed"`
	Issues   []Issue     `json:"issues"`
}

type FlowExport struct {
	File   FlowFile           `json:"file"`
	Report []FlowExportReport `json:"report"`
}

type FlowImportContext struct {
	Count    int      `json:"count"`
	Names    []string `json:"names"`
	Commands []string `json:"commands"`
	Alerts   []string `json:"alerts"`
}

type FlowImportEntry struct {
	Index      int         `json:"index"`
	SourceName string      `json:"sourceName"`
	Name       string      `json:"name"`
	Renamed    bool        `json:"renamed"`
	Status     string      `json:"status"`
	Landing    string      `json:"landing,omitempty"`
	Target     string      `json:"target,omitempty"`
	Issues     []Issue     `json:"issues"`
	Setup      []SetupNote `json:"setup"`
	Ref        string      `json:"ref,omitempty"`
	Definition *Definition `json:"definition,omitempty"`
}

type FlowImportPlan struct {
	OK      bool              `json:"ok"`
	Entries []FlowImportEntry `json:"entries,omitempty"`
	Slots   int               `json:"slots,omitempty"`
	Issues  []Issue           `json:"issues,omitempty"`
}

type FlowImportEntryView struct {
	Index      int         `json:"index"`
	SourceName string      `json:"sourceName"`
	Name       string      `json:"name"`
	Renamed    bool        `json:"renamed"`
	Status     string      `json:"status"`
	Landing    string      `json:"landing,omitempty"`
	Target     string      `json:"target,omitempty"`
	Issues     []Issue     `json:"issues"`
	Setup      []SetupNote `json:"setup"`
	Review     []SetupNote `json:"review"`
}

type FlowImportResult struct {
	Index      int         `json:"index"`
	SourceName string      `json:"sourceName"`
	Name       string      `json:"name"`
	Renamed    bool        `json:"renamed"`
	Status     string      `json:"status"`
	Landing    string      `json:"landing,omitempty"`
	Target     string      `json:"target,omitempty"`
	ID         string      `json:"id,omitempty"`
	Issues     []Issue     `json:"issues"`
	Setup      []SetupNote `json:"setup"`
}

type FlowImportResultView struct {
	FlowImportResult
	Review []SetupNote `json:"review"`
}

type FlowWrite struct {
	ID               string     `json:"id,omitempty"`
	ExpectedRevision int64      `json:"expectedRevision,omitempty"`
	Name             string     `json:"name"`
	Enabled          bool       `json:"enabled"`
	Definition       Definition `json:"definition"`
	Preview          string     `json:"preview,omitempty"`
}

type FlowWriteResult struct {
	OK       bool    `json:"ok"`
	ID       string  `json:"id,omitempty"`
	Revision int64   `json:"revision,omitempty"`
	Issues   []Issue `json:"issues,omitempty"`
}

type FlowCommitDeps struct {
	Write   func(FlowWrite) FlowWriteResult
	Preview func(Definition, string) string
}

func fsSet(items ...string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, i := range items {
		out[i] = true
	}
	return out
}

func fsIsObject(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func fsStr(v any) string {
	s, ok := v.(string)
	if ok {
		return s
	}
	return ""
}

func fsList(v any) []any {
	a, ok := v.([]any)
	if ok {
		return a
	}
	return nil
}

func fsTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	default:
		return true
	}
}

func fsClone(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func fsParamsOf(obj map[string]any) map[string]any {
	p, ok := fsIsObject(obj["params"])
	if ok {
		return p
	}
	return map[string]any{}
}

func fsWithParams(obj map[string]any, params map[string]any) map[string]any {
	out := fsClone(obj)
	out["params"] = params
	return out
}

func fsDisabled(action map[string]any, params map[string]any) map[string]any {
	return map[string]any{"type": action["type"], "enabled": false, "params": params}
}

func fsToMap(v any) map[string]any {
	b, err := codec.Marshal(v)
	if err != nil {
		return map[string]any{}
	}
	var m map[string]any
	if err := codec.Unmarshal(b, &m); err != nil {
		return map[string]any{}
	}
	return m
}

func fsToDefinition(raw any) (Definition, error) {
	b, err := codec.Marshal(raw)
	if err != nil {
		return Definition{}, err
	}
	var d Definition
	err = codec.Unmarshal(b, &d)
	return d, err
}

type fsVisit func(action map[string]any, path string) map[string]any

var fsNamedArms = map[string][]string{
	"if":           {"then", "else"},
	"loop":         {"actions"},
	"http_get":     {"on_ok", "on_failure"},
	"http_post":    {"on_ok", "on_failure"},
	"points_spend": {"on_ok", "on_failure"},
}

func fsMapArms(params map[string]any, arms []string, path string, visit fsVisit) map[string]any {
	out := fsClone(params)
	for _, arm := range arms {
		if v, ok := params[arm]; ok && fsTruthy(v) {
			out[arm] = fsMapActions(fsList(v), path+".params."+arm, visit)
		}
	}
	return out
}

func fsMapBranches(params map[string]any, path string, visit fsVisit) map[string]any {
	branchesRaw := fsList(params["branches"])
	branches := make([]any, len(branchesRaw))
	for i, b := range branchesRaw {
		branch, ok := fsIsObject(b)
		if !ok {
			branch = map[string]any{}
		}
		clone := fsClone(branch)
		clone["actions"] = fsMapActions(fsList(branch["actions"]), fmt.Sprintf("%s.params.branches[%d].actions", path, i), visit)
		branches[i] = clone
	}
	out := fsClone(params)
	out["branches"] = branches
	return out
}

func fsMapNested(action map[string]any, path string, visit fsVisit) map[string]any {
	typ := fsStr(action["type"])
	params := fsParamsOf(action)
	if arms, ok := fsNamedArms[typ]; ok {
		return fsWithParams(action, fsMapArms(params, arms, path, visit))
	}
	if typ == "random_pick" || typ == "parallel" {
		return fsWithParams(action, fsMapBranches(params, path, visit))
	}
	return action
}

func fsMapActions(actions []any, path string, visit fsVisit) []any {
	out := make([]any, 0, len(actions))
	for i, raw := range actions {
		action, ok := fsIsObject(raw)
		if !ok {
			continue
		}
		at := fmt.Sprintf("%s[%d]", path, i)
		kept := visit(action, at)
		if kept != nil {
			out = append(out, fsMapNested(kept, at, visit))
		}
	}
	return out
}

func fsMapDefinitionActions(def map[string]any, visit fsVisit) map[string]any {
	out := fsClone(def)
	out["actions"] = fsMapActions(fsList(def["actions"]), "actions", visit)
	return out
}

func fsCompactDefinition(def map[string]any) map[string]any {
	out := map[string]any{"version": def["version"], "trigger": def["trigger"]}
	if q := fsStr(def["queue"]); q != "" {
		out["queue"] = q
	}
	if len(fsList(def["conditions"])) > 0 {
		out["conditions"] = def["conditions"]
	}
	if len(fsList(def["actions"])) > 0 {
		out["actions"] = def["actions"]
	}
	return out
}

func fsDedupeNotes(notes []SetupNote) []SetupNote {
	seen := map[string]bool{}
	out := make([]SetupNote, 0, len(notes))
	for _, n := range notes {
		key := string(n.Code) + "\x00" + n.Path + "\x00" + n.Detail
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, n)
	}
	return out
}

func fsConcatIssues(lists ...[]Issue) []Issue {
	out := []Issue{}
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

const fsSetupRunText = "[setup-required:run]"

func fsSetupRunPlaceholder() map[string]any {
	return map[string]any{"type": "chat", "enabled": false, "params": map[string]any{"text": fsSetupRunText}}
}

func fsIsSetupRunPlaceholder(action map[string]any) bool {
	if fsStr(action["type"]) != "chat" {
		return false
	}
	enabled, ok := action["enabled"].(bool)
	if !ok || enabled {
		return false
	}
	params, _ := fsIsObject(action["params"])
	return fsStr(params["text"]) == fsSetupRunText
}

func fsSortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
