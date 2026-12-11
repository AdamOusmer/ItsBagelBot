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

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/middleware"
	"ItsBagelBot/web/laravel/platform/actionerrors"
	"ItsBagelBot/web/laravel/platform/forms"
	"ItsBagelBot/web/laravel/platform/session"
	"ItsBagelBot/web/laravel/services"
)

var requestID = regexp.MustCompile(`(?i)^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$`)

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

func loginPath(next string) string {
	return "/login?next=" + url.QueryEscape("/consent?next="+url.QueryEscape(next))
}

func skippedReason(r *web.Request) string {
	if skipped := r.URL.Query().Get("skipped"); skipped == "no_email" || skipped == "unavailable" {
		return skipped
	}
	return ""
}

func Fields(address string, account services.AccountState) map[string]any {
	subscribed := account.MarketingStatus == "granted"
	offersOptIn := address != "" && !subscribed
	return map[string]any{
		"requestId": uuid.NewString(), "mailingAddress": address, "subscribed": subscribed,
		"marketingDefault": offersOptIn && account.MarketingStatus == "none",
	}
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
	skipped := skippedReason(r)
	account, err := svc.AccountState(r.Context(), current.UserID)
	if skipped != "" {
		if fresh, freshErr := svc.FreshAccountState(r.Context(), current.UserID); freshErr == nil {
			account, err = fresh, nil
		}
	}
	pending := err != nil || kit.NeedsTerms(account.TermsVersion, account.Onboarded)
	switch {
	case pending:
		return inertia.Render("Consent", inertia.Props{"consent": Fields(svc.Config.MailingAddress, account), "notice": nil})
	case skipped == "":
		return web.Redirect(next).WithStatus(http.StatusSeeOther)
	}
	return inertia.Render("Consent", inertia.Props{"consent": nil, "notice": map[string]string{"skipped": skipped, "next": next}})
}

type submission struct {
	Consent      string `json:"consent"`
	TermsVersion string `json:"terms_version"`
	RequestID    string `json:"request_id"`
	Marketing    string `json:"marketing"`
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

func SubmitTerms(r *web.Request, source string) (userID, marketingSkipped string, refusal *web.Response) {
	svc := services.From(r.Context())
	locale := middleware.RequestLocale(r)
	text := func(key string) string { return svc.Catalog.Translate(locale, key, nil) }
	say := func(status int, message string) *web.Response {
		return forms.Fail(r, status, map[string]any{"error": actionerrors.Translate(svc.Catalog, locale, message)})
	}
	current := session.Current(r)
	if current == nil {
		return "", "", say(http.StatusUnauthorized, "Not signed in.")
	}
	if !mayAccept(current, source) {
		return "", "", say(http.StatusForbidden, "Not allowed.")
	}
	form, _ := r.Bind[submission]()
	switch {
	case form.Consent != "yes":
		return "", "", forms.Fail(r, http.StatusBadRequest, map[string]any{"error": text("onboarding.consentHint")})
	case form.stale():
		return "", "", forms.Fail(r, http.StatusBadRequest, map[string]any{"error": text("consent.reload")})
	}
	chosen := locale
	if kit.IsLocale(form.Locale) {
		chosen = kit.Locale(form.Locale)
	}
	skipped, err := persist(r, termsWrite{current: current, form: form, source: source, locale: chosen})
	if err != nil {
		svc.Log.Error("consent write failed", zap.Error(err))
		return "", "", forms.Fail(r, http.StatusBadGateway, map[string]any{"error": svc.Catalog.Translate(chosen, "consent.saveError", nil)})
	}
	return current.UserID, skipped, nil
}

type termsWrite struct {
	current *session.Session
	form    submission
	source  string
	locale  kit.Locale
}

func marketingOptIn(svc *services.Services, account services.AccountState, form submission) bool {
	return svc.Config.MailingAddress != "" && account.MarketingStatus != "granted" && form.Marketing == "yes"
}

func onboard(ctx context.Context, svc *services.Services, userID string, account services.AccountState) error {
	if account.Active {
		if err := svc.PublishEventSub(ctx, userID, true, true); err != nil {
			return err
		}
	}
	return svc.SetOnboarded(ctx, userID, true)
}

func persist(r *web.Request, w termsWrite) (string, error) {
	ctx := r.Context()
	svc := services.From(ctx)
	account, err := svc.AccountState(ctx, w.current.UserID)
	if err != nil {
		return "", err
	}
	choice := services.TermsChoice{Source: w.source, Marketing: marketingOptIn(svc, account, w.form), Locale: w.locale, RequestID: w.form.RequestID}
	skipped, err := svc.SetTermsConsent(ctx, w.current, choice)
	if err != nil {
		return "", err
	}
	if w.source != "welcome" && account.Onboarded {
		return skipped, nil
	}
	return skipped, onboard(ctx, svc, w.current.UserID, account)
}

func Submit(r *web.Request) *web.Response {
	_, skipped, refusal := SubmitTerms(r, "consent")
	if refusal != nil {
		return refusal
	}
	next := returnTo(r)
	if skipped != "" {
		query := url.Values{"skipped": {skipped}, "next": {next}}
		return web.Redirect("/consent?" + query.Encode()).WithStatus(http.StatusSeeOther)
	}
	return web.Redirect(next).WithStatus(http.StatusSeeOther)
}
