//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"maps"
	"slices"
	"time"
)

func (rt *runtime) contentRoutes() map[string]route {
	projector, commands, modules, quote := rt.sub.Projector, rt.sub.Commands, rt.sub.Modules, rt.sub.Modules+".quote"
	return map[string]route{
		projector + ".commands.get":         func(object) any { return object{"user_id": ownerID, "commands": rt.commands} },
		projector + ".modules.get":          func(object) any { return object{"user_id": ownerID, "modules": rt.modules} },
		projector + ".modules.replace":      rt.replaceModules,
		commands + ".move":                  rt.moveCommand,
		commands + ".upsert":                rt.upsertCommand,
		commands + ".set_active":            rt.setCommandActive,
		commands + ".restore":               rt.restoreCommand,
		commands + ".delete":                rt.deleteCommand,
		commands + ".fetch_list":            func(object) any { return object{"fetches": rt.fetchDefs, "keys": rt.fetchKeys} },
		commands + ".fetch_set_def":         rt.setFetchDef,
		commands + ".fetch_delete":          rt.deleteFetch,
		commands + ".fetch_set_key":         rt.setFetchKey,
		modules + ".list":                   func(object) any { return object{"modules": rt.modules} },
		modules + ".upsert":                 rt.upsertModule,
		modules + ".patch":                  rt.patchModule,
		modules + ".personality.feed.board": func(object) any { return feedBoard() },
		quote + ".list":                     func(object) any { return object{"quotes": rt.quotes} },
		quote + ".add":                      rt.addQuote,
		quote + ".edit":                     rt.editQuote,
		quote + ".remove":                   rt.removeQuote,
		rt.sub.Dashboard + ".voice_get":     func(object) any { return voiceAllowance() },
		rt.sub.Dashboard + ".voice_safety":  func(object) any { return object{"paused_until": 0} },
		"rpc.voice.test":                    func(object) any { return object{"status": "queued"} },
		rt.sub.Overlays + ".tts.get":        func(object) any { return rt.voiceView() },
		rt.sub.Overlays + ".tts.save":       rt.saveVoice,
		rt.sub.Overlays + ".tts.rotate":     rt.rotateVoice,
		rt.sub.Overlays + ".tts.blocks":     func(object) any { return object{"viewers": rt.blocked} },
		rt.sub.Overlays + ".tts.block":      rt.blockViewer,
		rt.sub.Overlays + ".tts.unblock":    rt.unblockViewer,
	}
}

