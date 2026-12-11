// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"context"
	"net/http"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	flow "ItsBagelBot/pkg/automation"

	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	introSeenCookie  = "flows_intro_v2"
	recentRunsShown  = 20
	flowsLockedProps = "locked"
)

func (a actor) cards() ([]flow.FlowCard, error) {
	summaries, err := services.NewFlowStore(a.svc).Summaries(a.ctx(), a.uid)
	cards := make([]flow.FlowCard, 0, len(summaries))
	for _, row := range summaries {
		cards = append(cards, flow.CardFromSummary(flow.FlowSummary{Ref: row.Ref, Name: row.Name, Enabled: row.Enabled, Revision: row.Revision, Preview: row.Preview}))
	}
	return cards, err
}

func ShowFlows(r *web.Request) *web.Response {
	a, ok := newActor(r)
	if !ok {
		return loginRedirect()
	}
	if !a.premium() {
		return inertia.Render("Flows", inertia.Props{flowsLockedProps: true, "introSeen": true, "flows": []flow.FlowCard{}})
	}
	return inertia.Render("Flows", inertia.Props{
		flowsLockedProps: false,
		"introSeen":      r.CookieValue(introSeenCookie) == "1",
		"flows":          inertia.Lazy(func(context.Context) ([]flow.FlowCard, error) { return a.cards() }),
	})
}

func readTarget(r *web.Request) (ref flow.FlowRef, enabled, revision string, ok bool) {
	form, err := forms.ReadForm(r)
	if err != nil {
		return flow.FlowRef{}, "", "", false
	}
	ref, ok = flow.ParseFlowRouteID(form.Text("id"))
	return ref, form.Text("enabled"), form.Text("revision"), ok
}

func (a actor) toggleFlow() *web.Response {
	if denied := a.flowDenial(); denied != nil {
		return forms.Ok(a.r, denied)
	}
	ref, enabled, revision, ok := readTarget(a.r)
	if !ok {
		return forms.Ok(a.r, map[string]any{"ok": false, "reason": "failed"})
	}
	toggle := services.FlowToggle{Enabled: enabled == "1"}
	if revision != "" {
		toggle.Expected = &revision
	}
	result := services.NewFlowStore(a.svc).SetEnabled(a.ctx(), a.uid, ref, toggle)
	return forms.Ok(a.r, a.toggleReply(result))
}

func (a actor) removeFlow() *web.Response {
	if denied := a.flowDenial(); denied != nil {
		return forms.Ok(a.r, denied)
	}
	ref, _, _, ok := readTarget(a.r)
	if !ok {
		return forms.Ok(a.r, map[string]any{"ok": false, "reason": "failed"})
	}
	return forms.Ok(a.r, a.deleteReply(services.NewFlowStore(a.svc).Delete(a.ctx(), a.uid, ref)))
}

func (a actor) dismissIntro() *web.Response {
	if !a.premium() {
		return forms.Ok(a.r, map[string]any{"ok": false})
	}
	return forms.Ok(a.r, map[string]any{"ok": true}).WithCookie(cookie.New(introSeenCookie, "1", cookies.Year))
}

func (a actor) recentRuns() *web.Response {
	if !a.premium() {
		return forms.Ok(a.r, map[string]any{"ok": false})
	}
	runs, err := a.svc.AutomationRuns(a.ctx(), a.uid, "", recentRunsShown)
	if err != nil {
		return forms.Ok(a.r, map[string]any{"ok": false})
	}
	return forms.Ok(a.r, map[string]any{"ok": true, "runs": runs})
}

var flowsActions = map[string]func(actor) *web.Response{
	"dismissIntro":      actor.dismissIntro,
	"toggle":            actor.toggleFlow,
	"remove":            actor.removeFlow,
	"runs":              actor.recentRuns,
	"flowExport":        actor.exportFlows,
	"flowImportPreview": actor.previewImport,
	"flowImportCommit":  actor.commitImport,
}

func FlowsAction(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, ok := flowsActions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	if session.Current(r) == nil {
		return forms.Fail(r, http.StatusUnauthorized, map[string]any{"ok": false, "error": "Not signed in."})
	}
	a, _ := newActor(r)
	return run(a)
}
