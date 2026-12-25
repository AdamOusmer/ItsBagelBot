// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"maps"
	"slices"
)

func fsTriggerGap(def map[string]any) []Issue {
	trigger, _ := fsIsObject(def["trigger"])
	params := fsParamsOf(trigger)
	values := make([]any, 0, len(params))
	for _, v := range params {
		values = append(values, v)
	}
	if filters, ok := fsIsObject(params["filters"]); ok {
		for _, v := range filters {
			values = append(values, v)
		}
	}
	if slices.ContainsFunc(values, IsSetupValue) {
		return []Issue{{Path: "trigger", Code: "setup_required"}}
	}
	return nil
}

func fsConditionGaps(def map[string]any) []Issue {
	var out []Issue
	for i, c := range fsList(def["conditions"]) {
		cond, _ := fsIsObject(c)
		if slices.ContainsFunc(fsViewersIn(cond), IsSetupValue) {
			out = append(out, Issue{Path: fmt.Sprintf("conditions[%d]", i), Code: "setup_required"})
		}
	}
	return out
}

func fsViewersIn(cond map[string]any) []any {
	params := fsParamsOf(cond)
	switch fsStr(cond["type"]) {
	case "users":
		return fsList(params["allow"])
	case "compare":
		return []any{params["left"], params["right"]}
	}
	return nil
}

func fsActionGaps(def map[string]any) []Issue {
	var gaps []Issue
	fsMapDefinitionActions(def, func(action map[string]any, path string) map[string]any {
		if fsActionHasGap(action) {
			gaps = append(gaps, Issue{Path: path, Code: "setup_required"})
		}
		return action
	})
	return gaps
}

func fsActionHasGap(action map[string]any) bool {
	params := fsParamsOf(action)
	condition, _ := fsIsObject(params["condition"])
	values := append(slices.Collect(maps.Values(params)), fsViewersIn(condition)...)
	return fsIsSetupRunPlaceholder(action) || slices.ContainsFunc(values, IsSetupValue)
}

func SetupGaps(definition Definition) []Issue {
	raw := fsToMap(definition)
	return fsConcatIssues(fsTriggerGap(raw), fsConditionGaps(raw), fsActionGaps(raw))
}
