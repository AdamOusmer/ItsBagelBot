// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/oauth"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	invalidRequest     = "Invalid request."
	invalidReward      = "Invalid reward."
	notSignedIn        = "Not signed in."
	updateRetry        = "Could not update. Try again in a moment."
	appCredentialsText = "That does not look like a Client ID and Client Secret. Copy both again from your app's Settings page in the Spotify Developer Dashboard, with no spaces."
)

var (
	connectErrors   = []string{"state", "oauth", "notoken", "noapp", "unconfigured", "store", "declined"}
	connectWarnings = []string{"owner_premium", "not_registered"}
)

func RegisterApp(r *routing.Router, _ *services.Services) {
	r.Get("/songqueue", show)
	r.Post("/songqueue", action)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/songqueue/queue", queue)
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

func docEmpty(doc pkgvalkey.SongQueueDoc) bool {
	return doc.Current == nil && len(doc.Up) == 0
}

func queueView(ctx context.Context, svc *services.Services, userID string, connected bool) QueueView {
	doc := svc.SongqueueDoc(ctx, userID)
	if !connected || docEmpty(doc) {
		return ShapeQueue(doc, nil, time.Now().UnixMilli())
	}
	return ShapeQueue(doc, svc.SpotifyPlayerQueue(ctx, userID), time.Now().UnixMilli())
}

func queryChoice(r *web.Request, key string, allowed []string) string {
	if value := r.URL.Query().Get(key); slices.Contains(allowed, value) {
		return value
	}
	return ""
}

func pageProps(r *web.Request, svc *services.Services, userID string) (inertia.Props, error) {
	ctx := r.Context()
	store := NewStore(svc, userID)
	view, err := store.Read(ctx)
	if err != nil {
		return nil, err
	}
	grant, app := store.Grant(ctx), store.App(ctx)
	redirectURI := svc.Config.SpotifyRedirectURI
	errorSlug := queryChoice(r, "e", connectErrors)
	if errorSlug == "" && redirectURI == "" {
		errorSlug = "unconfigured"
	}
	scopeGap := []string{}
	if grant.Connected {
		scopeGap = missingScopes(svc.Config.SpotifyScopes, grant.Scopes)
	}
	props := viewProps(view)
	props["queue"] = queueView(ctx, svc, userID, grant.Connected)
	props["connected"] = grant.Connected
	props["grantUnknown"] = grant.Unknown
	props["canReconnectTwitch"] = session.IsSelfSignIn(session.Current(r))
	props["scopeGap"] = scopeGap
	props["needsReconnect"] = grant.Connected && grant.NeedsReconnect
	props["app"] = app
	props["redirectUri"] = redirectURI
	props["justConnected"] = r.URL.Query().Get("connected") == "1"
	props["errorSlug"] = errorSlug
	props["connectWarning"] = queryChoice(r, "w", connectWarnings)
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
		"enabled": view.Enabled, "sr": view.Sr, "redeem": view.Redeem, "quotas": view.Quotas,
		"maxDepth": view.MaxDepth, "disabledTriggers": view.DisabledTriggers,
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
	props["connectWarning"] = queryChoice(r, "w", connectWarnings)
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
	detail  string
	invalid bool
	refused *refusal
}

type operation struct {
	audit   string
	invalid string
	run     func(ctx context.Context, store Store, form actionForm) (outcome, error)
}

var credentialShape = regexp.MustCompile(`^[A-Za-z0-9]{16,128}$`)

var invalidInput = outcome{invalid: true}

func settle(result Result, detail string) outcome {
	if result.OK {
		return outcome{detail: detail}
	}
	return outcome{refused: resultRefusal(result)}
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

func runSaveApp(ctx context.Context, store Store, form actionForm) (outcome, error) {
	clientID, clientSecret := importer.TrimJS(form.ClientID), importer.TrimJS(form.ClientSecret)
	if !credentialShape.MatchString(clientID) || !credentialShape.MatchString(clientSecret) {
		return invalidInput, nil
	}
	accepted, err := oauth.CheckSpotifyApp(ctx, clientID, clientSecret)
	if err != nil {
		return outcome{}, err
	}
	if !accepted {
		return settle(Result{Code: "invalid_client"}, ""), nil
	}
	result, err := store.SaveApp(ctx, clientID, clientSecret)
	return settle(result, clientID), err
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
	sr := SrConfig{Enabled: switchOn(form.SrEnabled), Perm: oneOf(srPerms, "everyone", form.Perm), AllowOffline: switchOn(form.SrAllowOffline)}
	result, err := store.SaveSr(ctx, sr)
	return settle(result, strconv.FormatBool(sr.Enabled)+"/"+sr.Perm+"/off="+strconv.FormatBool(sr.AllowOffline)), err
}

func runQuotas(ctx context.Context, store Store, form actionForm) (outcome, error) {
	quotas := Quotas{Everyone: positiveCount(form.QuotaEveryone), Sub: positiveCount(form.QuotaSub), VIP: positiveCount(form.QuotaVIP), Mod: positiveCount(form.QuotaMod)}
	depth := positiveCount(form.MaxDepth)
	result, err := store.SaveLimits(ctx, quotas, depth)
	return settle(result, quotaDetail(quotas, depth)), err
}

func runRedeemToggle(ctx context.Context, store Store, form actionForm) (outcome, error) {
	enabled, offline := switchOn(form.RedeemEnabled), switchOn(form.RedeemOffline)
	result, err := store.SetRedeemPath(ctx, enabled, offline)
	return settle(result, strconv.FormatBool(enabled)+"/off="+strconv.FormatBool(offline)), err
}

func runSaveReward(ctx context.Context, store Store, form actionForm) (outcome, error) {
	draft, message := channelpoints.ParseRewardCore(form.rewardField)
	if message != "" {
		return outcome{refused: &refusal{http.StatusBadRequest, map[string]any{"ok": false, "error": message}}}, nil
	}
	result, err := store.SaveReward(ctx, draft)
	return settle(result, draft.Title), err
}

func runDeleteReward(ctx context.Context, store Store, _ actionForm) (outcome, error) {
	result, err := store.DeleteReward(ctx)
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

func runTriggers(ctx context.Context, store Store, form actionForm) (outcome, error) {
	result, err := store.SaveDisabledTriggers(ctx, form.DisabledTriggers)
	detail := form.DisabledTriggers
	if detail == "" {
		detail = "all-on"
	}
	return settle(result, detail), err
}

var operations = map[string]operation{
	"saveApp":      {"app", appCredentialsText, runSaveApp},
	"clearApp":     {"app_clear", invalidRequest, runClearApp},
	"toggle":       {"toggle", invalidRequest, runToggle},
	"sr":           {"sr", invalidRequest, runSr},
	"quotas":       {"quotas", invalidRequest, runQuotas},
	"redeemToggle": {"redeem_toggle", invalidRequest, runRedeemToggle},
	"saveReward":   {"reward", invalidReward, runSaveReward},
	"deleteReward": {"reward_delete", invalidRequest, runDeleteReward},
	"disconnect":   {"disconnect", invalidRequest, runDisconnect},
	"skip":         {"skip", invalidRequest, runSkip},
	"triggers":     {"triggers", invalidRequest, runTriggers},
}

func answerRefusal(r *web.Request, svc *services.Services, status int, data map[string]any) *web.Response {
	if message, ok := data["error"].(string); ok && message != "" {
		data["error"] = actionerrors.Translate(svc.Catalog, middleware.RequestLocale(r), message)
	}
	return forms.Fail(r, status, data)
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
	if err != nil {
		svc.Log.Error("songqueue action failed", zap.String("op", op.audit), zap.Error(err))
		return answerRefusal(r, svc, rpc.ClientStatus(err), map[string]any{"ok": false, "error": updateRetry})
	}
	switch {
	case out.invalid:
		return answerRefusal(r, svc, http.StatusBadRequest, map[string]any{"ok": false, "error": op.invalid})
	case out.refused != nil:
		return answerRefusal(r, svc, out.refused.status, out.refused.data)
	}
	svc.AuditImpersonation(r.Context(), current, "spotify:"+op.audit, out.detail)
	return forms.Ok(r, map[string]any{"ok": true})
}
