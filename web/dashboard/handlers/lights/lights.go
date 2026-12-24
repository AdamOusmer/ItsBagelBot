// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"context"
	"maps"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const (
	goveePath = "/govee"
	huePath   = "/hue"
)

type brand struct {
	module     string
	page       string
	connection map[string]web.Handler
	extraProps func(*web.Request) inertia.Props
}

func Register(r *routing.Router, _ *services.Services) {
	govee := brand{module: catalog.ModGovee, page: "Govee", connection: goveeKeyActions}
	hue := brand{module: catalog.ModHue, page: "Hue", connection: hueConnectionActions, extraProps: hueProps}
	r.Get(goveePath, govee.show)
	r.Post(goveePath, govee.action())
	r.Get(huePath, hue.show)
	r.Post(huePath, hue.action())
}

func RegisterPublic(r *routing.Router, _ *services.Services) {
	r.Get("/hue/connect", Connect)
	r.Get("/hue/callback", Callback)
}

func blankPage() inertia.Props {
	return inertia.Props{
		"enabled": false, "keyPresent": false, "keyUnknown": false, "needsReconnect": false, "bindings": []services.LightBinding{}, "groups": []services.LightGroup{},
		"devices": services.LightDeviceList{Devices: []gossiprpc.LightDevice{}}, "colors": services.LightColorNames, "degraded": true,
	}
}

func devicesProp(store *services.LightStore, connected bool) any {
	if !connected {
		return services.LightDeviceList{Devices: []gossiprpc.LightDevice{}}
	}
	return inertia.Defer(func(ctx context.Context) (services.LightDeviceList, error) {
		return store.ListDevices(ctx), nil
	})
}

func pageProps(ctx context.Context, store *services.LightStore) inertia.Props {
	view, err := store.ReadLive(ctx)
	if err != nil {
		return blankPage()
	}
	return inertia.Props{
		"enabled": view.Enabled, "keyPresent": view.KeyPresent, "keyUnknown": view.KeyUnknown, "needsReconnect": view.NeedsReconnect,
		"bindings": view.Bindings, "groups": view.Groups,
		"devices": devicesProp(store, view.KeyPresent || view.KeyUnknown), "colors": services.LightColorNames,
	}
}

func (b brand) show(r *web.Request) *web.Response {
	svc, cur := services.From(r.Context()), session.Current(r)
	if res := gate.GateModulePage(cur, b.module); res != nil {
		return res
	}
	props := pageProps(r.Context(), svc.LightStore(b.module, cur.EffectiveID()))
	if b.extraProps != nil {
		maps.Copy(props, b.extraProps(r))
	}
	return inertia.Render(b.page, props)
}
