// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.uber.org/zap"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const notSignedIn = "Not signed in."

func RegisterApp(r *routing.Router, _ *services.Services) {
	r.Get("/songqueue", show)
	r.Post("/songqueue", action)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/songqueue/queue", queue)
	r.Get("/songqueue/lookup", lookupSongs)
	r.Get("/songqueue/viewer", lookupViewer)
}

func RegisterPublic(r *routing.Router, _ *services.Services) {
	r.Get("/spotify/connect", Connect)
	r.Get("/spotify/callback", Callback)
}

func RegisterEdge(r *routing.Router, _ *services.Services) {
	r.Get("/queue/{user}", QueuePage)
	r.Get("/queue/{user}/data", QueueData)
	r.Get("/sr/{user}", SongRequestPage)
	r.Get("/sr/{user}/data", SongRequestData)
}

func queueView(ctx context.Context, svc *services.Services, userID string, connected bool) QueueView {
	doc := svc.SongqueueDoc(ctx, userID)
	pendingOnly := doc.Current == nil && len(doc.Up) == 0
	if !connected || pendingOnly {
		return ShapeQueue(doc, nil, time.Now().UnixMilli())
	}
	return ShapeQueue(doc, svc.SpotifyPlayerQueue(ctx, userID), time.Now().UnixMilli())
}

func pageProps(r *web.Request, svc *services.Services, userID string) (inertia.Props, error) {
	ctx := r.Context()
	store := NewStore(svc, userID)
	view, err := store.ReadLive(ctx)
	if err != nil {
		return nil, err
	}
	grant, app := store.Grant(ctx), store.App(ctx)
	redirectURI := svc.Config.SpotifyRedirectURI
	errorSlug := oauth.SpotifyFeedback(r.URL.Query(), redirectURI)
	scopeGap := []string{}
	if grant.Connected {
		scopeGap = missingScopes(svc.Config.SpotifyScopes, grant.Scopes)
	}
	props := viewProps(view)
	props["queue"] = queueView(ctx, svc, userID, grant.Connected)
	props["connected"] = grant.Connected
	props["grantUnknown"] = grant.Unknown
	props["scopeGap"] = scopeGap
	props["needsReconnect"] = grant.Connected && grant.NeedsReconnect
	props["app"] = app
	props["redirectUri"] = redirectURI
	props["justConnected"] = r.URL.Query().Get("connected") == "1"
	props["errorSlug"] = errorSlug
	props["handoffUrl"] = handoffURL(r)
	return props, nil
}

func handoffURL(r *web.Request) string {
	if session.HasOwnerAccess(session.Current(r)) {
		return ""
	}
	return middleware.RequestOrigin(r) + songqueuePath
}

func missingScopes(required, granted []string) []string {
	gap := []string{}
	for _, scope := range required {
		if !slices.Contains(granted, scope) {
			gap = append(gap, scope)
		}
	}
	return gap
}

func viewProps(view View) inertia.Props {
	return inertia.Props{
		"enabled": view.Enabled, "revision": view.Revision, "sr": view.Sr, "redeem": view.Redeem, "quotas": view.Quotas,
		"maxDepth": view.MaxDepth, "disabledTriggers": view.DisabledTriggers,
		"rules": view.Rules, "blocklist": view.Blocklist, "bannedViewers": view.BannedViewers,
	}
}

func blankProps(r *web.Request) inertia.Props {
	props := viewProps(blankView())
	props["queue"] = QueueView{Up: []QueueRow{}}
	props["connected"] = false
	props["grantUnknown"] = false
	props["scopeGap"] = []string{}
	props["needsReconnect"] = false
	props["app"] = App{}
	props["redirectUri"] = ""
	props["justConnected"] = false
	props["errorSlug"] = ""
	props["handoffUrl"] = handoffURL(r)
	props["degraded"] = true
	return props
}

func show(r *web.Request) *web.Response {
	current := session.Current(r)
	if refused := gate.GateModulePage(current, catalog.ModSongqueue); refused != nil {
		return refused
	}
	if current == nil {
		return web.Redirect(loginPath)
	}
	svc := services.From(r.Context())
	props, err := pageProps(r, svc, current.EffectiveID())
	if err != nil {
		return inertia.Render("Songqueue", blankProps(r))
	}
	return inertia.Render("Songqueue", props)
}

