// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/internal/domain/consent"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	keyValueMax = 512
	keyLabelMax = 32
)

type form struct {
	Enabled       string `json:"enabled"`
	Status        string `json:"status"`
	Label         string `json:"label"`
	Value         string `json:"value"`
	ID            string `json:"id"`
	IDs           string `json:"ids"`
	Token         string `json:"token"`
	OwnerUserID   string `json:"owner_user_id"`
	GrantID       string `json:"grant_id"`
	Commands      string `json:"commands"`
	Modules       string `json:"modules"`
	Channelpoints string `json:"channelpoints"`
	Billing       string `json:"billing"`
	SessionReplay string `json:"session_replay"`
}

func (f form) sections() []string {
	checked := map[string]string{"commands": f.Commands, "modules": f.Modules, "channelpoints": f.Channelpoints, "billing": f.Billing}
	var picked []string
	for _, section := range kit.GrantableSections {
		if checked[section] == "on" {
			picked = append(picked, section)
		}
	}
	return picked
}

type refusal struct {
	status  int
	message string
}

type ownerPolicy struct {
	anon, delegate refusal
	okFalse        bool
}

var (
	notAllowed  = refusal{http.StatusForbidden, "Not allowed."}
	notSignedIn = refusal{http.StatusUnauthorized, "Not signed in."}
	ownerOnly   = refusal{http.StatusForbidden, "Only the account owner can do that."}

	policyQuiet    = ownerPolicy{anon: notAllowed, delegate: notAllowed}
	policyAccount  = ownerPolicy{anon: notSignedIn, delegate: notAllowed}
	policyExplicit = ownerPolicy{anon: notSignedIn, delegate: ownerOnly}
	policyKeys     = ownerPolicy{anon: notSignedIn, delegate: ownerOnly, okFalse: true}
)

type call struct {
	r      *web.Request
	svc    *services.Services
	locale kit.Locale
	form   form
	s      *session.Session
}

func (c *call) text(message string) string {
	return actionerrors.Translate(c.svc.Catalog, c.locale, message)
}

func (c *call) fail(status int, message string) *web.Response {
	return forms.Fail(c.r, status, map[string]any{"error": c.text(message)})
}

func (c *call) failPolicy(policy ownerPolicy, refused refusal) *web.Response {
	data := map[string]any{"error": c.text(refused.message)}
	if policy.okFalse {
		data["ok"] = false
	}
	return forms.Fail(c.r, refused.status, data)
}

func (c *call) requireOwner(policy ownerPolicy) *web.Response {
	switch {
	case c.s == nil:
		return c.failPolicy(policy, policy.anon)
	case !session.HasOwnerAccess(c.s):
		return c.failPolicy(policy, policy.delegate)
	}
	return nil
}

type upstream struct {
	op      string
	message string
	okFalse bool
}

func (c *call) upstreamFailed(err error, failure upstream) *web.Response {
	c.svc.Log.Error("[settings] "+failure.op+" failed", zap.Error(err))
	data := map[string]any{"error": failure.message}
	if failure.okFalse {
		data["ok"] = false
	}
	return forms.Fail(c.r, http.StatusBadGateway, data)
}

func (c *call) audit(action, detail string) {
	c.svc.AuditImpersonation(c.r.Context(), c.s, action, detail)
}

func tokenLabel(token string) string {
	if len(token) <= 8 {
		return "token=redacted"
	}
	return "token=" + token[:8] + "..."
}

type handler func(c *call) *web.Response

type errorMessage string
type keyLabel string
type keyValue string
type rawNumber string

type ownerRun func(c *call) (*web.Response, error)

func ownerAction(failMessage errorMessage, run ownerRun) handler {
	return func(c *call) *web.Response {
		if refused := c.requireOwner(policyQuiet); refused != nil {
			return refused
		}
		res, err := run(c)
		if err != nil {
			return c.upstreamFailed(err, upstream{op: "owner action (" + string(failMessage) + ")", message: c.text(string(failMessage))})
		}
		return res
	}
}

