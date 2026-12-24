// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"cmp"
	"context"
	"net/http"
	"regexp"
	"slices"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	domain "ItsBagelBot/internal/domain/automation"
	automationsrpc "ItsBagelBot/internal/domain/rpc/automations"
	"ItsBagelBot/internal/domain/validate"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/services"
)

var (
	devicePattern = regexp.MustCompile(`^[A-Za-z0-9:_-]{1,64}$`)
)

const rehearsalSeedBudget = 500 * time.Millisecond

var runRefusalStatus = map[string]int{"invalid": http.StatusBadRequest, "forbidden": http.StatusForbidden, "not_found": http.StatusNotFound}

type brandLights struct {
	KeyPresent bool   `json:"keyPresent"`
	Devices    any    `json:"devices"`
	Code       string `json:"code,omitempty"`
}

func lights(ctx context.Context, store *services.LightStore) brandLights {
	connection := store.Connection(ctx)
	if connection.KeyUnknown {
		return brandLights{KeyPresent: true, Devices: []any{}, Code: services.Unreachable}
	}
	if !connection.KeyPresent {
		return brandLights{Devices: []any{}}
	}
	list := store.ListDevices(ctx)
	return brandLights{KeyPresent: true, Devices: list.Devices, Code: list.Code}
}

func (a actor) lightsProp(brand string) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (brandLights, error) {
		return lights(ctx, a.svc.LightStore(brand, a.uid)), nil
	}, brand)
}

type editorData struct {
	RouteID  string
	Ref      *flow.FlowRef
	Revision *string
	Name     string
	Flow     *flow.Flow
	Issues   any

	Rehearsal *initialRehearsal
}

func (a actor) editor(routeID string) (editorData, int) {
	if routeID == flow.NewFlowID {
		drawn := flow.NewFlow("")
		return editorData{RouteID: routeID, Flow: &drawn, Issues: []any{}}, http.StatusOK
	}
	ref, ok := flow.ParseFlowRouteID(routeID)
	if !ok {
		return editorData{}, http.StatusNotFound
	}
	store := services.NewFlowStore(a.svc)
	stored, err := store.Load(a.ctx(), a.uid, ref)
	if err != nil {
		return editorData{}, http.StatusInternalServerError
	}
	if stored == nil {
		return editorData{}, http.StatusNotFound
	}
	stored.Definition, err = a.svc.RefreshManagedReward(a.ctx(), a.uid, stored.Definition)
	if err != nil {
		return editorData{}, http.StatusInternalServerError
	}
	drawn, issues := flow.DefinitionToFlow(stored.Definition, flow.FlowMeta{ID: routeID, Name: stored.Name, Enabled: stored.Enabled})
	data := editorData{RouteID: routeID, Ref: &ref, Revision: &stored.Revision, Name: stored.Name, Issues: []any{}}
	if len(issues) > 0 {
		data.Issues = issues
		return data, http.StatusOK
	}
	rehearsal := a.startRehearsal(stored.Definition)
	a.svc.AttachLogins(a.ctx(), drawn.Nodes)
	store.AttachChoiceNames(a.ctx(), a.uid, drawn.Nodes)
	data.Flow = &drawn
	data.Rehearsal = rehearsal()
	return data, http.StatusOK
}

type initialRehearsal struct {
	Scenario flow.Scenario `json:"scenario"`
	Result   flow.Result   `json:"result"`
}

func (a actor) startRehearsal(def flow.Definition) func() *initialRehearsal {
	scenario := flow.InitialScenario(def, flow.SampleText{
		ResubMessage: a.svc.Catalog.Translate(a.locale, "flows.test.sampleResubMessage", nil),
		StreamTitle:  a.svc.Catalog.Translate(a.locale, "flows.test.sampleStreamTitle", nil),
	})
	ctx := a.ctx()
	done := make(chan *initialRehearsal, 1)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, rehearsalSeedBudget)
		defer cancel()
		reply, err := a.svc.AutomationRehearse(ctx, automationsrpc.RehearseRequest{Definition: def, Scenario: &scenario, Locale: string(a.locale)})
		if err != nil || reply.Error != "" {
			done <- nil
			return
		}
		done <- &initialRehearsal{Scenario: scenario, Result: reply.Result}
	}()
	return func() *initialRehearsal { return <-done }
}

func (e editorData) props() inertia.Props {
	return inertia.Props{"routeId": e.RouteID, "ref": e.Ref, "revision": e.Revision, "name": e.Name, "flow": e.Flow, "issues": e.Issues, "rehearsal": e.Rehearsal}
}

func deferredChoice(a actor, load func(*services.FlowStore, context.Context, string) flow.ChoiceList) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (flow.ChoiceList, error) {
		return load(services.NewFlowStore(a.svc), ctx, a.uid), nil
	})
}

