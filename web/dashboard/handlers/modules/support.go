// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"net/http"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/middleware"
	actionerr "ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/services"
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
