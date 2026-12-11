// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
)

type fgStepPaths struct {
	ByPath    map[string]string
	Forks     map[string]string
	LastDelay string
}

func fgRecordStep(a fgAction, path string, into *fgStepPaths) {
	if a.Owner != "" {
		into.ByPath[path] = a.Owner
		if a.Type == "delay" {
			into.LastDelay = a.Owner
		}
	}
	if cond, ok := a.Params["condition"].(fgCondition); ok && cond.Owner != "" {
		into.ByPath[path+".params.condition"] = cond.Owner
	}
	if branches, ok := a.Params["branches"].(fgBranches); ok && branches.Owner != "" {
		into.Forks[path+".params.branches"] = branches.Owner
	}
}

func fgWalkSteps(list []fgAction, base string, into *fgStepPaths) {
	for i, a := range list {
		path := fmt.Sprintf("%s[%d]", base, i)
		fgRecordStep(a, path, into)
		for _, arm := range fgArmsOf(a) {
			fgWalkSteps(arm.List, path+".params."+arm.Key, into)
		}
	}
}

func fgStepPathsOf(def fgDefinition) fgStepPaths {
	into := fgStepPaths{ByPath: map[string]string{}, Forks: map[string]string{}}
	for i, c := range def.Conditions {
		if c.Owner != "" {
			into.ByPath[fmt.Sprintf("conditions[%d]", i)] = c.Owner
		}
	}
	fgWalkSteps(def.Actions, "actions", &into)
	return into
}

func fgWithin(path, key string) bool { return path == key || strings.HasPrefix(path, key+".") }

func fgDeepestStep(path string, found fgStepPaths) string {
	best := ""
	for key := range found.ByPath {
		if fgWithin(path, key) && len(key) > len(best) {
			best = key
		}
	}
	return best
}

func fgIsDelayBudget(issue Issue) bool {
	return issue.Path == "actions" && issue.Code == domain.CodeDelayBudget
}

func fgLocateIssue(issue Issue, found fgStepPaths) Issue {
	if fgIsDelayBudget(issue) && found.LastDelay != "" {
		return Issue{Path: fgNodePath(found.LastDelay), Code: issue.Code}
	}
	if source, ok := found.Forks[issue.Path]; ok && issue.Code == domain.CodeTooMany {
		return Issue{Path: fgNodePath(source), Code: issue.Code}
	}
	key := fgDeepestStep(issue.Path, found)
	if key == "" {
		return issue
	}
	return Issue{Path: fgNodePath(found.ByPath[key]) + issue.Path[len(key):], Code: issue.Code}
}

func LocateIssues(f Flow, issues []Issue) []Issue {
	def, lowerIssues := fgLowerFlow(f)
	if len(lowerIssues) > 0 {
		return issues
	}
	found := fgStepPathsOf(def)
	out := make([]Issue, len(issues))
	for i, issue := range issues {
		out[i] = fgLocateIssue(issue, found)
	}
	return out
}
