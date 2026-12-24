// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package system

import (
	"net/url"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const loginURL = i18n.DashboardURL + "/login"

var loginNotices = map[string]string{
	"signedout": "login.noticeSignedout",
	"revoked":   "login.noticeRevoked",
	"banned":    "login.noticeBanned",
	"link":      "login.noticeLink",
	"retry":     "login.noticeRetry",
	"imp":       "login.noticeImpersonation",
	"declined":  "login.noticeDeclined",
	"state":     "login.noticeState",
	"oauth":     "login.noticeOauth",
	"scope":     "login.noticeScope",
}

type loginView struct {
	kit.Frame
	Notice     string
	LoginHref  string
	ManageHref string
}

func newLoginView(r *web.Request) loginView {
	query := r.URL.Query()
	view := loginView{Frame: kit.Frame{Page: "login", HideFooter: true}, LoginHref: "/auth/login"}
	if key, ok := loginNotices[query.Get("e")]; ok {
		view.Notice = middleware.Translate(r, key)
	}
	if query.Get("e") == "banned" {
		view.ManageHref = services.From(r.Context()).Config.TebexCancelURL
	}
	if next := query.Get("next"); next != "" {
		view.LoginHref += "?next=" + url.QueryEscape(next)
	}
	return view
}

func loginHead(r *web.Request) head.Head {
	return kit.PageHead{
		Title:       middleware.Translate(r, "login.metaTitle"),
		Description: middleware.Translate(r, "login.metaDescription"),
		URL:         loginURL,
	}.Head()
}
