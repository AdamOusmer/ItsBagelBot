// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"slices"

	"ItsBagelBot/pkg/importer"
)

type exportError string

func (e exportError) Error() string {
	return string(e)
}

type role struct {
	id   string
	name string
}

type command struct {
	id              string
	name            string
	response        string
	kind            string
	aliases         []string
	roleIDs         []string
	enabledOnline   bool
	enabledOffline  bool
	cooldownSeconds int
}

type envelope struct {
	roles    []role
	commands []command
}

var cooldownKeys = []string{"cooldown", "global_cooldown", "user_cooldown"}

func looksLikeCommand(row importer.Row) bool {
	_, hasName := row["name"].(string)
	_, hasResponse := row["response"].(string)
	return hasName && hasResponse
}

func readRole(row importer.Row) (role, bool) {
	id := importer.TrimJS(importer.AsStr(row["id"]))
	return role{id: id, name: importer.AsStr(row["name"])}, id != ""
}

func readCooldown(row importer.Row) int {
	seconds := 0
	for _, key := range cooldownKeys {
		seconds = max(seconds, importer.TruncInt(row[key]))
	}
	return seconds
}

func notFalse(v any) bool {
	b, isBool := v.(bool)
	return b || !isBool
}

func readCommand(row importer.Row) command {
	return command{
		id:              importer.AsStr(row["id"]),
		name:            importer.AsStr(row["name"]),
		response:        importer.AsStr(row["response"]),
		kind:            importer.LowerJS(importer.TrimJS(importer.AsStr(row["type"]))),
		aliases:         importer.StrList(row["aliases"]),
		roleIDs:         importer.StrList(row["role_ids"]),
		enabledOnline:   notFalse(row["enabled_online"]),
		enabledOffline:  notFalse(row["enabled_offline"]),
		cooldownSeconds: readCooldown(row),
	}
}

func keyedRows(doc any) ([]importer.Row, error) {
	obj, ok := importer.AsObj(doc)
	if !ok {
		return nil, exportError("importer/fossabot: not a Fossabot commands feed: JSON must be an object or an array")
	}
	return importer.RowsOf(obj, "commands"), nil
}

func decodeRows(doc any) ([]importer.Row, error) {
	if list, ok := doc.([]any); ok {
		return importer.ObjectRows(list), nil
	}
	return keyedRows(doc)
}

func decodeEnvelope(data []byte) (envelope, error) {
	doc, err := importer.DecodeJSON(data)
	if err != nil {
		return envelope{}, exportError("importer/fossabot: not a Fossabot commands feed: " + err.Error())
	}
	rows, err := decodeRows(doc)
	if err != nil {
		return envelope{}, err
	}
	if !slices.ContainsFunc(rows, looksLikeCommand) {
		return envelope{}, exportError("importer/fossabot: no Fossabot commands here (each row needs name and response)")
	}
	env := envelope{}
	if obj, ok := importer.AsObj(doc); ok {
		for _, row := range importer.RowsOf(obj, "roles") {
			if r, ok := readRole(row); ok {
				env.roles = append(env.roles, r)
			}
		}
	}
	for _, row := range rows {
		env.commands = append(env.commands, readCommand(row))
	}
	return env, nil
}
