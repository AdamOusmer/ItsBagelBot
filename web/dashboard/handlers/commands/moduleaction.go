// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"cmp"
	"maps"
	"net/http"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

type ModuleCall struct {
	Request *web.Request
	Session *session.Session
	UserID  string
	Form    forms.Form
}

type ModuleRefusal struct {
	Status int
	Data   map[string]any
}

type ModuleOutcome struct {
	Detail  string
	Verb    string
	Payload map[string]any
	Invalid bool
	Refusal *ModuleRefusal
}

type ModuleMutation func(ModuleCall) (ModuleOutcome, error)

type ModuleActionOpts struct {
	Invalid string
	AuditAs string
	Failure string
	Bare    bool
}

type moduleAction struct {
	modID   string
	op      string
	run     ModuleMutation
	invalid string
	auditAs string
	failure map[string]any
}

func moduleRefusal(r *web.Request, svc *services.Services, status int, data map[string]any) *web.Response {
	return forms.Fail(r, status, actionerrors.TranslateBody(svc.Catalog, middleware.RequestLocale(r), data))
}

func newModuleAction(modID, op string, run ModuleMutation, opts ModuleActionOpts) moduleAction {
	failure := map[string]any{"ok": false}
	if !opts.Bare {
		failure["error"] = cmp.Or(opts.Failure, "Could not update. Try again in a moment.")
	}
	return moduleAction{
		modID: modID, op: op, run: run, invalid: cmp.Or(opts.Invalid, "Invalid input."),
		auditAs: cmp.Or(opts.AuditAs, modID), failure: failure,
	}
}

func (a moduleAction) answer(call ModuleCall, outcome ModuleOutcome, err error) *web.Response {
	r, cur := call.Request, call.Session
	svc := services.From(r.Context())
	switch {
	case err != nil:
		svc.Log.Error("["+a.modID+"] "+a.op+" failed", zap.Error(err))
		return moduleRefusal(r, svc, rpc.ClientStatus(err), maps.Clone(a.failure))
	case outcome.Refusal != nil:
		return moduleRefusal(r, svc, outcome.Refusal.Status, outcome.Refusal.Data)
	case outcome.Invalid:
		return moduleRefusal(r, svc, http.StatusBadRequest, map[string]any{"ok": false, "error": a.invalid})
	}
	svc.AuditImpersonation(r.Context(), cur, a.auditAs+":"+cmp.Or(outcome.Verb, a.op), outcome.Detail)
	body := map[string]any{"ok": true}
	maps.Copy(body, outcome.Payload)
	return forms.Ok(r, body)
}

func (a moduleAction) handle(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if denied := gate.GateModulePage(cur, a.modID); denied != nil {
		return denied
	}
	if cur == nil {
		return moduleRefusal(r, svc, http.StatusUnauthorized, map[string]any{"ok": false, "error": "Not signed in."})
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	call := ModuleCall{Request: r, Session: cur, UserID: cur.EffectiveID(), Form: form}
	outcome, err := a.run(call)
	return a.answer(call, outcome, err)
}

func ModuleAction(modID, op string, run ModuleMutation, opts ModuleActionOpts) func(r *web.Request) *web.Response {
	return newModuleAction(modID, op, run, opts).handle
}

func SaveTriggers(modID string) ModuleMutation {
	return func(call ModuleCall) (ModuleOutcome, error) {
		edit := services.TriggerEdit{Next: call.Form.Text(catalog.DisabledTriggersKey)}
		if _, present := call.Form["before"]; present {
			edit.Before = new(call.Form.Text("before"))
		}
		ctx := call.Request.Context()
		saved, err := services.From(ctx).SaveDisabledTriggers(ctx, call.UserID, modID, edit)
		return ModuleOutcome{Detail: cmp.Or(saved.List, "all-on"), Payload: map[string]any{catalog.DisabledTriggersKey: saved.List}}, err
	}
}
