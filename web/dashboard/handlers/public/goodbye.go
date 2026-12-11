// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/session"
)

func goodbye(r *web.Request) *web.Response {
	wasDeleted := r.CookieValue(session.DeletedCookie) == "1"
	switch {
	case session.Current(r) != nil:
		return web.Redirect("/").WithStatus(http.StatusFound).WithoutCookie(session.DeletedCookie)
	case !wasDeleted:
		return web.Redirect("/login").WithStatus(http.StatusFound).WithoutCookie(session.DeletedCookie)
	}
	return inertia.Render("Public/Goodbye", inertia.Props{}).WithoutCookie(session.DeletedCookie)
}
