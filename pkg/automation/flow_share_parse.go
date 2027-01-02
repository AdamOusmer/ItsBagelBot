// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

var fsRefPattern = regexp.MustCompile(`^f[0-9]{1,3}$`)
var fsEntryKeys = fsSet("ref", "name", "definition")
var fsFileKeys = fsSet("format", "version", "flows")
var fsSafeKeyPattern = regexp.MustCompile(`^[a-z0-9_]+$`)
var fsForbiddenKeys = fsSet("__proto__", "constructor", "prototype")

func fsUnsafeKey(key string) bool {
	return !fsSafeKeyPattern.MatchString(key) || fsForbiddenKeys[key]
}

func fsChildrenOf(v any) []any {
	if arr, ok := v.([]any); ok {
		return arr
	}
	if obj, ok := fsIsObject(v); ok {
		out := make([]any, 0, len(obj))
		for _, val := range obj {
			out = append(out, val)
		}
		return out
	}
	return nil
}

func fsHasUnsafeKey(v any) bool {
	obj, _ := fsIsObject(v)
	for k := range obj {
		if fsUnsafeKey(k) {
			return true
		}
	}
	return false
}

func fsKeyIssue(v any) *Issue {
	if fsHasUnsafeKey(v) {
		return &Issue{Path: "definition", Code: domain.CodeUnknownField}
	}
	for _, child := range fsChildrenOf(v) {
		if hit := fsKeyIssue(child); hit != nil {
			return hit
		}
	}
	return nil
}

func fsIsLightsStep(v any) (map[string]any, bool) {
	obj, ok := fsIsObject(v)
	if !ok || fsStr(obj["type"]) != "lights" {
		return nil, false
	}
	return obj, true
}

func fsUpgradeLegacyLightsScenes(value any) {
	for _, child := range fsChildrenOf(value) {
		fsUpgradeLegacyLightsScenes(child)
	}
	obj, ok := fsIsLightsStep(value)
	if !ok {
		return
	}
	params, ok := fsIsObject(obj["params"])
	if !ok {
		return
	}
	if fsStr(params["scene_value"]) == legacySetupSceneValue {
		params["scene_value"] = setupSceneValue
	}
}

func fsDefinitionIssues(raw any) []Issue {
	obj, ok := fsIsObject(raw)
	if !ok {
		return []Issue{{Path: "definition", Code: domain.CodeRequired}}
	}
	encoded, _ := codec.MarshalUnescaped(obj)
	if len(encoded) > domain.MaxDefinitionBytes {
		return []Issue{{Path: "definition", Code: domain.CodeTooLong}}
	}
	if issue := fsKeyIssue(obj); issue != nil {
		return []Issue{*issue}
	}
	legacyJSON, _ := codec.Marshal(legacySetupSceneValue)
	if strings.Contains(string(encoded), string(legacyJSON)) {
		fsUpgradeLegacyLightsScenes(obj)
	}
	def, err := fsToDefinition(obj)
	if err != nil {
		return []Issue{{Path: "definition", Code: domain.CodeInvalidFormat}}
	}
	return fsValidationIssues(def)
}

func fsValidationIssues(def Definition) []Issue {
	issues := domain.Validate(def)
	out := make([]Issue, len(issues))
	for i, is := range issues {
		out[i] = Issue{Path: fsDefinitionPath(is.Path), Code: is.Code}
	}
	return out
}

func fsDefinitionPath(path string) string {
	if path == "" {
		return "definition"
	}
	return "definition." + path
}

func fsEntryShapeIssues(raw map[string]any, seenRefs map[string]bool) []Issue {
	var issues []Issue
	var unknownKeys []string
	for key := range raw {
		if !fsEntryKeys[key] {
			unknownKeys = append(unknownKeys, key)
		}
	}
	sort.Strings(unknownKeys)
	for _, key := range unknownKeys {
		issues = append(issues, Issue{Path: key, Code: domain.CodeUnknownField})
	}
	if _, ok := raw["name"].(string); !ok {
		issues = append(issues, Issue{Path: "name", Code: domain.CodeRequired})
	}
	ref, refOK := raw["ref"].(string)
	switch {
	case !refOK || !fsRefPattern.MatchString(ref):
		issues = append(issues, Issue{Path: "ref", Code: domain.CodeInvalidFormat})
	case seenRefs[ref]:
		issues = append(issues, Issue{Path: "ref", Code: "duplicate"})
	}
	return issues
}

