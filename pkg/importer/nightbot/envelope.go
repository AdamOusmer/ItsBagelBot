// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"slices"

	"ItsBagelBot/pkg/importer"
)

type exportError string

func (e exportError) Error() string {
	return string(e)
}

type envelope struct {
	commands []importer.Row
	timers   []importer.Row
}

func looksLikeCommand(row importer.Row) bool {
	_, hasMessage := row["message"].(string)
	_, hasName := row["name"].(string)
	return hasMessage && hasName
}

func looksLikeTimer(row importer.Row) bool {
	_, hasMessage := row["message"].(string)
	_, hasInterval := row["interval"]
	return hasMessage && hasInterval
}

func arrayEnvelope(list []any) (envelope, error) {
	commands := importer.ObjectRows(list)
	if slices.ContainsFunc(commands, looksLikeCommand) {
		return envelope{commands: commands}, nil
	}
	return envelope{}, exportError("importer/nightbot: that array holds no Nightbot commands (each row needs name and message)")
}

func decodeEnvelope(data []byte) (envelope, error) {
	doc, err := importer.DecodeJSON(data)
	if err != nil {
		return envelope{}, exportError("importer/nightbot: not a JSON export file: " + err.Error())
	}
	if list, ok := doc.([]any); ok {
		return arrayEnvelope(list)
	}
	obj, ok := importer.AsObj(doc)
	if !ok {
		return envelope{}, exportError("importer/nightbot: not a Nightbot export: JSON must be an object or an array")
	}
	env := envelope{
		commands: importer.RowsOf(obj, "commands"),
		timers:   importer.RowsOf(obj, "timers"),
	}
	if env.empty() {
		return envelope{}, exportError("importer/nightbot: no commands or timers found in this Nightbot account")
	}
	return env, nil
}

func (e envelope) empty() bool {
	return len(e.commands)+len(e.timers) == 0
}
