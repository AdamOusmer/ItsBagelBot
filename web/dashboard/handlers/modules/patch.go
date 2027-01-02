// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"

	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

func voiceKeys(def catalog.ModuleDef) []string {
	keys := []string{}
	for _, reply := range def.Replies {
		if reply.VoiceAlert != "" {
			keys = append(keys, reply.VoiceAlert+"Tts")
		}
	}
	return keys
}

func levelKeys(def catalog.ModuleDef) []string {
	keys := make([]string, len(def.Commands))
	for i, command := range def.Commands {
		keys[i] = command.PermKey
	}
	return slices.DeleteFunc(keys, func(key string) bool { return key == "" })
}

func allowedPatchKeys(def catalog.ModuleDef, triggers catalog.TriggerSet) []string {
	keys := append(valueKeys(def), enableKeys(def)...)
	keys = append(keys, voiceKeys(def)...)
	keys = append(keys, levelKeys(def)...)
	if len(triggers) > 0 {
		keys = append(keys, catalog.DisabledTriggersKey)
	}
	return keys
}

func partialText(form forms.Form) string {
	if _, sent := form["partial"]; !sent {
		return "{}"
	}
	return form.Text("partial")
}

func parsePartial(raw string, allowed []string) (map[string]string, bool) {
	var decoded any
	if json.Unmarshal([]byte(raw), &decoded) != nil {
		return nil, false
	}
	partial := map[string]string{}
	object, _ := decoded.(map[string]any)
	for key, value := range object {
		if !slices.Contains(allowed, key) {
			return nil, false
		}
		partial[key] = services.JSString(value)
	}
	return partial, true
}

func selectAccepts(field catalog.Field, value string) bool {
	if len(field.Options) == 0 || value == "" {
		return true
	}
	return slices.ContainsFunc(field.Options, func(option catalog.FieldOption) bool { return option.Value == value })
}

func selectsValid(def catalog.ModuleDef, partial map[string]string) bool {
	return !slices.ContainsFunc(def.Settings, func(field catalog.Field) bool { return rejectsSelect(field, partial) })
}

func rejectsSelect(field catalog.Field, partial map[string]string) bool {
	value, sent := partial[field.Key]
	return sent && field.Type == catalog.FieldSelect && !selectAccepts(field, value)
}

func manageLevel(level catalog.Perm) bool {
	return level != catalog.PermEveryone && slices.Contains(catalog.Perms(), level)
}

func levelsValid(def catalog.ModuleDef, partial map[string]string) bool {
	for _, key := range levelKeys(def) {
		if level, sent := partial[key]; sent && !manageLevel(catalog.Perm(level)) {
			return false
		}
	}
	return true
}

func choicesValid(def catalog.ModuleDef, partial map[string]string) bool {
	return selectsValid(def, partial) && levelsValid(def, partial)
}

func normalizeTriggerPatch(partial map[string]string, allowed catalog.TriggerSet) {
	raw, present := partial[catalog.DisabledTriggersKey]
	if !present {
		return
	}
	disabled := slices.Collect(maps.Keys(catalog.ParseDisabledTriggers(raw)))
	partial[catalog.DisabledTriggersKey] = catalog.FormatDisabledTriggers(disabled, allowed)
}

func validToggle(value string) bool { return value == "true" || value == "false" }

func (t writeTarget) voiceDenial(r *web.Request, partial map[string]string) *web.Response {
	var values []string
	for _, key := range voiceKeys(t.def) {
		if value, present := partial[key]; present {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return nil
	}
	ctx := r.Context()
	if !gate.BroadcasterPremium(ctx, t.svc, t.cur) {
		return refuse(r, t.svc, http.StatusForbidden, gate.PremiumOnly)
	}
	if !slices.ContainsFunc(values, func(value string) bool { return !validToggle(value) }) {
		return nil
	}
	return refuse(r, t.svc, http.StatusBadRequest, "Invalid patch.")
}

func requestedRevision(form forms.Form) *int {
	rev := 0
	number, ok := forms.JSFinite(form.Text("expected_rev"))
	if !ok {
		return &rev
	}
	if number <= kit.MaxSafeInteger && number >= -kit.MaxSafeInteger {
		rev = int(number)
	}
	return &rev
}

func PatchSettings(r *web.Request, def catalog.ModuleDef, form forms.Form) (*web.Response, bool) {
	cur := session.Current(r)
	return patch(r, writeTarget{def: def, uid: cur.EffectiveID(), cur: cur, svc: services.From(r.Context()), form: form})
}

func patch(r *web.Request, t writeTarget) (*web.Response, bool) {
	triggers := t.def.AllowedTriggers()
	partial, valid := parsePartial(partialText(t.form), allowedPatchKeys(t.def, triggers))
	if !valid || !choicesValid(t.def, partial) {
		return refuse(r, t.svc, http.StatusBadRequest, "Invalid patch."), false
	}
	normalizeTriggerPatch(partial, triggers)
	if denial := t.voiceDenial(r, partial); denial != nil {
		return denial, false
	}
	enabled, err := gatedEnabled(r, t, t.form.Checked("is_enabled"))
	if err != nil {
		return web.Fail(err), false
	}
	return applyPatch(r, t, t.patchRequest(enabled, t.attach(r, partial), requestedRevision(t.form)))
}

func applyPatch(r *web.Request, t writeTarget, request services.ModulePatch) (*web.Response, bool) {
	result, err := t.svc.PatchModule(r.Context(), request)
	if err != nil {
		t.svc.Log.Error("module patch failed", zap.String("module", t.def.ID), zap.Error(err))
		return forms.Fail(r, rpc.ClientStatus(err), map[string]any{"ok": false}), false
	}
	if result.Conflict {
		return forms.Ok(r, map[string]any{"ok": false, "conflict": true, "rev": result.Rev}), true
	}
	t.svc.AuditImpersonation(r.Context(), t.cur, "module:patch", t.def.ID+"="+boolText(request.IsEnabled))
	return forms.Ok(r, map[string]any{"ok": true, "rev": result.Rev, "conflict": false}), !result.Synced
}
