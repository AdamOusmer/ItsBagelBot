// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strings"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

type SampleText struct {
	ResubMessage string
	StreamTitle  string
}

var (
	counterSteps  = map[string]bool{"counter": true, "counter_add": true, "counter_set": true}
	streamSamples = map[string]bool{"twitch.stream.online": true, "twitch.channel_update": true}
)

func InitialScenario(def Definition, samples SampleText) Scenario {
	scenario := DefaultScenario(def)
	kind := ScenarioKind(def)
	fields, _ := ScenarioFields(kind)
	for _, field := range fields {
		if field.Key == "bits" || field.Key == "viewers" {
			setDefault(&scenario, field)
		}
	}
	if kind == "twitch.sub.resub" {
		scenario.Message = samples.ResubMessage
	}
	if streamSamples[kind] {
		scenario.Title = samples.StreamTitle
	}
	if names := counterNames(def); len(names) > 0 {
		scenario.State = &StateSeed{Counters: names}
	}
	scenario.Args = scenarioArgs(def, scenario)
	return scenario
}

func counterNames(def Definition) map[string]float64 {
	raw, err := codec.Marshal(def)
	if err != nil {
		return nil
	}
	var tree any
	if codec.Unmarshal(raw, &tree) != nil {
		return nil
	}
	names := map[string]float64{}
	collectCounters(tree, names)
	return names
}

func collectCounters(value any, names map[string]float64) {
	switch v := value.(type) {
	case string:
		collectTokenCounters(v, names)
	case []any:
		for _, item := range v {
			collectCounters(item, names)
		}
	case map[string]any:
		if kind, _ := v["type"].(string); counterSteps[kind] {
			params, _ := v["params"].(map[string]any)
			name, _ := params["name"].(string)
			addCounter(names, name)
		}
		for _, item := range v {
			collectCounters(item, names)
		}
	}
}

func collectTokenCounters(text string, names map[string]float64) {
	for _, tok := range tmpl.Lex(text) {
		if isCounterRef(tok) {
			addCounter(names, tok.Payload)
		}
	}
}

func isCounterRef(tok tmpl.Token) bool {
	if tok.Kind != tmpl.KindVar || !tok.HasPayload {
		return false
	}
	return strings.EqualFold(tok.Name, "counter") && !strings.ContainsAny(tok.Payload, ":{}")
}

func addCounter(names map[string]float64, raw string) {
	if name := strings.ToLower(strings.TrimSpace(raw)); name != "" {
		names[name] = 0
	}
}
