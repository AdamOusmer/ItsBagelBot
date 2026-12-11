// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/admin/handlers/analytics"
	"ItsBagelBot/web/admin/handlers/audit"
	"ItsBagelBot/web/admin/handlers/auth"
	"ItsBagelBot/web/admin/handlers/campaigns"
	"ItsBagelBot/web/admin/handlers/counters"
	"ItsBagelBot/web/admin/handlers/deploys"
	"ItsBagelBot/web/admin/handlers/events"
	"ItsBagelBot/web/admin/handlers/giveaways"
	"ItsBagelBot/web/admin/handlers/lanes"
	"ItsBagelBot/web/admin/handlers/notifications"
	"ItsBagelBot/web/admin/handlers/overview"
	"ItsBagelBot/web/admin/handlers/secrets"
	"ItsBagelBot/web/admin/handlers/settings"
	"ItsBagelBot/web/admin/handlers/shards"
	"ItsBagelBot/web/admin/handlers/staff"
	"ItsBagelBot/web/admin/handlers/system"
	"ItsBagelBot/web/admin/handlers/trials"
	"ItsBagelBot/web/admin/handlers/users"
	"ItsBagelBot/web/admin/services"
)

type Feature func(r *routing.Router, s *services.Services)

var AdminFeatures = []Feature{
	overview.Register,
	analytics.Register,
	audit.Register,
	campaigns.Register,
	counters.Register,
	deploys.Register,
	events.Register,
	giveaways.Register,
	lanes.Register,
	notifications.Register,
	secrets.Register,
	settings.Register,
	shards.Register,
	staff.Register,
	trials.Register,
	users.Register,
}

var PlainFeatures = []Feature{
	auth.Register,
	system.Register,
	overview.RegisterAPI,
	audit.RegisterAPI,
	deploys.RegisterPlain,
	events.RegisterAPI,
	giveaways.RegisterAPI,
	lanes.RegisterAPI,
	shards.RegisterAPI,
	staff.RegisterAPI,
	trials.RegisterAPI,
	users.RegisterAPI,
}

var BareFeatures = []Feature{
	system.RegisterBare,
}