func queue(r *web.Request) *web.Response {
	current := session.Current(r)
	if refused := gate.GateModulePage(current, catalog.ModSongqueue); refused != nil {
		return refused
	}
	if current == nil {
		return web.JSON(map[string]any{"queue": nil}).WithStatus(http.StatusUnauthorized)
	}
	svc := services.From(r.Context())
	userID := current.EffectiveID()
	grant := NewStore(svc, userID).Grant(r.Context())
	return web.JSON(map[string]any{"queue": queueView(r.Context(), svc, userID, grant.Connected)}).WithHeader("Cache-Control", "no-store")
}

type actionForm struct {
	Requests         string `json:"requests"`
	ClientID         string `json:"client_id"`
	ClientSecret     string `json:"client_secret"`
	IsEnabled        string `json:"is_enabled"`
	SrEnabled        string `json:"sr_enabled"`
	Perm             string `json:"perm"`
	SrAllowOffline   string `json:"sr_allow_offline"`
	QuotaEveryone    string `json:"quota_everyone"`
	QuotaSub         string `json:"quota_sub"`
	QuotaVIP         string `json:"quota_vip"`
	QuotaMod         string `json:"quota_mod"`
	MaxDepth         string `json:"max_depth"`
	RedeemEnabled    string `json:"redeem_enabled"`
	RedeemOffline    string `json:"redeem_allow_offline"`
	Title            string `json:"title"`
	Cost             string `json:"cost"`
	Color            string `json:"color"`
	Cooldown         string `json:"cooldown"`
	OnRedeem         string `json:"onRedeem"`
	ReplyMessage     string `json:"replyMessage"`
	DisabledTriggers string `json:"disabledTriggers"`
	Entries          string `json:"entries"`
	MaxPerArtist     string `json:"max_per_artist"`
	MaxMinutes       string `json:"max_minutes"`
	RefuseExplicit   string `json:"refuse_explicit"`
	RefuseDuplicates string `json:"refuse_duplicates"`

	ExpectedRev *int    `json:"expected_rev"`
	Before      *string `json:"before"`
}

func (f actionForm) rewardField(name string) string {
	switch name {
	case "title":
		return f.Title
	case "cost":
		return f.Cost
	case "color":
		return f.Color
	case "cooldown":
		return f.Cooldown
	case "onRedeem":
		return f.OnRedeem
	case "replyMessage":
		return f.ReplyMessage
	}
	return ""
}

type refusal struct {
	status int
	data   map[string]any
}

type outcome struct {
	detail      string
	data        map[string]any
	credentials *credentialIssue
	refused     *refusal
}

type operation struct {
	audit string
	run   func(ctx context.Context, store Store, form actionForm) (outcome, error)
}

func settle(result Result, detail string) outcome {
	if !result.OK {
		return outcome{refused: resultRefusal(result)}
	}
	out := outcome{detail: detail}
	if result.Revision != 0 {
		out.data = map[string]any{"revision": result.Revision}
	}
	return out
}

type flagRefusal struct {
	status int
	key    string
	error  string
	set    func(Result) bool
}

var flagRefusals = []flagRefusal{
	{http.StatusForbidden, "missingScope", "", func(r Result) bool { return r.MissingScope }},
	{http.StatusForbidden, "missingSpotifyScope", "", func(r Result) bool { return r.MissingSpotifyScope }},
	{http.StatusConflict, "duplicateTitle", "duplicate_title", func(r Result) bool { return r.DuplicateTitle }},
	{http.StatusForbidden, "notAffiliate", "not_affiliate", func(r Result) bool { return r.NotAffiliate }},
}

