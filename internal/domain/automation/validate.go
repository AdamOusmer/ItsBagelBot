// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"sort"
	"strings"

	"ItsBagelBot/pkg/codec"
)

func Parse(raw []byte) (Definition, []Issue) {
	if len(raw) > MaxDefinitionBytes {
		return Definition{}, []Issue{{Code: CodeTooLong}}
	}
	var def Definition
	if err := codec.UnmarshalStrict(raw, &def); err != nil {
		code := CodeInvalidJSON
		if codec.IsUnknownField(err) {
			code = CodeUnknownField
		}
		return Definition{}, []Issue{{Code: code}}
	}
	return def, Validate(def)
}

func Validate(def Definition) []Issue {
	var out []Issue
	c := chk{out: &out, trigger: def.Trigger.Type, kind: eventKindOf(def.Trigger), perm: permRank(def.Conditions), eventAmount: triggerHasAmount(def.Trigger)}
	if def.Version != Version {
		c.add("version", CodeUnsupportedVer)
	}
	c.sub("trigger").typed(triggerRegistry, typedParams{Type: string(def.Trigger.Type), Params: def.Trigger.Params})
	c.conditions(def.Conditions)
	c.sub("actions").actions(def.Actions)
	c.budgets(def)
	c.leftCommands(def)
	if def.Queue != "" && !variableNamePattern.MatchString(def.Queue) {
		c.add("queue", CodeSimpleWord)
	}
	return finish(out)
}

func (c chk) budgets(def Definition) {
	c.count("actions", quantity(countEffects(def.Flatten())), upTo(MaxActions))
	if pathDelayMS(def.Actions) > MaxDelayMS {
		c.add("actions", CodeDelayBudget)
	}
}

func countEffects(flat []Action) int {
	n := 0
	for _, a := range flat {
		if !IsBranching(a.Type) {
			n++
		}
	}
	return n
}

func pathDelayMS(actions []Action) int {
	total := 0
	for _, a := range actions {
		total = min(total+actionDelayMS(a), MaxDelayMS+1)
	}
	return total
}

func actionDelayMS(a Action) int {
	switch a.Type {
	case "delay":
		p, err := DecodeParams[DelayAction](a.Params)
		if err != nil {
			return 0
		}
		return min(max(p.Ms, 0), MaxDelayMS+1)
	case "loop":
		p, err := DecodeParams[LoopAction](a.Params)
		if err != nil {
			return 0
		}
		times, _ := staticLoopTimes(p.Times)
		return times * pathDelayMS(p.Actions)
	}
	longest := 0
	for _, branch := range a.Nested() {
		longest = max(longest, pathDelayMS(branch))
	}
	return longest
}

func (d Definition) Flatten() []Action { return flatten(d.Actions) }

func flatten(list []Action) []Action {
	out := make([]Action, 0, len(list))
	for _, a := range list {
		out = append(out, a)
		for _, branch := range a.Nested() {
			out = append(out, flatten(branch)...)
		}
	}
	return out
}

func ValidateName(name string) []Issue {
	var out []Issue
	c := chk{out: &out}
	s := strings.TrimSpace(name)
	if c.text("name", s, nonEmpty(MaxNameLength)) {
		c.chars("name", s, isNameChar)
	}
	return finish(out)
}

func finish(issues []Issue) []Issue {
	if len(issues) == 0 {
		return nil
	}
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Path != issues[j].Path {
			return issues[i].Path < issues[j].Path
		}
		return issues[i].Code < issues[j].Code
	})
	out := issues[:1]
	for _, is := range issues[1:] {
		if is != out[len(out)-1] {
			out = append(out, is)
		}
	}
	return out
}
