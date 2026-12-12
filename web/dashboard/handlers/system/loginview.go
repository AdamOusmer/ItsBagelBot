// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package system

import (
	"net/url"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
)

const loginURL = "https://dashboard.itsbagelbot.com/login"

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
	"bot":       "login.noticeBot",
	"scope":     "login.noticeScope",
}

type loginView struct {
	kit.Frame
	Notice     string
	LoginHref  string
	TitleLabel string
	TitleWords []string
}

func newLoginView(r *web.Request) loginView {
	query := r.URL.Query()
	view := loginView{Frame: kit.Frame{Page: "login", HideFooter: true}, LoginHref: "/auth/login"}
	if key, ok := loginNotices[query.Get("e")]; ok {
		view.Notice = middleware.Translate(r, key)
	}
	retry := url.Values{}
	if next := query.Get("next"); next != "" {
		retry.Set("next", next)
	}
	if query.Get("reauth") == "1" {
		retry.Set("reauth", "1")
	}
	if len(retry) > 0 {
		view.LoginHref += "?" + retry.Encode()
	}
	view.TitleLabel = middleware.Translate(r, "login.title1") + " " + middleware.Translate(r, "login.title2")
	view.TitleWords = strings.Split(view.TitleLabel, " ")
	return view
}

func loginHead(r *web.Request) head.Head {
	return kit.PageHead{
		Title:       middleware.Translate(r, "login.metaTitle"),
		Description: middleware.Translate(r, "login.metaDescription"),
		URL:         loginURL,
	}.Head()
}
