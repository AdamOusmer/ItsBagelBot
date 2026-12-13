// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package errorpage

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

const notFoundPath = "/not-found"

func sameSiteBack(r *web.Request) string {
	back, err := url.Parse(r.Header.Get("Referer"))
	if err != nil || !sameSitePage(r, back) {
		return "/"
	}
	return back.RequestURI()
}

func sameSitePage(r *web.Request, back *url.URL) bool {
	return back.Host == r.Host && back.Path != ""
}

func browserVisit(r *web.Request, res *web.Response) bool {
	return r.Method == http.MethodGet && strings.Contains(res.Header.Get("Content-Type"), "text/html")
}

// Errors raised before the Inertia middleware would otherwise show the framework page.
func Respond(r *web.Request, res *web.Response, err error) *web.Response {
	switch {
	case r.ExpectsJSON():
		return nil
	case errors.Is(err, middleware.ErrCSRFTokenMismatch):
		return inertia.Location(sameSiteBack(r))
	case res.Status == http.StatusMethodNotAllowed && browserVisit(r, res):
		return inertia.Location(notFoundPath)
	}
	return nil
}
