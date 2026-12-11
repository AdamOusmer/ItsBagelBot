// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"fmt"

	"ItsBagelBot/pkg/importer"
)

type envelope struct {
	commands []any
	timers   []any
}

func Parse(data []byte) (importer.ParseResult, error) {
	env, err := decodeEnvelope(data)
	if err != nil {
		return importer.ParseResult{}, err
	}
	state := newParseState()
	state.parseCommands(env.commands)
	if state.fetchDefs.Len() > 0 {
		state.manifest.Fetches = state.fetchDefs.List()
	}
	state.parseTimers(env.timers)
	return importer.ParseResult{Manifest: state.manifest, Diagnostics: state.diags}, nil
}

func decodeEnvelope(data []byte) (envelope, error) {
	doc, err := importer.DecodeJSON(data)
	if err != nil {
		return envelope{}, notEnvelope(err.Error())
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		return envelope{}, notEnvelope("JSON must be an object")
	}
	commands, err := arrayField(obj, "commands")
	if err != nil {
		return envelope{}, err
	}
	timers, err := arrayField(obj, "timers")
	if err != nil {
		return envelope{}, err
	}
	return envelope{commands: commands, timers: timers}, nil
}

func arrayField(obj map[string]any, field string) ([]any, error) {
	value, present := obj[field]
	if !present {
		return nil, nil
	}
	list, ok := value.([]any)
	if !ok {
		return nil, notEnvelope(field + " must be an array")
	}
	return list, nil
}

func notEnvelope(reason string) error {
	return fmt.Errorf("streamelements: payload is not a commands/timers envelope: %s", reason)
}

func entryObject(entry any) (map[string]any, bool) {
	switch v := entry.(type) {
	case map[string]any:
		return v, true
	case []any:
		return nil, true
	}
	return nil, false
}

func objectOrNil(v any) map[string]any {
	obj, _ := v.(map[string]any)
	return obj
}

func optionalFlag(v any) *bool {
	b, ok := v.(bool)
	if !ok {
		return nil
	}
	return &b
}

func flag(p *bool) bool {
	return p == nil || *p
}