var pageActions = map[string]services.Page{
	"setCommandsPage":    services.PageCommands,
	"setLeaderboardPage": services.PageLeaderboard,
	"setSongQueuePage":   services.PageSongQueue,
}

func pageScope(page services.Page) string { return string(page) + "_page" }

var actions = map[string]handler{
	"marketing":         marketing,
	"sessionReplay":     sessionReplay,
	"setfetchkey":       setFetchKey,
	"delfetchkey":       deleteFetchKey,
	"markRead":          markRead,
	"markAllRead":       markAllRead,
	"markPeeked":        markPeeked,
	"delete":            deleteAccount,
	"signOutEverywhere": signOutEverywhere,
	"create":            ownerAction("Could not create link.", createGrant),
	"updateSections":    ownerAction("Could not update link.", updateSections),
	"revoke":            ownerAction("Could not revoke link.", revokeGrant),
	"optOut":            ownerAction("Could not leave dashboard.", optOut),
	"revokeDevice":      ownerAction("Could not revoke that device.", revokeDevice),
	"revokeAllDevices":  ownerAction("Could not revoke your devices.", revokeAllDevices),
}

func init() {
	for name, page := range pageActions {
		actions[name] = pageToggle(page)
	}
}

func action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, known := actions[name]
	if !known {
		return forms.UnknownAction(name)
	}
	body, err := r.Bind[form]()
	if err != nil {
		return web.Fail(err)
	}
	c := &call{r: r, svc: services.From(r.Context()), locale: requestLocale(r), form: body, s: session.Current(r)}
	return run(c)
}

func marketingStatus(status consent.MarketingStatus) bool {
	return status == "granted" || status == "withdrawn"
}

func marketing(c *call) *web.Response {
	switch {
	case c.s == nil:
		return c.fail(http.StatusUnauthorized, "Not signed in.")
	case !session.IsSelfSignIn(c.s):
		return c.fail(http.StatusForbidden, "Not allowed.")
	case !marketingStatus(consent.MarketingStatus(c.form.Status)):
		return c.fail(http.StatusBadRequest, "Invalid input.")
	case c.form.Status == "granted" && c.svc.Config.MailingAddress == "":
		return forms.Fail(c.r, http.StatusServiceUnavailable, map[string]any{"error": c.svc.Catalog.Translate(c.locale, "marketing.optInUnavailable", nil)})
	}
	if err := c.svc.SetMarketing(c.r.Context(), c.s, services.MarketingChoice{Status: consent.MarketingStatus(c.form.Status), Locale: string(c.locale)}); err != nil {
		return c.upstreamFailed(err, upstream{op: "marketing_set", message: c.svc.Catalog.Translate(c.locale, "marketing.saveError", nil)})
	}
	return forms.Ok(c.r, map[string]any{"ok": true})
}

func sessionReplay(c *call) *web.Response {
	if !session.IsSelfSignIn(c.s) {
		return c.fail(http.StatusForbidden, "Not allowed.")
	}
	if err := c.svc.SetSessionReplay(c.r.Context(), c.s, c.form.SessionReplay == "on"); err != nil {
		return c.upstreamFailed(err, upstream{op: "session_replay_set", message: c.svc.Catalog.Translate(c.locale, "settings.sessionReplaySaveError", nil)})
	}
	return forms.Ok(c.r, map[string]any{"ok": true})
}

func (c *call) keyEntryError(label keyLabel, value keyValue) string {
	switch {
	case label == "":
		return c.text("Label is required.")
	case len(label) > keyLabelMax:
		return c.text("Label must be at most 32 characters.")
	case importer.TrimJS(string(value)) == "":
		return c.text("Key value is required.")
	case importer.UTF16Len(string(value)) > keyValueMax:
		return c.svc.Catalog.Translate(c.locale, "serverErrors.keyValueLength", map[string]string{"max": strconv.Itoa(keyValueMax)})
	}
	return ""
}

