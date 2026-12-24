// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"slices"
	"strings"

	"ItsBagelBot/pkg/codec"
)

const (
	actionRun             = "run"
	codeDuplicate         = "duplicate"
	codeTimerExists       = "timer_exists"
	codeUnknownAutomation = "unknown_automation"
)

var namingConflicts = map[string]bool{codeDuplicate: true, CodeCommandExists: true, codeTimerExists: true}

func IsNamingConflict(issues []Issue) bool {
	return slices.ContainsFunc(issues, func(issue Issue) bool { return namingConflicts[issue.Code] })
}

func NameKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func ChannelIssues(draft Automation, stored []Automation) []Issue {
	var issues []Issue
	if draft.ID == "" && len(stored) >= MaxAutomationsPerChannel {
		issues = append(issues, Issue{Code: CodeTooMany})
	}
	claim := newChannelClaim(draft)
	known := make(map[string]bool, len(stored))
	for _, row := range stored {
		known[row.ID] = true
		if row.ID != draft.ID {
			issues = append(issues, claim.issuesAgainst(row)...)
		}
	}
	return finish(append(issues, UnknownRunTargets(draft.Definition, known)...))
}

type channelClaim struct {
	name                   string
	lefts, triggers, owned []string
}

func newChannelClaim(draft Automation) channelClaim {
	return channelClaim{
		name:     NameKey(draft.Name),
		lefts:    normalizedNames(LeftCommandNames(draft.Definition)),
		triggers: TriggerCommandNames(draft.Definition),
		owned:    OwnedCooldownNames(draft.Definition),
	}
}

func (c channelClaim) issuesAgainst(row Automation) []Issue {
	var issues []Issue
	if c.name == NameKey(row.Name) {
		issues = append(issues, Issue{Path: "name", Code: codeDuplicate})
	}
	if c.claimsNothing() || len(Validate(row.Definition)) > 0 {
		return issues
	}
	otherLefts := normalizedNames(LeftCommandNames(row.Definition))
	if c.leftClashes(otherLefts, row.Definition) {
		issues = append(issues, Issue{Path: "left_command", Code: CodeCommandExists})
	}
	if sharesName(c.triggers, otherLefts) {
		issues = append(issues, Issue{Path: "trigger.params.name", Code: CodeCommandExists})
	}
	if sharesName(c.owned, OwnedCooldownNames(row.Definition)) {
		issues = append(issues, Issue{Path: "cooldown_name", Code: codeTimerExists})
	}
	return issues
}

func (c channelClaim) claimsNothing() bool { return len(c.lefts)+len(c.triggers)+len(c.owned) == 0 }

func (c channelClaim) leftClashes(otherLefts []string, other Definition) bool {
	return sharesName(c.lefts, otherLefts) || sharesName(c.lefts, TriggerCommandNames(other))
}

func normalizedNames(names []string) []string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = NormalizeCommandName(name)
	}
	return out
}

func sharesName(names, others []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(others, name) })
}

func UnknownRunTargets(def Definition, known map[string]bool) []Issue {
	var issues []Issue
	walkActions(def.Actions, "actions", func(path string, action Action) {
		if action.Type != actionRun {
			return
		}
		var params struct {
			AutomationID string `json:"automation_id"`
		}
		_ = codec.Unmarshal(action.Params, &params)
		if !known[params.AutomationID] {
			issues = append(issues, Issue{Path: path + ".params.automation_id", Code: codeUnknownAutomation})
		}
	})
	return issues
}

type nestedActions struct {
	Then     []Action `json:"then"`
	Else     []Action `json:"else"`
	Branches []struct {
		Actions []Action `json:"actions"`
	} `json:"branches"`
}

func walkActions(actions []Action, prefix string, visit func(path string, action Action)) {
	for i, action := range actions {
		path := fmt.Sprintf("%s[%d]", prefix, i)
		visit(path, action)
		var nested nestedActions
		if codec.Unmarshal(action.Params, &nested) != nil {
			continue
		}
		walkActions(nested.Then, path+".params.then", visit)
		walkActions(nested.Else, path+".params.else", visit)
		for j, branch := range nested.Branches {
			walkActions(branch.Actions, fmt.Sprintf("%s.params.branches[%d].actions", path, j), visit)
		}
	}
}
