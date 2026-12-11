// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"net/http"

	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/middleware"
	actionerr "ItsBagelBot/web/laravel/platform/actionerrors"
	"ItsBagelBot/web/laravel/platform/forms"
	"ItsBagelBot/web/laravel/services"
)

func text(r *web.Request, svc *services.Services, message string) string {
	return actionerr.Translate(svc.Catalog, middleware.RequestLocale(r), message)
}

func refuse(r *web.Request, svc *services.Services, status int, message string) *web.Response {
	return forms.Refusal(r, status, text(r, svc, message))
}

func notSignedIn(r *web.Request, svc *services.Services) *web.Response {
	return refuse(r, svc, http.StatusUnauthorized, "Not signed in.")
}