func (a actor) choiceProps(current string) inertia.Props {
	return inertia.Props{
		"rewards":           deferredChoice(a, (*services.FlowStore).RewardChoices),
		"manageableRewards": deferredChoice(a, (*services.FlowStore).ManageableRewardChoices),
		"counters":          deferredChoice(a, (*services.FlowStore).CounterChoices),
		"namedCooldowns":    deferredChoice(a, (*services.FlowStore).NamedCooldownChoices),
		"namedCountdowns":   deferredChoice(a, (*services.FlowStore).NamedCountdownChoices),
		"recipes": deferredChoice(a, func(store *services.FlowStore, ctx context.Context, uid string) flow.ChoiceList {
			return store.RecipeChoices(ctx, uid, current)
		}),
	}
}

func ShowFlowEditor(r *web.Request) *web.Response {
	a, ok := newActor(r)
	if !ok {
		return loginRedirect()
	}
	if !a.premium() {
		return web.Redirect("/flows")
	}
	data, status := a.editor(r.PathValue("id"))
	if status != http.StatusOK {
		return web.Abort(status)
	}
	current := ""
	if data.Ref != nil && data.Ref.Layer == "automation" {
		current = data.Ref.ID
	}
	props := data.props()
	for key, value := range a.choiceProps(current) {
		props[key] = value
	}
	for _, brand := range domain.LightsProviders {
		props[brand] = a.lightsProp(brand)
	}
	return inertia.Render("FlowEditor", props)
}

func (a actor) premiumOnly(body map[string]any) *web.Response {
	if !a.premium() {
		return forms.Fail(a.r, http.StatusForbidden, body)
	}
	return nil
}

func (a actor) editorRuns() *web.Response {
	if denied := a.premiumOnly(map[string]any{"ok": false}); denied != nil {
		return denied
	}
	ref, _, _, ok := readTarget(a.r)
	if !ok || ref.Layer != "automation" {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false})
	}
	runs, err := a.svc.AutomationRuns(a.ctx(), a.uid, ref.ID, 0)
	if err != nil {
		return forms.Fail(a.r, http.StatusBadGateway, map[string]any{"ok": false})
	}
	return forms.Ok(a.r, map[string]any{"ok": true, "runs": runs})
}

func (a actor) latestRevision(ref *flow.FlowRef, result services.FlowResult, reply map[string]any) map[string]any {
	stale := result.Reason == "conflict" && len(result.Issues) == 0
	if ref == nil || !stale {
		return reply
	}
	if latest, err := services.NewFlowStore(a.svc).Load(a.ctx(), a.uid, *ref); err == nil && latest != nil {
		reply["latestRevision"] = latest.Revision
	}
	return reply
}

func (a actor) saveFlow() *web.Response {
	if denied := a.flowDenial(); denied != nil {
		return forms.Ok(a.r, denied)
	}
	form, err := forms.ReadForm(a.r)
	if err != nil {
		return web.Fail(err)
	}
	lowered, refusal, ok := lowerSaveRequest(form.Text("payload"))
	if !ok {
		return forms.Ok(a.r, refusal)
	}
	if flow.UsesPremiumSteps(lowered.request.Flow) && !a.premium() {
		return forms.Ok(a.r, map[string]any{"ok": false, "reason": "denied", "error": a.tr("Premium only.")})
	}
	result := services.NewFlowStore(a.svc).Save(a.ctx(), a.uid, lowered.input())
	return forms.Ok(a.r, a.latestRevision(lowered.request.Ref, result, a.saveReply(result)))
}

func (a actor) runSaved() *web.Response {
	if message := a.flowDenial(); message != nil {
		return forms.Fail(a.r, http.StatusForbidden, map[string]any{"ok": false, "code": "forbidden", "error": message["error"]})
	}
	form, err := forms.ReadForm(a.r)
	if err != nil || form.Text("name") == "" {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "code": "invalid"})
	}
	result, err := a.svc.AutomationRunNow(a.ctx(), a.uid, form.Text("name"))
	if err == nil && result.OK {
		return forms.Ok(a.r, map[string]any{"ok": true})
	}
	code := "failed"
	if err == nil {
		code = cmp.Or(result.Code, code)
	}
	return forms.Fail(a.r, statusOr(runRefusalStatus, code), map[string]any{"ok": false, "code": code})
}

func statusOr(table map[string]int, code string) int {
	if status, known := table[code]; known {
		return status
	}
	return http.StatusBadGateway
}

var rewardRefusalStatus = map[string]int{"missing_scope": http.StatusForbidden, "duplicate_title": http.StatusConflict, "not_affiliate": http.StatusForbidden}

func parseRehearseRequest(r *web.Request) (automationsrpc.RehearseRequest, bool) {
	form, err := forms.ReadForm(r)
	payload := form.Text("payload")
	if err != nil || len(payload) > maxEditorPayloadBytes {
		return automationsrpc.RehearseRequest{}, false
	}
	var request automationsrpc.RehearseRequest
	return request, codec.UnmarshalFromString(payload, &request) == nil
}

