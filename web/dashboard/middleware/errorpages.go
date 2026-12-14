// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/errorpage"
)

const (
	notFoundPath = "/not-found"
	errorPath    = "/error"
)

var (
	shownStatuses = []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable}

	publicRouteURIs = []string{
		"/powered/{path...}", "/login", "/stats", "/stats/data", "/stats/boards", "/user/{channel}", "/{user}",
		"/queue/{user}", "/queue/{user}/data", "/sr/{user}", "/sr/{user}/data",
	}
)

func isErrorStatus(status int) bool {
	return status >= http.StatusInternalServerError || slices.Contains(shownStatuses, status)
}

func withLang(path string, r *web.Request) string {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		return path
	}
	joiner := "?"
	if strings.Contains(path, "?") {
		joiner = "&"
	}
	return path + joiner + "lang=" + url.QueryEscape(lang)
}

func ownsErrors(r *web.Request) bool {
	if r.URL.Path == notFoundPath || r.URL.Path == errorPath {
		return false
	}
	return kit.SeoHostOf(r.Hostname()) == kit.SeoDashboard && !slices.Contains(publicRouteURIs, r.Route().URI)
}

func fullPageLoad(r *web.Request, res *web.Response) bool {
	return r.Method == http.MethodGet && r.Header.Get("X-Inertia") == "" && strings.Contains(res.Header.Get("Content-Type"), "text/html")
}

func errorTarget(r *web.Request, status int) string {
	if status == http.StatusNotFound {
		return withLang(notFoundPath, r)
	}
	if isErrorStatus(status) {
		return withLang(errorPath+"?code="+strconv.Itoa(status), r)
	}
	return ""
}

func errorRedirect(r *web.Request, res *web.Response) *web.Response {
	if !ownsErrors(r) || !fullPageLoad(r, res) {
		return nil
	}
	if target := errorTarget(r, res.Status); target != "" {
		return web.Redirect(target).WithStatus(http.StatusSeeOther)
	}
	return nil
}

func ErrorPages() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		if redirect := errorRedirect(r, res); redirect != nil {
			return redirect
		}
		return res
	})
}

func RespondToError(r *web.Request, res *web.Response, err error) *web.Response {
	if reload := errorpage.Respond(r, res, err); reload != nil {
		return reload
	}
	return errorRedirect(r, res)
}
