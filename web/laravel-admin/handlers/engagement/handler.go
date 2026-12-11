// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engagement

import (
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
)

type Action struct {
	Key    access.Key
	Run    func(*web.Request, *access.Admin) *web.Response
	Refuse func(*web.Request) *web.Response
}

func Dispatch(r *web.Request, table map[string]Action) *web.Response {
	name := forms.ActionName(r)
	action, known := table[name]
	if !known {
		return forms.UnknownAction(name)
	}
	admin := access.RequireRole(r, action.Key)
	if admin == nil && action.Refuse != nil {
		return action.Refuse(r)
	}
	if admin == nil {
		return actions.Forbidden(r)
	}
	return action.Run(r, admin)
}

func Page(r *web.Request, key access.Key, render func(*access.Admin) *web.Response) *web.Response {
	admin := access.RequireAdmin(r)
	if admin == nil {
		return web.Redirect("/login")
	}
	if !access.Allows(admin.Role, key) {
		return web.Redirect("/")
	}
	return render(admin)
}
