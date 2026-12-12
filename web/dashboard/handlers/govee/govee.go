// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee

import (
	"context"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/govee", Show)
	r.Post("/govee", operations.Handle)
}

func blankPage() inertia.Props {
	return inertia.Props{
		"enabled": false, "keyPresent": false, "keyUnknown": false, "bindings": []services.GoveeBinding{}, "groups": []services.GoveeGroup{},
		"devices": services.GoveeDeviceList{Devices: []gossiprpc.GoveeDevice{}}, "colors": services.GoveeColorNames, "degraded": true,
	}
}

func devicesProp(store *services.GoveeStore, keyPresent bool) any {
	if !keyPresent {
		return services.GoveeDeviceList{Devices: []gossiprpc.GoveeDevice{}}
	}
	return inertia.Defer(func(ctx context.Context) (services.GoveeDeviceList, error) {
		return store.ListDevices(ctx), nil
	})
}

func Show(r *web.Request) *web.Response {
	svc, cur := services.From(r.Context()), session.Current(r)
	if res := gate.GateModulePage(cur, catalog.ModGovee); res != nil {
		return res
	}
	store := svc.GoveeStore(cur.EffectiveID())
	view, err := store.Read(r.Context())
	if err != nil {
		return inertia.Render("Govee", blankPage())
	}
	return inertia.Render("Govee", inertia.Props{
		"enabled": view.Enabled, "keyPresent": view.KeyPresent, "keyUnknown": view.KeyUnknown, "bindings": view.Bindings, "groups": view.Groups,
		"devices": devicesProp(store, view.KeyPresent || view.KeyUnknown), "colors": services.GoveeColorNames,
	})
}
