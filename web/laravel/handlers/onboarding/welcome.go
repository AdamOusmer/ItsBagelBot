// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/laravel/handlers/consent"
	"ItsBagelBot/web/laravel/handlers/settings"
	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/middleware"
	"ItsBagelBot/web/laravel/platform/forms"
	"ItsBagelBot/web/laravel/platform/session"
	"ItsBagelBot/web/laravel/services"
)

var setupPresets = []catalog.FeaturePreset{catalog.PresetStartNew, catalog.PresetIntegrate, catalog.PresetQuiet}

func text(r *web.Request, key string) string {
	return services.From(r.Context()).Catalog.Translate(middleware.RequestLocale(r), key, nil)
}

func failText(r *web.Request, status int, key string) *web.Response {
	return forms.Fail(r, status, map[string]any{"error": text(r, key)})
}

func account(r *web.Request, userID string) services.AccountState {
	state, err := services.From(r.Context()).AccountState(r.Context(), userID)
	if err != nil {
		return services.AccountState{}
	}
	return state
}

func termsAccepted(r *web.Request) bool {
	current := session.Current(r)
	if current == nil {
		return false
	}
	state := account(r, current.UserID)
	return !kit.NeedsTerms(state.TermsVersion, state.Onboarded)
}

func show(r *web.Request) *web.Response {
	current := session.Current(r)
	if current == nil {
		return web.Redirect("/login?next=" + url.QueryEscape("/welcome"))
	}
	if !session.IsSelfSignIn(current) {
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	}
	state := account(r, current.UserID)
	accepted := !kit.NeedsTerms(state.TermsVersion, state.Onboarded)
	services.From(r.Context()).Count("onboarding.steps", "viewed")
	var consentProp any
	if !accepted {
		consentProp = consent.Fields(services.From(r.Context()).Config.MailingAddress, state)
	}
	return inertia.Render("Welcome", inertia.Props{
		"name": cmp.Or(current.DisplayName, current.Login), "connected": settings.ConnectedSources(r), "accepted": accepted, "consent": consentProp,
	})
}

func countConsentFailure(r *web.Request) {
	if !session.IsSelfSignIn(session.Current(r)) {
		return
	}
	dim := "save_failed"
	if consent.Incomplete(r) {
		dim = "consent_missing"
	}
	services.From(r.Context()).Count("onboarding.steps", dim)
}

func acceptTerms(r *web.Request) *web.Response {
	_, skipped, refusal := consent.SubmitTerms(r, "welcome")
	if refusal != nil {
		countConsentFailure(r)
		return refusal
	}
	data := map[string]any{"ok": true}
	if skipped != "" {
		data["marketingSkipped"] = skipped
	}
	return forms.Ok(r, data)
}

func consentMissing(r *web.Request) *web.Response {
	services.From(r.Context()).Count("onboarding.steps", "consent_missing")
	return failText(r, http.StatusBadRequest, "serverErrors.acceptAgreement")
}

func finishOnboarding(ctx context.Context, userID string) error {
	svc := services.From(ctx)
	if err := enroll(ctx, svc, userID); err != nil {
		return err
	}
	return svc.SetOnboarded(ctx, userID, true)
}

func enroll(ctx context.Context, svc *services.Services, userID string) error {
	state, err := svc.AccountState(ctx, userID)
	if err != nil || !awaitingEnrollment(state) {
		return nil
	}
	return svc.PublishEventSub(ctx, userID, true, true)
}

func awaitingEnrollment(state services.AccountState) bool {
	return state.Active && !state.Onboarded
}

func persist(r *web.Request, counted string, save func(ctx context.Context, userID string) error) *web.Response {
	svc := services.From(r.Context())
	current := session.Current(r)
	if current == nil {
		return failText(r, http.StatusUnauthorized, "serverErrors.signInToFinish")
	}
	if !session.HasOwnerAccess(current) {
		return failText(r, http.StatusForbidden, "serverErrors.ownerFinishSetup")
	}
	if err := save(r.Context(), current.UserID); err != nil {
		svc.Log.Error("onboarding save failed", zap.Error(err))
		svc.Count("onboarding.steps", "save_failed")
		return failText(r, http.StatusBadGateway, "onboarding.saveError")
	}
	svc.Count("onboarding.preset", counted)
	return nil
}

func chosenPreset(r *web.Request) (catalog.FeaturePreset, bool) {
	form, _ := r.Bind[struct {
		Preset string `json:"preset"`
	}]()
	preset := catalog.FeaturePreset(form.Preset)
	return preset, slices.Contains(setupPresets, preset)
}

func done(r *web.Request) *web.Response {
	if !termsAccepted(r) {
		return consentMissing(r)
	}
	preset, ok := chosenPreset(r)
	if !ok {
		return failText(r, http.StatusBadRequest, "serverErrors.chooseSetup")
	}
	svc := services.From(r.Context())
	failed := persist(r, string(preset), func(ctx context.Context, userID string) error {
		if _, err := svc.ApplyFeaturePreset(ctx, userID, preset); err != nil {
			return err
		}
		return finishOnboarding(ctx, userID)
	})
	if failed != nil {
		return failed
	}
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func finishImport(r *web.Request) *web.Response {
	if !termsAccepted(r) {
		return consentMissing(r)
	}
	if failed := persist(r, string(catalog.PresetImport), finishOnboarding); failed != nil {
		return failed
	}
	return forms.Ok(r, map[string]any{"ok": true})
}

func action(r *web.Request) *web.Response {
	switch name := forms.ActionName(r); name {
	case "consent":
		return acceptTerms(r)
	case "done":
		return done(r)
	case "finishImport":
		return finishImport(r)
	default:
		return forms.UnknownAction(name)
	}
}
