// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package consent

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"github.com/google/uuid"

	domain "ItsBagelBot/internal/domain/consent"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var requestID = regexp.MustCompile(`(?i)^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$`)

const (
	screenTerms   = "terms"
	screenEmails  = "emails"
	screenImprove = "improve"
)

func returnTo(r *web.Request) string {
	next := kit.SafeReturnPath(r.URL.Query().Get("next"))
	if next == "" {
		return "/"
	}
	path, _, _ := strings.Cut(strings.SplitN(next, "#", 2)[0], "?")
	if strings.TrimSuffix(path, "/") == "/consent" {
		return "/"
	}
	return next
}

func consentPath(next string) string {
	return "/consent?next=" + url.QueryEscape(next)
}

func loginPath(next string) string {
	return "/login?next=" + url.QueryEscape(consentPath(next))
}

func Fields() map[string]any {
	return map[string]any{"requestId": uuid.NewString()}
}

func pendingScreen(svc *services.Services, account services.AccountState, current *session.Session) string {
	switch {
	case gate.NeedsTerms(account):
		return screenTerms
	case gate.NeedsMarketingChoice(svc, account, current):
		return screenEmails
	case gate.NeedsReplayChoice(account, current):
		return screenImprove
	}
	return ""
}

func screenProps(svc *services.Services, screen, next string) inertia.Props {
	props := inertia.Props{"screen": screen, "next": next, "consent": nil, "mailingAddress": ""}
	switch screen {
	case screenTerms:
		props["consent"] = Fields()
	case screenEmails:
		props["mailingAddress"] = svc.Config.MailingAddress
	}
	return props
}

func Show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	current := session.Current(r)
	next := returnTo(r)
	if current == nil {
		return web.Redirect(loginPath(next))
	}
	if current.Impersonating() {
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	}
	account, _ := svc.AccountState(r.Context(), current.UserID)
	screen := pendingScreen(svc, account, current)
	if screen == "" {
		return web.Redirect(next).WithStatus(http.StatusSeeOther)
	}
	return inertia.Render("Consent", screenProps(svc, screen, next))
}

type submission struct {
	Consent      string `json:"consent"`
	TermsVersion string `json:"terms_version"`
	RequestID    string `json:"request_id"`
	Answer       string `json:"answer"`
	Locale       string `json:"locale"`
}

func mayAccept(s *session.Session, source string) bool {
	if source == "welcome" {
		return session.IsSelfSignIn(s)
	}
	return !s.Impersonating()
}

func (s submission) stale() bool {
	return s.TermsVersion != kit.TermsVersion || !requestID.MatchString(s.RequestID)
}

func Incomplete(r *web.Request) bool {
	form, _ := r.Bind[submission]()
	return form.Consent != "yes" || form.stale()
}

func saveFailed(r *web.Request, op string, locale kit.Locale, err error) *web.Response {
	svc := services.From(r.Context())
	svc.Log.Error("consent write failed", zap.String("op", op), zap.Error(err))
	return forms.Fail(r, http.StatusBadGateway, map[string]any{"error": svc.Catalog.Translate(locale, "consent.saveError", nil)})
}

func SubmitTerms(r *web.Request, source string) *web.Response {
	svc := services.From(r.Context())
	locale := middleware.RequestLocale(r)
	text := func(key string) string { return svc.Catalog.Translate(locale, key, nil) }
	say := func(status int, message string) *web.Response {
		return forms.Fail(r, status, map[string]any{"error": actionerrors.Translate(svc.Catalog, locale, message)})
	}
	current := session.Current(r)
	if current == nil {
		return say(http.StatusUnauthorized, "Not signed in.")
	}
	if !mayAccept(current, source) {
		return say(http.StatusForbidden, "Not allowed.")
	}
	form, _ := r.Bind[submission]()
	switch {
	case form.Consent != "yes":
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"error": text("onboarding.consentHint")})
	case form.stale():
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"error": text("consent.reload")})
	}
	chosen := locale
	if kit.IsLocale(form.Locale) {
		chosen = kit.Locale(form.Locale)
	}
	if op, err := persist(r, termsWrite{current: current, form: form, source: source, locale: chosen}); err != nil {
		return saveFailed(r, op, chosen, err)
	}
	return nil
}