func (a actor) rehearse() *web.Response {
	if denied := a.premiumOnly(map[string]any{"ok": false}); denied != nil {
		return denied
	}
	request, ok := parseRehearseRequest(a.r)
	if !ok {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "code": "invalid"})
	}
	reply, err := a.svc.AutomationRehearse(a.ctx(), request)
	if err != nil || reply.Error != "" {
		return forms.Fail(a.r, http.StatusBadGateway, map[string]any{"ok": false, "code": "failed"})
	}
	return forms.Ok(a.r, map[string]any{"ok": true, "result": reply.Result})
}

func (a actor) saveReward() *web.Response {
	if denied := a.flowDenial(); denied != nil {
		return forms.Ok(a.r, denied)
	}
	form, err := forms.ReadForm(a.r)
	if err != nil {
		return web.Fail(err)
	}
	draft, ok := services.ParseRewardDraft(services.DraftJSON(form.Text("payload")))
	if !ok {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr("Invalid reward.")})
	}
	mirrored, reason, err := a.svc.SaveManagedReward(a.ctx(), a.uid, draft)
	if err != nil {
		reason = "reward_failed"
	}
	if reason != "" {
		status := statusOr(rewardRefusalStatus, reason)
		return forms.Fail(a.r, status, map[string]any{"ok": false, "error": a.tr(reason), "status": status, "missingScope": reason == "missing_scope"})
	}
	return forms.Ok(a.r, map[string]any{"ok": true, "rewardId": mirrored.RewardID, "title": mirrored.Title, "cost": mirrored.Cost, "color": mirrored.Color, "cooldown": mirrored.Cooldown})
}

func (a actor) scenes() *web.Response {
	if denied := a.premiumOnly(map[string]any{"ok": false}); denied != nil {
		return denied
	}
	form, err := forms.ReadForm(a.r)
	device, sku := form.Text("device"), form.Text("sku")
	brand := cmp.Or(form.Text("provider"), domain.LightsProviderGovee)
	if !allTrue(err == nil, slices.Contains(domain.LightsProviders, brand), devicePattern.MatchString(device), devicePattern.MatchString(sku)) {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false})
	}
	list := services.NewFlowStore(a.svc).SceneChoices(a.ctx(), a.svc.LightStore(brand, a.uid), services.LightTarget{Device: device, SKU: sku})
	return forms.Ok(a.r, map[string]any{"ok": true, "list": list})
}

func (a actor) resolveUser() *web.Response {
	if denied := a.premiumOnly(map[string]any{"ok": false, "code": "failed"}); denied != nil {
		return denied
	}
	form, err := forms.ReadForm(a.r)
	login := form.Text("login")
	if err != nil || !validate.LoginPattern.MatchString(login) {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "code": "missing"})
	}
	found := a.svc.Identity().LookupTwitchUser(a.ctx(), login)
	switch found.Kind {
	case loginresolver.Found:
		return forms.Ok(a.r, map[string]any{"ok": true, "userId": found.Value.ID, "login": found.Value.Login})
	case loginresolver.Missing:
		return forms.Fail(a.r, http.StatusNotFound, map[string]any{"ok": false, "code": "missing"})
	}
	return forms.Fail(a.r, http.StatusBadGateway, map[string]any{"ok": false, "code": "failed"})
}

func (a actor) testFetch() *web.Response {
	if denied := gate.GateModulePage(a.cur, catalog.ModAutomations); denied != nil {
		return denied
	}
	if denied := a.premiumOnly(map[string]any{"ok": false, "error": a.tr("Premium only while in beta.")}); denied != nil {
		return denied
	}
	form, err := forms.ReadForm(a.r)
	if err != nil {
		return web.Fail(err)
	}
	out := commands.RehearseFetch(a.r, a.uid, form)
	if out.OK {
		return forms.Ok(a.r, out.Body)
	}
	return forms.Fail(a.r, out.Status, translatedBody(a, out.Body))
}

func translatedBody(a actor, body map[string]any) map[string]any {
	if message, ok := body["error"].(string); ok {
		body["error"] = a.tr(message)
	}
	return body
}

var flowEditorActions = map[string]func(actor) *web.Response{
	"runs":        actor.editorRuns,
	"save":        actor.saveFlow,
	"run":         actor.runSaved,
	"rehearse":    actor.rehearse,
	"reward":      actor.saveReward,
	"scenes":      actor.scenes,
	"resolveUser": actor.resolveUser,
	"testfetch":   actor.testFetch,
}

func FlowEditorAction(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, ok := flowEditorActions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	a, signedIn := newActor(r)
	if !signedIn {
		return forms.Fail(r, http.StatusUnauthorized, map[string]any{"ok": false, "error": "Not signed in."})
	}
	return run(a)
}