func resultRefusal(result Result) *refusal {
	for _, flag := range flagRefusals {
		if !flag.set(result) {
			continue
		}
		data := map[string]any{"ok": false, flag.key: true}
		if flag.error != "" {
			data["error"] = flag.error
		}
		return &refusal{flag.status, data}
	}
	if result.Code != "" {
		return &refusal{http.StatusBadRequest, map[string]any{"ok": false, "code": result.Code}}
	}
	message := result.Error
	if message == "" {
		message = "failed"
	}
	return &refusal{http.StatusBadRequest, map[string]any{"ok": false, "error": message}}
}

func switchOn(value string) bool { return value == "on" }

func quotaDetail(quotas Quotas, depth *int) string {
	tiers := []struct {
		name  string
		count *int
	}{{"everyone", quotas.Everyone}, {"sub", quotas.Sub}, {"vip", quotas.VIP}, {"mod", quotas.Mod}, {"queue", depth}}
	detail := ""
	for index, tier := range tiers {
		if index > 0 {
			detail += "/"
		}
		detail += tier.name + "=" + countText(tier.count)
	}
	return detail
}

func countText(count *int) string {
	if count == nil {
		return "inf"
	}
	return strconv.Itoa(*count)
}

func runClearApp(ctx context.Context, store Store, _ actionForm) (outcome, error) {
	result, err := store.ClearApp(ctx)
	return settle(result, ""), err
}

func runToggle(ctx context.Context, store Store, form actionForm) (outcome, error) {
	enabled := switchOn(form.IsEnabled)
	result, err := store.SetEnabled(ctx, enabled)
	return settle(result, strconv.FormatBool(enabled)), err
}

func runSr(ctx context.Context, store Store, form actionForm) (outcome, error) {
	sr := SrConfig{Enabled: switchOn(form.SrEnabled), Perm: oneOf(srPerms, string(catalog.PermEveryone), form.Perm), AllowOffline: switchOn(form.SrAllowOffline)}
	result, err := store.SaveSr(ctx, form.ExpectedRev, sr)
	return settle(result, strconv.FormatBool(sr.Enabled)+"/"+sr.Perm+"/off="+strconv.FormatBool(sr.AllowOffline)), err
}

func runQuotas(ctx context.Context, store Store, form actionForm) (outcome, error) {
	quotas := Quotas{Everyone: positiveCount(form.QuotaEveryone), Sub: positiveCount(form.QuotaSub), VIP: positiveCount(form.QuotaVIP), Mod: positiveCount(form.QuotaMod)}
	limits := Limits{Quotas: quotas, MaxDepth: positiveCount(form.MaxDepth), Rules: SongRules{
		MaxPerArtist: positiveCount(form.MaxPerArtist), MaxMinutes: positiveCount(form.MaxMinutes),
		RefuseExplicit: switchOn(form.RefuseExplicit), RefuseDuplicates: switchOn(form.RefuseDuplicates),
	}}
	result, err := store.SaveLimits(ctx, form.ExpectedRev, limits)
	return settle(result, quotaDetail(quotas, limits.MaxDepth)+limits.Rules.detail()), err
}

func runRedeemToggle(ctx context.Context, store Store, form actionForm) (outcome, error) {
	enabled, offline := switchOn(form.RedeemEnabled), switchOn(form.RedeemOffline)
	result, err := store.SetRedeemPath(ctx, form.ExpectedRev, enabled, offline)
	return settle(result, strconv.FormatBool(enabled)+"/off="+strconv.FormatBool(offline)), err
}

func runSaveReward(ctx context.Context, store Store, form actionForm) (outcome, error) {
	draft, message := channelpoints.ParseRewardCore(form.rewardField)
	if message != "" {
		return outcome{refused: &refusal{http.StatusBadRequest, map[string]any{"ok": false, "error": message}}}, nil
	}
	result, err := store.SaveReward(ctx, form.ExpectedRev, draft)
	return settle(result, draft.Title), err
}

func runDeleteReward(ctx context.Context, store Store, form actionForm) (outcome, error) {
	result, err := store.DeleteReward(ctx, form.ExpectedRev)
	return settle(result, ""), err
}

func runDisconnect(ctx context.Context, store Store, _ actionForm) (outcome, error) {
	result, err := store.Disconnect(ctx)
	return settle(result, ""), err
}

