// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/services"
)

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return web.Redirect("/login")
		}
		days := enrollmentDays(r)
		can := permissionsOf(admin)
		props := panelProps(reads{s: s, actorID: admin.ID, days: days}, can)
		props["days"] = days
		props["botLink"] = s.Config.Origin + "/auth/bot/login"
		props["canReadAudit"] = can.audit
		props["canLinkBot"] = can.bot
		props["canNotify"] = access.Allows(admin.Role, access.NotificationsSend)
		props["canViewGiveaways"] = can.giveaways
		props["canViewTrials"] = can.trials
		return inertia.Render("Admin/Overview", props)
	}
}

type permissions struct{ audit, bot, giveaways, trials bool }

func permissionsOf(admin *access.Admin) permissions {
	return permissions{
		audit:     access.Allows(admin.Role, access.AuditRead),
		bot:       access.Allows(admin.Role, access.BotToken),
		giveaways: access.Allows(admin.Role, access.GiveawaysManage),
		trials:    access.Allows(admin.Role, access.TrialsManage),
	}
}
