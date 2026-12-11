// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var digits = regexp.MustCompile(`^\d+$`)

const configPrefix = "cfg."

type writeTarget struct {
	def  catalog.ModuleDef
	uid  string
	cur  *session.Session
	svc  *services.Services
	form forms.Form
}

func valueKeys(def catalog.ModuleDef) []string {
	keys := []string{}
	for _, reply := range def.Replies {
		keys = append(keys, reply.MessageKey)
	}
	for _, field := range def.Settings {
		keys = append(keys, field.Key)
	}
	if def.ID == catalog.ModTriggers {
		keys = append(keys, "rules")
	}
	return keys
}

func enableKeys(def catalog.ModuleDef) []string {
	keys := []string{}
	for _, reply := range def.Replies {
		if reply.EnableKey != "" {
			keys = append(keys, reply.EnableKey)
		}
	}
	return keys
}

func formRevision(form forms.Form) (int, bool) {
	raw := form.Text("expected_rev")
	if !digits.MatchString(raw) {
		return 0, false
	}
	revision, err := strconv.ParseInt(raw, 10, 64)
	return int(revision), err == nil && revision <= kit.MaxSafeInteger
}

func buildConfig(def catalog.ModuleDef, form forms.Form) map[string]string {
	get := func(key string) string { return strings.TrimSpace(form.Text(configPrefix + key)) }
	config := map[string]string{}
	for _, key := range valueKeys(def) {
		setNonEmpty(config, key, get(key))
	}
	for _, key := range enableKeys(def) {
		setNonEmpty(config, key, offOnly(get(key)))
	}
	return config
}

func setNonEmpty(config map[string]string, key, value string) {
	if value != "" {
		config[key] = value
	}
}

func offOnly(value string) string {
	if value == "off" {
		return value
	}
	return ""
}

func gatedEnabled(r *web.Request, t writeTarget, requested bool) (bool, error) {
	if !requested || t.def.Parent == "" {
		return requested, nil
	}
	return t.svc.ModuleParentEnabled(r.Context(), t.uid, t.def.Parent)
}

func resolveWrite(r *web.Request, svc *services.Services) (writeTarget, *web.Response) {
	cur := session.Current(r)
	if res := gate.GateSection(cur, section); res != nil {
		return writeTarget{}, res
	}
	def, found := catalog.Module(r.PathValue("id"))
	if !found || def.Href != "" {
		return writeTarget{}, refuse(r, svc, http.StatusNotFound, "Unknown module.")
	}
	if status, message := gate.ModuleWriteDenial(r.Context(), svc, cur, def); status != 0 {
		return writeTarget{}, refuse(r, svc, status, message)
	}
	if cur == nil {
		return writeTarget{}, notSignedIn(r, svc)
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return writeTarget{}, web.Fail(err)
	}
	return writeTarget{def: def, uid: cur.EffectiveID(), cur: cur, svc: svc, form: form}, nil
}

func EditorAction(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	name := forms.ActionName(r)
	if name != "save" && name != "patch" {
		return forms.UnknownAction(name)
	}
	target, res := resolveWrite(r, svc)
	if res != nil {
		return res
	}
	if name == "save" {
		return save(r, target)
	}
	res, fresh := patch(r, target)
	return withFreshRead(r, res, target.def.ID, fresh)
}

func (t writeTarget) attach(r *web.Request, config map[string]string) map[string]string {
	ctx := r.Context()
	premium := func() bool { return gate.BroadcasterPremium(ctx, t.svc, t.cur) }
	return t.svc.AttachLinkedUUID(ctx, t.def, config, services.LinkedUUIDRequest{UserID: t.uid, Premium: premium})
}

func (t writeTarget) patchRequest(enabled bool, partial map[string]string, expectedRev *int) services.ModulePatch {
	values := make(map[string]any, len(partial))
	for key, value := range partial {
		values[key] = value
	}
	return services.ModulePatch{UserID: t.uid, Name: t.def.ID, IsEnabled: enabled, Partial: values, ExpectedRev: expectedRev}
}

type draft struct {
	enabled     bool
	config      map[string]string
	expectedRev *int
}

type saved struct {
	synced   bool
	conflict bool
}

func (t writeTarget) persist(r *web.Request, d draft) (saved, error) {
	ctx := r.Context()
	partial := make(map[string]string, len(d.config))
	for _, key := range append(valueKeys(t.def), enableKeys(t.def)...) {
		partial[key] = d.config[key]
	}
	for key, value := range d.config {
		partial[key] = value
	}
	result, err := t.svc.PatchModule(ctx, t.patchRequest(d.enabled, partial, d.expectedRev))
	return saved{synced: result.Synced, conflict: result.Conflict}, err
}

func save(r *web.Request, t writeTarget) *web.Response {
	requested := t.form.Checked("is_enabled")
	revision, revisionOK := formRevision(t.form)
	if t.def.ID == catalog.ModAlerts && !revisionOK {
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"ok": false})
	}
	enabled, err := gatedEnabled(r, t, requested)
	if err != nil {
		return web.Fail(err)
	}
	var expectedRev *int
	if revisionOK {
		expectedRev = &revision
	}
	config := t.attach(r, buildConfig(t.def, t.form))
	result, err := t.persist(r, draft{enabled: enabled, config: config, expectedRev: expectedRev})
	if err != nil {
		t.svc.Log.Error("module save failed", zap.String("module", t.def.ID), zap.Error(err))
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"ok": false})
	}
	var res *web.Response
	if result.conflict {
		res = forms.Fail(r, http.StatusConflict, map[string]any{"ok": false, "conflict": true})
	} else {
		t.svc.AuditImpersonation(r.Context(), t.cur, "module:update", t.def.ID+"="+boolText(enabled))
		res = forms.Ok(r, map[string]any{"ok": true, "enabled": enabled})
	}
	return withFreshRead(r, res, t.def.ID, !result.synced)
}

func withFreshRead(r *web.Request, res *web.Response, id string, fresh bool) *web.Response {
	if !fresh {
		return res
	}
	return res.WithCookie(freshCookie(r, id, true))
}