type termsWrite struct {
	current *session.Session
	form    submission
	source  string
	locale  kit.Locale
}

func onboard(ctx context.Context, svc *services.Services, userID string, account services.AccountState) (string, error) {
	if account.Active {
		if err := svc.PublishEventSub(ctx, userID, true, true); err != nil {
			return "eventsub publish", err
		}
	}
	return "onboarded_set", svc.SetOnboarded(ctx, userID, true)
}

func persist(r *web.Request, w termsWrite) (string, error) {
	ctx := r.Context()
	svc := services.From(ctx)
	account, err := svc.AccountState(ctx, w.current.UserID)
	if err != nil {
		return "state_get", err
	}
	choice := services.TermsChoice{Source: w.source, Locale: w.locale, RequestID: w.form.RequestID}
	if err := svc.SetTermsConsent(ctx, w.current, choice); err != nil {
		return "consent_set", err
	}
	if w.source != "welcome" && account.Onboarded {
		return "", nil
	}
	return onboard(ctx, svc, w.current.UserID, account)
}

type answerWrite func(ctx context.Context, svc *services.Services, current *session.Session, yes bool) error

func answer(r *web.Request, op string, write answerWrite) (bool, *web.Response) {
	svc := services.From(r.Context())
	locale := middleware.RequestLocale(r)
	current := session.Current(r)
	account, _ := svc.AccountState(r.Context(), userIDOf(current))
	if gate.NeedsTerms(account) {
		return false, forms.Fail(r, http.StatusBadRequest, map[string]any{"error": svc.Catalog.Translate(locale, "onboarding.consentHint", nil)})
	}
	if !session.IsSelfSignIn(current) {
		return false, forms.Fail(r, http.StatusForbidden, map[string]any{"error": actionerrors.Translate(svc.Catalog, locale, "Not allowed.")})
	}
	form, _ := r.Bind[submission]()
	yes := form.Answer == "yes"
	if err := write(r.Context(), svc, current, yes); err != nil {
		return false, saveFailed(r, op, locale, err)
	}
	return yes, nil
}

func userIDOf(current *session.Session) string {
	if current == nil {
		return ""
	}
	return current.UserID
}

func SubmitReplay(r *web.Request) (bool, *web.Response) {
	return answer(r, "session_replay_set", func(ctx context.Context, svc *services.Services, current *session.Session, yes bool) error {
		return svc.SetSessionReplay(ctx, current, yes)
	})
}

func marketingStatus(yes bool) domain.MarketingStatus {
	if yes {
		return domain.Granted
	}
	return domain.Withdrawn
}

func SubmitMarketing(r *web.Request, source domain.Source) (bool, *web.Response) {
	locale := middleware.RequestLocale(r)
	return answer(r, "marketing_set", func(ctx context.Context, svc *services.Services, current *session.Session, yes bool) error {
		account, _ := svc.AccountState(ctx, current.UserID)
		if !gate.NeedsMarketingChoice(svc, account, current) {
			return nil
		}
		return svc.SetMarketing(ctx, current, services.MarketingChoice{Status: marketingStatus(yes), Source: source, Locale: string(locale)})
	})
}

func continueFrom(r *web.Request) *web.Response {
	return web.Redirect(consentPath(returnTo(r))).WithStatus(http.StatusSeeOther)
}

func Submit(r *web.Request) *web.Response {
	var refusal *web.Response
	switch name := forms.ActionName(r); name {
	case "terms":
		refusal = SubmitTerms(r, "consent")
	case "marketing":
		_, refusal = SubmitMarketing(r, domain.Consent)
	case "replay":
		_, refusal = SubmitReplay(r)
	default:
		return forms.UnknownAction(name)
	}
	if refusal != nil {
		return refusal
	}
	return continueFrom(r)
}
