// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/consent"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	unsubscribePage  = "Public/Unsubscribe"
	oneClickValue    = "One-Click"
	oneClickMaxBytes = 1024
	formEncoding     = "application/x-www-form-urlencoded"
	keySaveError     = "emailPrefs.saveError"
	keyInvalidLink   = "emailPrefs.invalid"
)

type unsubscribeForm struct {
	Status   string `json:"status"`
	OneClick string `json:"List-Unsubscribe"`
}

func linkInvalid(err error) bool {
	code := rpc.CodeOf(err)
	return code == rpc.CodeInvalid || code == rpc.CodeNotFound
}

func linkView(r *web.Request, token string) map[string]any {
	link, err := services.From(r.Context()).MarketingLink(r.Context(), token)
	switch {
	case err == nil:
		return map[string]any{"state": "ready", "status": link.Status, "maskedEmail": link.MaskedEmail}
	case linkInvalid(err):
		return map[string]any{"state": "invalid"}
	}
	return map[string]any{"state": "unavailable"}
}

func unsubscribeShow(r *web.Request) *web.Response {
	view := linkView(r, r.PathValue("token"))
	inertia.EncryptHistory(r, false)
	return inertia.Render(unsubscribePage, inertia.Props{"view": view}).
		WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}

func prefersHTML(r *web.Request) bool {
	return r.Header.Get("X-Inertia") != "" || strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
}

func formEncoded(r *web.Request) bool {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return mediaType == formEncoding
}

func unsubscribeSubmit(r *web.Request) *web.Response {
	if r.URL.RawQuery != "" && !middleware.SameOrigin(r) {
		return plain(http.StatusForbidden, "Cross-site form submissions are forbidden")
	}
	if prefersHTML(r) {
		return unsubscribeAction(r)
	}
	return unsubscribeOneClick(r)
}

func choiceSource(r *web.Request, form unsubscribeForm) (consent.Source, bool) {
	if form.OneClick == oneClickValue {
		return consent.OneClick, true
	}
	return consent.PreferencePage, form.Status == string(consent.Withdrawn)
}

func unsubscribeAction(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	locale := middleware.RequestLocale(r)
	refuse := func(status int, key string) *web.Response {
		return forms.Fail(r, status, map[string]any{"error": svc.Catalog.Translate(locale, key, nil)})
	}
	form, _ := r.Bind[unsubscribeForm]()
	source, ok := choiceSource(r, form)
	if !ok {
		return refuse(http.StatusBadRequest, keySaveError)
	}
	if source == consent.PreferencePage && !middleware.SameOrigin(r) {
		return refuse(http.StatusForbidden, keySaveError)
	}
	if err := svc.WithdrawMarketing(r.Context(), r.PathValue("token"), source); err != nil {
		if linkInvalid(err) {
			return refuse(http.StatusNotFound, keyInvalidLink)
		}
		return refuse(http.StatusBadGateway, keySaveError)
	}
	return forms.Ok(r, map[string]any{"ok": true})
}

func plain(status int, body string) *web.Response {
	return web.Text(body).WithStatus(status).WithHeader("Content-Type", textType).WithHeader("Cache-Control", "no-store")
}

func oneClickRequest(r *web.Request) bool {
	if !formEncoded(r) || r.ContentLength > oneClickMaxBytes {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, oneClickMaxBytes+1))
	if err != nil || len(body) > oneClickMaxBytes {
		return false
	}
	form, _ := url.ParseQuery(string(body))
	return form.Get("List-Unsubscribe") == oneClickValue
}

func unsubscribeOneClick(r *web.Request) *web.Response {
	if !oneClickRequest(r) {
		return plain(http.StatusBadRequest, "Bad request")
	}
	if err := services.From(r.Context()).WithdrawMarketing(r.Context(), r.PathValue("token"), consent.OneClick); err != nil {
		if linkInvalid(err) {
			return plain(http.StatusNotFound, "Not found")
		}
		return plain(http.StatusServiceUnavailable, "Unavailable")
	}
	return plain(http.StatusOK, "Unsubscribed")
}