func runSkip(ctx context.Context, store Store, _ actionForm) (outcome, error) {
	result, err := store.Skip(ctx)
	return settle(result, ""), err
}

func runUnqueue(ctx context.Context, store Store, form actionForm) (outcome, error) {
	selected := gossiprpc.SpotifyUnqueueRequest{ChannelID: store.userID}
	if err := codec.Unmarshal([]byte(form.Requests), &selected.IDs); err != nil || !selected.ValidSelection() {
		return settle(Result{Code: "invalid_selection"}, ""), nil
	}
	count, err := store.backend.RemoveSongRequests(ctx, selected)
	if err == nil && count != len(selected.IDs) {
		return settle(Result{Code: "queue_changed"}, ""), nil
	}
	return outcome{detail: strconv.Itoa(count)}, err
}

func runTriggers(ctx context.Context, store Store, form actionForm) (outcome, error) {
	saved, err := store.backend.SaveDisabledTriggers(ctx, store.userID, moduleName, services.TriggerEdit{Before: form.Before, Next: form.DisabledTriggers})
	return outcome{detail: cmp.Or(saved.List, "all-on"), data: map[string]any{catalog.DisabledTriggersKey: saved.List, "revision": saved.Revision}}, err
}

var operations = map[string]operation{
	"saveApp":      {"app", runSaveApp},
	"clearApp":     {"app_clear", runClearApp},
	"toggle":       {"toggle", runToggle},
	"sr":           {"sr", runSr},
	"quotas":       {"quotas", runQuotas},
	"redeemToggle": {"redeem_toggle", runRedeemToggle},
	"saveReward":   {"reward", runSaveReward},
	"deleteReward": {"reward_delete", runDeleteReward},
	"disconnect":   {"disconnect", runDisconnect},
	"skip":         {"skip", runSkip},
	"unqueue":      {"unqueue", runUnqueue},
	"triggers":     {"triggers", runTriggers},
	"block":        {"block", runEntries(Store.Block)},
	"unblock":      {"unblock", runEntries(Store.Unblock)},
	"ban":          {"ban", runEntries(Store.Ban)},
	"unban":        {"unban", runEntries(Store.Unban)},
}

func answerRefusal(r *web.Request, svc *services.Services, status int, data map[string]any) *web.Response {
	if data["code"] == gossiprpc.SpotifyCodeInvalidClient {
		data["error"] = middleware.Translate(r, "spotify.app.invalidKeys")
	} else if message, ok := data["error"].(string); ok && message != "" {
		data["error"] = actionerrors.Translate(svc.Catalog, middleware.RequestLocale(r), message)
	}
	return forms.Fail(r, status, data)
}

func actionResult(r *web.Request, op operation, out outcome, err error) *web.Response {
	svc := services.From(r.Context())
	if err != nil {
		svc.Log.Error("songqueue action failed", zap.String("op", op.audit), zap.Error(err))
	}
	switch {
	case out.credentials != nil:
		return out.credentials.response(r, err)
	case err != nil:
		return forms.Refusal(r, rpc.ClientStatus(err), middleware.Translate(r, "serverErrors.updateRetry"))
	case out.refused != nil:
		return answerRefusal(r, svc, out.refused.status, out.refused.data)
	}
	svc.AuditImpersonation(r.Context(), session.Current(r), "spotify:"+op.audit, out.detail)
	reply := map[string]any{"ok": true}
	maps.Copy(reply, out.data)
	return forms.Ok(r, reply)
}

func action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	op, known := operations[name]
	if !known {
		return forms.UnknownAction(name)
	}
	current := session.Current(r)
	if refused := gate.GateModulePage(current, catalog.ModSongqueue); refused != nil {
		return refused
	}
	svc := services.From(r.Context())
	if current == nil {
		return answerRefusal(r, svc, http.StatusUnauthorized, map[string]any{"ok": false, "error": notSignedIn})
	}
	form, err := r.Bind[actionForm]()
	if err != nil {
		return web.Fail(err)
	}
	out, err := op.run(r.Context(), NewStore(svc, current.EffectiveID()), form)
	return actionResult(r, op, out, err)
}
