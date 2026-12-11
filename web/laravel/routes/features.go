// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/laravel/handlers/automations"
	"ItsBagelBot/web/laravel/handlers/billing"
	"ItsBagelBot/web/laravel/handlers/channelpoints"
	"ItsBagelBot/web/laravel/handlers/commands"
	"ItsBagelBot/web/laravel/handlers/counters"
	"ItsBagelBot/web/laravel/handlers/govee"
	"ItsBagelBot/web/laravel/handlers/loyalty"
	"ItsBagelBot/web/laravel/handlers/modules"
	"ItsBagelBot/web/laravel/handlers/onboarding"
	"ItsBagelBot/web/laravel/handlers/overlays"
	"ItsBagelBot/web/laravel/handlers/overview"
	"ItsBagelBot/web/laravel/handlers/public"
	"ItsBagelBot/web/laravel/handlers/settings"
	"ItsBagelBot/web/laravel/handlers/songqueue"
	"ItsBagelBot/web/laravel/handlers/voice"
	"ItsBagelBot/web/laravel/services"
)

type Feature func(r *routing.Router, s *services.Services)

var AppFeatures = []Feature{
	overview.Register,
	commands.Register,
	automations.Register,
	counters.Register,
	loyalty.Register,
	channelpoints.Register,
	songqueue.RegisterApp,
	voice.Register,
	overlays.Register,
	modules.Register,
	govee.Register,
	billing.Register,
	settings.Register,
}

var APIFeatures = []Feature{
	overview.RegisterAPI,
	counters.RegisterAPI,
	loyalty.RegisterAPI,
	songqueue.RegisterAPI,
	overlays.RegisterAPI,
	billing.RegisterAPI,
	settings.RegisterAPI,
}

var PublicFeatures = []Feature{
	overview.RegisterLive,
	songqueue.RegisterPublic,
	onboarding.Register,
	settings.RegisterPublic,
	public.RegisterPages,
}

var EdgeFeatures = []Feature{
	songqueue.RegisterEdge,
	public.RegisterEdge,
}

var BareFeatures = []Feature{
	onboarding.RegisterBare,
	public.RegisterBare,
}