func rowsOf(body object, key string) []object {
	raw, _ := body[key].([]any)
	rows := make([]object, 0, len(raw))
	for _, item := range raw {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func (rt *runtime) command(name string) object {
	for _, row := range rt.commands {
		if row["name"] == name {
			return row
		}
	}
	return nil
}

func (rt *runtime) setCommandActive(body object) any {
	row := rt.command(text(body, "name"))
	if row == nil {
		return refusal("not_found", "command not found")
	}
	if staleCommand(body, row) {
		return refusal("conflict", "command changed")
	}
	row["revision"] = intOf(row["revision"]) + 1
	row["is_active"] = body["is_active"]
	return object{"command": row}
}

func (rt *runtime) restoreCommand(body object) any {
	if rt.command(text(body, "name")) != nil {
		return refusal("conflict", "command already exists")
	}
	row := rt.writeCommand(body, "", text(body, "restore_uses"))
	return object{"restored": true, "command": row}
}

func (rt *runtime) replaceModules(body object) any {
	rt.modules = rowsOf(body, "modules")
	return object{"user_id": ownerID, "modules": rt.modules}
}

func (rt *runtime) upsertCommand(body object) any {
	name, original := text(body, "name"), text(body, "original_name")
	if original == "" {
		original = name
	}
	prior := rt.command(original)
	if staleCommand(body, prior) {
		return refusal("conflict", "command changed")
	}
	return object{"command": rt.writeCommand(body, original, text(prior, "uses"))}
}

func staleCommand(body, row object) bool {
	id, rev := intOf(body["expected_id"]), intOf(body["expected_rev"])
	if id == 0 && rev == 0 {
		return false
	}
	return id != intOf(row["command_id"]) || rev != intOf(row["revision"])
}

func (rt *runtime) writeCommand(body object, original, uses string) object {
	if uses == "" {
		uses = "0"
	}
	name := text(body, "name")
	prior := rt.command(original)
	id := intOf(prior["command_id"])
	if id == 0 {
		rt.commandSequence++
		id = rt.commandSequence
	}
	row := object{"uses": uses, "command_id": id, "revision": intOf(prior["revision"]) + 1}
	for _, key := range []string{"name", "aliases", "response", "is_active", "stream_online_only", "perm", "cooldown", "user_cooldown", "allowed_user_id", "bump_counter"} {
		if value, ok := body[key]; ok {
			row[key] = value
		}
	}
	rt.commands = slices.DeleteFunc(rt.commands, func(existing object) bool { return existing["name"] == original || existing["name"] == name })
	rt.commands = append(rt.commands, row)
	return row
}

func (rt *runtime) deleteCommand(body object) any {
	name := text(body, "name")
	if staleCommand(body, rt.command(name)) {
		return refusal("conflict", "command changed")
	}
	rt.commands = slices.DeleteFunc(rt.commands, func(row object) bool { return row["name"] == name })
	return object{"commands": rt.commands}
}

func (rt *runtime) writeModule(body object, merge bool) object {
	name := text(body, "name")
	configs := object{}
	row := object{"name": name, "revision": 0}
	for _, existing := range rt.modules {
		if existing["name"] == name {
			row = existing
			if current, ok := existing["configs"].(map[string]any); ok && merge {
				maps.Copy(configs, current)
			}
		}
	}
	if given, ok := body["configs"].(map[string]any); ok {
		maps.Copy(configs, given)
	}
	row["is_enabled"], row["configs"], row["revision"] = body["is_enabled"], configs, intOf(row["revision"])+1
	if !slices.ContainsFunc(rt.modules, func(existing object) bool { return existing["name"] == name }) {
		rt.modules = append(rt.modules, row)
	}
	return row
}

func intOf(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case float64:
		return int(typed)
	}
	return 0
}

func (rt *runtime) upsertModule(body object) any {
	rt.writeModule(body, false)
	return object{"modules": rt.modules}
}

func (rt *runtime) patchModule(body object) any {
	row := rt.writeModule(body, true)
	return object{"modules": rt.modules, "rev": row["revision"]}
}

func (rt *runtime) nextQuoteNumber() int {
	highest := 0
	for _, row := range rt.quotes {
		highest = max(highest, row["number"].(int))
	}
	return highest + 1
}

func quoteRow(body object, number int, addedBy string) object {
	return object{"number": number, "text": text(body, "text"), "added_by": addedBy, "created_at": text(body, "created_at")}
}

func (rt *runtime) addQuote(body object) any {
	addedBy := text(body, "added_by")
	if addedBy == "" {
		addedBy = "dashboard"
	}
	row := quoteRow(body, rt.nextQuoteNumber(), addedBy)
	rt.quotes = append(rt.quotes, row)
	return object{"quote": row}
}

func (rt *runtime) quoteAt(body object) int {
	wanted := number(body, "number")
	return slices.IndexFunc(rt.quotes, func(row object) bool { return row["number"] == wanted })
}

func (rt *runtime) editQuote(body object) any {
	at := rt.quoteAt(body)
	if at < 0 {
		return object{"found": false}
	}
	previous := rt.quotes[at]
	rt.quotes[at] = quoteRow(body, previous["number"].(int), text(previous, "added_by"))
	return object{"found": true, "quote": rt.quotes[at]}
}

func (rt *runtime) removeQuote(body object) any {
	at := rt.quoteAt(body)
	if at >= 0 {
		rt.quotes = slices.Delete(rt.quotes, at, at+1)
	}
	return object{"found": at >= 0}
}

func (rt *runtime) setFetchDef(body object) any {
	name, original := text(body, "name"), text(body, "original_name")
	rt.fetchDefs = slices.DeleteFunc(rt.fetchDefs, func(row object) bool { return row["name"] == name || row["name"] == original })
	row := object{"name": name, "url": body["url"], "json_path": body["json_path"], "is_active": body["is_active"], "key_label": text(body, "key_label")}
	rt.fetchDefs = append(rt.fetchDefs, row)
	return object{"ok": true}
}

func (rt *runtime) deleteFetch(body object) any {
	name, label := text(body, "name"), text(body, "label")
	if text(body, "kind") == "key" {
		rt.fetchKeys = slices.DeleteFunc(rt.fetchKeys, func(row object) bool { return row["label"] == label })
	} else {
		rt.fetchDefs = slices.DeleteFunc(rt.fetchDefs, func(row object) bool { return row["name"] == name })
	}
	return object{"ok": true}
}

func (rt *runtime) setFetchKey(body object) any {
	label, value := text(body, "label"), text(body, "value")
	last4 := value[max(0, len(value)-4):]
	rt.fetchKeys = slices.DeleteFunc(rt.fetchKeys, func(row object) bool { return row["label"] == label })
	rt.fetchKeys = append(rt.fetchKeys, object{"label": label, "last4": last4, "created_at": time.Now().UTC().Format(time.RFC3339)})
	return object{"last4": last4}
}

func (rt *runtime) voiceView() object {
	return object{"settings": rt.voice, "configured": true, "revision": rt.voiceRevision}
}

func (rt *runtime) saveVoice(body object) any {
	if given, ok := body["settings"].(map[string]any); ok {
		rt.voice = given
		rt.voiceRevision++
	}
	return rt.voiceView()
}

func (rt *runtime) rotateVoice(object) any {
	view := rt.voiceView()
	view["url"] = "https://overlay.itsbagelbot.com/tts#demo-" + time.Now().Format("20060102150405")
	return view
}

func (rt *runtime) blockViewer(body object) any {
	rt.blocked = append(rt.blocked, object{"viewer_id": text(body, "viewer_id"), "viewer_login": text(body, "viewer_login"), "created_at": time.Now().Unix()})
	return object{"viewers": rt.blocked}
}

func (rt *runtime) unblockViewer(body object) any {
	id := text(body, "viewer_id")
	rt.blocked = slices.DeleteFunc(rt.blocked, func(row object) bool { return row["viewer_id"] == id })
	return object{"viewers": rt.blocked}
}
