// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	fetchkeyrpc "ItsBagelBot/internal/domain/rpc/fetchkey"
	"ItsBagelBot/internal/domain/validate"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	testRunsPerMinute = 6
	rehearsalFallback = "draft"
)

var testBlockingFields = []string{"url", "path", "kind", "key_label"}

type FetchOutcome struct {
	OK     bool
	Status int
	Body   map[string]any
}

type defForm struct {
	validate.FetchDefFields
	IsEdit       bool
	OriginalName string
	Renamed      bool
}

func parseDefForm(form forms.Form) defForm {
	kind := "plain"
	var path []string
	if form.Text("kind") == "json" {
		kind = "json"
		path, _ = validate.ParseJSONPath(strings.TrimSpace(form.Text("path")))
	}
	name := validate.SlugifyName(form.Text("name"))
	original := validate.SlugifyName(form.Text("original_name"))
	edit := form.Text("edit") == "1"
	return defForm{
		FetchDefFields: validate.FetchDefFields{Name: name, URL: strings.TrimSpace(form.Text("url")), Kind: kind, Path: path, KeyLabel: validate.SlugifyName(form.Text("key_label"))},
		IsEdit:         edit,
		OriginalName:   original,
		Renamed:        edit && original != "" && original != name,
	}
}

func fetchFailure(status int, body map[string]any) FetchOutcome {
	return FetchOutcome{Status: status, Body: body}
}

func plainFetchFailure(status int) FetchOutcome {
	return fetchFailure(status, map[string]any{"ok": false})
}

func precheckConflicts(ctx context.Context, userID string, def defForm, errs validate.FetchDefErrors) {
	fresh, err := services.From(ctx).FetchList(ctx, userID, true)
	if err != nil {
		return
	}
	known := func(name string) bool {
		return slices.ContainsFunc(fresh.Defs, func(d fetchkeyrpc.FetchView) bool { return d.Name == name })
	}
	switch {
	case def.Name != def.OriginalName && known(def.Name):
		errs["name"] = fmt.Sprintf("A data source named %q already exists.", def.Name)
	case !known(def.Name) && len(fresh.Defs) >= validate.MaxFetchDefsPerBroadcaster:
		errs["name"] = fmt.Sprintf("At most %d data sources per channel.", validate.MaxFetchDefsPerBroadcaster)
	}
}

func mayUseKey(r *web.Request, userID string, def defForm) bool {
	if def.KeyLabel == "" || session.HasOwnerAccess(session.Current(r)) {
		return true
	}
	saved, err := services.From(r.Context()).FetchList(r.Context(), userID, true)
	return err == nil && slices.ContainsFunc(saved.Defs, func(d fetchkeyrpc.FetchView) bool {
		return d.KeyLabel == def.KeyLabel && d.URL == def.URL
	})
}

func ownerOnlyFetch() FetchOutcome {
	return fetchFailure(http.StatusForbidden, map[string]any{"ok": false, "error": "Only the account owner can do that."})
}

func saveFetch(r *web.Request, userID string, form forms.Form) FetchOutcome {
	svc := services.From(r.Context())
	def := parseDefForm(form)
	errs := validate.ValidateFetchDefFields(def.FetchDefFields)
	hadOther := errs["name"] == "" && len(errs) > 0
	first := errs.First()
	precheckConflicts(r.Context(), userID, def, errs)
	if len(errs) > 0 {
		if !hadOther {
			first = errs.First()
		}
		return fetchFailure(http.StatusBadRequest, map[string]any{"ok": false, "errors": errs, "error": first})
	}
	if !mayUseKey(r, userID, def) {
		return ownerOnlyFetch()
	}
	input := services.FetchDefInput{Name: def.Name, URL: def.URL, JSONPath: def.Path, IsActive: true, KeyLabel: def.KeyLabel}
	if def.Renamed {
		input.OriginalName = def.OriginalName
	}
	list, err := svc.FetchDefUpsert(r.Context(), userID, input)
	if err != nil {
		return plainFetchFailure(http.StatusBadRequest)
	}
	action := "fetchdef:create"
	if def.IsEdit {
		action = "fetchdef:update"
	}
	svc.AuditImpersonation(r.Context(), session.Current(r), action, def.Name)
	return FetchOutcome{OK: true, Body: map[string]any{"ok": true, "action": "fetchsaved", "name": def.Name, "defs": list.Defs, "keys": list.Keys}}
}

func removeFetch(r *web.Request, userID string, form forms.Form) FetchOutcome {
	svc := services.From(r.Context())
	name := validate.SlugifyName(form.Text("name"))
	if err := svc.FetchDefDelete(r.Context(), userID, name); err != nil {
		return plainFetchFailure(http.StatusBadRequest)
	}
	svc.AuditImpersonation(r.Context(), session.Current(r), "fetchdef:delete", name)
	list, err := svc.FetchList(r.Context(), userID, false)
	if err != nil {
		list = services.FetchList{Defs: []fetchkeyrpc.FetchView{}, Keys: []fetchkeyrpc.KeyView{}}
	}
	return FetchOutcome{OK: true, Body: map[string]any{"ok": true, "action": "fetchdeleted", "name": name, "defs": list.Defs, "keys": list.Keys}}
}

func testDraftError(def defForm) string {
	fields := def.FetchDefFields
	if fields.Name == "" {
		fields.Name = rehearsalFallback
	}
	errs := validate.ValidateFetchDefFields(fields)
	if !slices.ContainsFunc(testBlockingFields, func(field string) bool { return errs[field] != "" }) {
		return ""
	}
	if first := errs.First(); first != "" {
		return first
	}
	return "Fix the highlighted fields first."
}

func rehearsalName(def defForm) string {
	if def.Name != "" {
		return def.Name
	}
	if fromKey := validate.NormName(def.KeyLabel); fromKey != "" {
		return fromKey
	}
	return rehearsalFallback
}

func RehearseFetch(r *web.Request, userID string, form forms.Form) FetchOutcome {
	_, err := rate.Attempt(r.Context(), "fetchtest:"+userID, rate.PerMinute(testRunsPerMinute))
	var limited *rate.TooManyAttemptsError
	if errors.As(err, &limited) {
		return fetchFailure(http.StatusTooManyRequests, map[string]any{"ok": false, "error": "Too many test runs. Each one calls the real API. Wait about 10 seconds and try again."})
	}
	def := parseDefForm(form)
	if invalid := testDraftError(def); invalid != "" {
		return fetchFailure(http.StatusBadRequest, map[string]any{"ok": false, "error": invalid})
	}
	if !mayUseKey(r, userID, def) {
		return ownerOnlyFetch()
	}
	reply, err := services.From(r.Context()).FetchRehearse(r.Context(), userID, services.FetchDefInput{Name: rehearsalName(def), URL: def.URL, JSONPath: def.Path, KeyLabel: def.KeyLabel})
	if err != nil {
		return fetchFailure(http.StatusBadGateway, map[string]any{"ok": false, "error": "The fetch service did not answer. Try again in a moment."})
	}
	return FetchOutcome{OK: true, Body: map[string]any{"ok": true, "action": "fetchtested", "status": reply.Status, "values": reply.Values, "ms": reply.MS, "sample": reply.Sample}}
}
