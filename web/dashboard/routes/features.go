// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"go.laravel.com/routing"

	"ItsBagelBot/web/dashboard/handlers/automations"
	"ItsBagelBot/web/dashboard/handlers/billing"
	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/handlers/counters"
	"ItsBagelBot/web/dashboard/handlers/govee"
	"ItsBagelBot/web/dashboard/handlers/loyalty"
	"ItsBagelBot/web/dashboard/handlers/modules"
	"ItsBagelBot/web/dashboard/handlers/onboarding"
	"ItsBagelBot/web/dashboard/handlers/overlaypage"
	"ItsBagelBot/web/dashboard/handlers/overlays"
	"ItsBagelBot/web/dashboard/handlers/overview"
	"ItsBagelBot/web/dashboard/handlers/playqueue"
	"ItsBagelBot/web/dashboard/handlers/public"
	"ItsBagelBot/web/dashboard/handlers/settings"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/handlers/voice"
	"ItsBagelBot/web/dashboard/services"
)

type Feature func(r *routing.Router, s *services.Services)

var appFeatures = []Feature{
	overview.Register,
	commands.Register,
	automations.Register,
	counters.Register,
	loyalty.Register,
	playqueue.Register,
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
	playqueue.RegisterAPI,
	songqueue.RegisterAPI,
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
	overlaypage.Register,
	onboarding.RegisterBare,
	public.RegisterBare,
}