func setFetchKey(c *call) *web.Response {
	label := importer.SlugifyName(c.form.Label)
	if invalid := c.keyEntryError(keyLabel(label), keyValue(c.form.Value)); invalid != "" {
		return forms.Fail(c.r, http.StatusBadRequest, map[string]any{"ok": false, "error": invalid})
	}
	if refused := c.requireOwner(policyKeys); refused != nil {
		return refused
	}
	ctx := c.r.Context()
	failure := upstream{op: "fetchkey:set", message: c.text("Could not seal the key."), okFalse: true}
	last4, err := c.svc.FetchKeySet(ctx, c.s.UserID, label, c.form.Value)
	if err != nil {
		return c.upstreamFailed(err, failure)
	}
	fresh, err := c.svc.FetchKeyList(ctx, c.s.UserID)
	if err != nil {
		return c.upstreamFailed(err, failure)
	}
	c.audit("fetchkey:set", label)
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "fetchkeyset", "name": label, "last4": last4, "fetchKeys": fresh.Keys})
}

func deleteFetchKey(c *call) *web.Response {
	label := importer.SlugifyName(c.form.Label)
	if refused := c.requireOwner(policyKeys); refused != nil {
		return refused
	}
	ctx := c.r.Context()
	failure := upstream{op: "fetchkey:delete", message: c.text("Could not delete the key."), okFalse: true}
	if err := c.svc.FetchKeyDelete(ctx, c.s.UserID, label); err != nil {
		return c.upstreamFailed(err, failure)
	}
	fresh, err := c.svc.FetchKeyList(ctx, c.s.UserID)
	if err != nil {
		return c.upstreamFailed(err, failure)
	}
	c.audit("fetchkey:delete", label)
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "fetchkeydeleted", "name": label, "fetchKeys": fresh.Keys})
}

var radixPrefixes = map[string]int{"0x": 16, "0X": 16, "0b": 2, "0B": 2, "0o": 8, "0O": 8}

func jsNumber(raw rawNumber) (float64, error) {
	text := importer.TrimJS(string(raw))
	if len(text) > 2 {
		if base, ok := radixPrefixes[text[:2]]; ok {
			digits, err := strconv.ParseUint(text[2:], base, 64)
			return float64(digits), err
		}
	}
	if strings.ContainsAny(text, "_pP") {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(text, 64)
}

func positiveNumber(raw rawNumber) (float64, bool) {
	value, err := jsNumber(raw)
	return value, err == nil && value > 0 && value < 1e21
}

func notificationID(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

func markRead(c *call) *web.Response {
	if refused := c.requireOwner(policyExplicit); refused != nil {
		return refused
	}
	id, valid := positiveNumber(rawNumber(c.form.ID))
	if !valid {
		return c.fail(http.StatusBadRequest, "id required")
	}
	if err := c.svc.NotificationMarkRead(c.r.Context(), c.s.UserID, notificationID(id)); err != nil {
		return c.upstreamFailed(err, upstream{op: "notification:read", message: c.text("Could not update. Try again in a moment.")})
	}
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "read"})
}

func markAllRead(c *call) *web.Response {
	if refused := c.requireOwner(policyQuiet); refused != nil {
		return refused
	}
	var firstErr error
	for _, part := range strings.Split(c.form.IDs, ",") {
		id, valid := positiveNumber(rawNumber(part))
		if !valid {
			continue
		}
		if err := c.svc.NotificationMarkRead(c.r.Context(), c.s.UserID, notificationID(id)); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return c.upstreamFailed(firstErr, upstream{op: "notification:read_all", message: c.text("Could not update. Try again in a moment.")})
	}
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "all_read"})
}

func markPeeked(c *call) *web.Response {
	if refused := c.requireOwner(policyQuiet); refused != nil {
		return refused
	}
	if err := c.svc.NotificationMarkPeeked(c.r.Context(), c.s.UserID); err != nil {
		return c.upstreamFailed(err, upstream{op: "notification:peek", message: c.text("Could not update.")})
	}
	return forms.Ok(c.r, map[string]any{"ok": true, "action": "peeked"})
}
