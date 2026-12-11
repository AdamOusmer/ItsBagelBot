// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

type ChoiceOption struct {
	Value string            `json:"value"`
	Label string            `json:"label"`
	Meta  map[string]string `json:"meta,omitempty"`
}

type ChoiceList struct {
	Options []ChoiceOption `json:"options"`
	Problem string         `json:"problem,omitempty"`
}

type RecipeChoice struct {
	ID   string
	Name string
}

func RecipeOptions(recipes []RecipeChoice, current string) []ChoiceOption {
	out := make([]ChoiceOption, 0, len(recipes))
	for _, r := range recipes {
		if r.ID == current {
			continue
		}
		out = append(out, ChoiceOption{Value: r.ID, Label: r.Name})
	}
	return out
}

func Unavailable(problem string) ChoiceList {
	p := problem
	if p == "" {
		p = "unavailable"
	}
	return ChoiceList{Options: []ChoiceOption{}, Problem: p}
}

type NamedLookup struct {
	Source  string
	Value   string
	NameKey string
	Node    *FlowNode
}

func flNamedSource(source string) bool {
	switch source {
	case "rewards", "manageableRewards", "recipes":
		return true
	}
	return false
}

func UnnamedChoiceLookups(nodes []FlowNode) []NamedLookup {
	out := make([]NamedLookup, 0)
	for i := range nodes {
		out = flAppendUnnamed(out, &nodes[i])
	}
	return out
}

func flAppendUnnamed(out []NamedLookup, node *FlowNode) []NamedLookup {
	spec := SpecFor(node.Type)
	if spec == nil {
		return out
	}
	for _, field := range spec.Choices {
		if lookup, ok := flUnnamedLookup(node, field); ok {
			out = append(out, lookup)
		}
	}
	return out
}

func flUnnamedLookup(node *FlowNode, field ChoiceField) (NamedLookup, bool) {
	if field.NameKey == "" || !flNamedSource(field.Source) {
		return NamedLookup{}, false
	}
	value := fgAnyToString(node.Config[field.Key])
	if value == "" || flTruthy(node.Config[field.NameKey]) {
		return NamedLookup{}, false
	}
	return NamedLookup{Source: field.Source, Value: value, NameKey: field.NameKey, Node: node}, true
}
