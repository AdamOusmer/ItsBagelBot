// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel-admin/handlers/analytics"
	"ItsBagelBot/web/laravel-admin/handlers/audit"
	"ItsBagelBot/web/laravel-admin/handlers/auth"
	"ItsBagelBot/web/laravel-admin/handlers/campaigns"
	"ItsBagelBot/web/laravel-admin/handlers/counters"
	"ItsBagelBot/web/laravel-admin/handlers/deploys"
	"ItsBagelBot/web/laravel-admin/handlers/events"
	"ItsBagelBot/web/laravel-admin/handlers/giveaways"
	"ItsBagelBot/web/laravel-admin/handlers/lanes"
	"ItsBagelBot/web/laravel-admin/handlers/notifications"
	"ItsBagelBot/web/laravel-admin/handlers/overview"
	"ItsBagelBot/web/laravel-admin/handlers/secrets"
	"ItsBagelBot/web/laravel-admin/handlers/settings"
	"ItsBagelBot/web/laravel-admin/handlers/shards"
	"ItsBagelBot/web/laravel-admin/handlers/staff"
	"ItsBagelBot/web/laravel-admin/handlers/system"
	"ItsBagelBot/web/laravel-admin/handlers/trials"
	"ItsBagelBot/web/laravel-admin/handlers/users"
	"ItsBagelBot/web/laravel-admin/services"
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