func fsDisplayName(raw any) string {
	obj, _ := fsIsObject(raw)
	name := strings.TrimSpace(fsStr(obj["name"]))
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsControl(r) {
			runes[i] = ' '
		}
	}
	if len(runes) > domain.MaxNameLength {
		runes = runes[:domain.MaxNameLength]
	}
	return string(runes)
}

func fsCheckedEntry(raw map[string]any, base FlowImportEntry, seenRefs map[string]bool) FlowImportEntry {
	shape := fsEntryShapeIssues(raw, seenRefs)
	if ref, ok := raw["ref"].(string); ok {
		seenRefs[ref] = true
	}
	issues := append([]Issue{}, shape...)
	issues = append(issues, fsDefinitionIssues(raw["definition"])...)
	if name, ok := raw["name"].(string); ok {
		issues = append(issues, domain.ValidateName(name)...)
	}
	if len(issues) > 0 {
		base.Status = "invalid"
		base.Issues = issues
		return base
	}
	def, _ := fsToDefinition(raw["definition"])
	base.Status = "ready"
	base.Issues = []Issue{}
	base.Ref = fsStr(raw["ref"])
	base.Definition = &def
	return base
}

func fsNeutralEntries(entries []FlowImportEntry) []FlowImportEntry {
	var defs []Definition
	for _, entry := range entries {
		if entry.Definition != nil {
			defs = append(defs, *entry.Definition)
		}
	}
	keep := func(action map[string]any, _ string, _ *[]SetupNote) map[string]any { return action }
	rules := fsNeutralRules{run: keep, kept: fsNamesReadByLogins(defs)}
	out := make([]FlowImportEntry, len(entries))
	for i, entry := range entries {
		out[i] = fsNeutralEntry(entry, rules)
	}
	return out
}

func fsNeutralEntry(entry FlowImportEntry, rules fsNeutralRules) FlowImportEntry {
	if entry.Definition == nil {
		return entry
	}
	neutral, setup := fsNeutralDefinition(fsToMap(*entry.Definition), rules)
	def, err := fsToDefinition(neutral)
	if err != nil {
		return fsEmptied(entry, "invalid", []Issue{{Path: "definition", Code: domain.CodeInvalidFormat}})
	}
	if after := fsValidationIssues(def); len(after) > 0 {
		return fsEmptied(entry, "invalid", after)
	}
	entry.Setup = setup
	entry.Definition = &def
	return entry
}

func fsParseEntry(raw any, index int, seenRefs map[string]bool) FlowImportEntry {
	name := fsDisplayName(raw)
	base := FlowImportEntry{Index: index, SourceName: name, Name: name, Setup: []SetupNote{}}
	obj, ok := fsIsObject(raw)
	if !ok {
		base.Status = "invalid"
		base.Issues = []Issue{{Path: "", Code: domain.CodeInvalidFormat}}
		return base
	}
	return fsCheckedEntry(obj, base, seenRefs)
}

func fsFileLevelIssues(raw any) []Issue {
	obj, ok := fsIsObject(raw)
	if !ok {
		return []Issue{{Path: "", Code: domain.CodeInvalidFormat}}
	}
	if issues := fsUnknownFileKeys(obj); issues != nil {
		return issues
	}
	if fsStr(obj["format"]) != FlowFileFormat {
		return []Issue{{Path: "format", Code: "unknown_format"}}
	}
	version, _ := obj["version"].(float64)
	if int(version) != FlowFileVersion {
		return []Issue{{Path: "version", Code: domain.CodeUnsupportedVer}}
	}
	flows, ok := obj["flows"].([]any)
	if !ok {
		return []Issue{{Path: "flows", Code: domain.CodeInvalidFormat}}
	}
	if len(flows) == 0 {
		return []Issue{{Path: "flows", Code: domain.CodeRequired}}
	}
	if len(flows) > MaxFlowsPerFile {
		return []Issue{{Path: "flows", Code: domain.CodeTooMany}}
	}
	return nil
}

func fsUnknownFileKeys(obj map[string]any) []Issue {
	var unknown []string
	for key := range obj {
		if !fsFileKeys[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	out := make([]Issue, len(unknown))
	for i, k := range unknown {
		out[i] = Issue{Path: k, Code: domain.CodeUnknownField}
	}
	return out
}

func fsParseJSON(text string) (any, []Issue) {
	if len(text) > MaxFlowFileBytes {
		return nil, []Issue{{Path: "", Code: "file_too_large"}}
	}
	trimmed := strings.TrimPrefix(text, "\xEF\xBB\xBF")
	var value any
	if err := codec.Unmarshal([]byte(trimmed), &value); err != nil {
		return nil, []Issue{{Path: "", Code: domain.CodeInvalidJSON}}
	}
	return value, nil
}
