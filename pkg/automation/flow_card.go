// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import "ItsBagelBot/pkg/codec"

type FlowCard struct {
	ID          string      `json:"id"`
	Ref         FlowRef     `json:"ref"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	When        string      `json:"when"`
	Enabled     bool        `json:"enabled"`
	Revision    string      `json:"revision"`
	Steps       int         `json:"steps"`
	Preview     FlowPreview `json:"preview"`
	Deletable   bool        `json:"deletable"`
}

func flEmptyPreview() FlowPreview {
	return FlowPreview{N: [][4]int{}, E: [][3]int{}}
}

func flReadPreview(text string) FlowPreview {
	if text == "" {
		return flEmptyPreview()
	}
	var parsed FlowPreview
	if err := codec.Unmarshal([]byte(text), &parsed); err != nil {
		return flEmptyPreview()
	}
	if parsed.N == nil || parsed.E == nil {
		return flEmptyPreview()
	}
	return parsed
}

type FlowSummary struct {
	Ref      FlowRef
	Name     string
	Enabled  bool
	Revision string
	Preview  string
}

func CardFromSummary(s FlowSummary) FlowCard {
	p := flReadPreview(s.Preview)
	return FlowCard{
		ID:        FlowRouteID(s.Ref),
		Ref:       s.Ref,
		Name:      s.Name,
		Enabled:   s.Enabled,
		Revision:  s.Revision,
		Steps:     len(p.N),
		Preview:   p,
		Deletable: s.Ref.Layer != "alert",
	}
}
