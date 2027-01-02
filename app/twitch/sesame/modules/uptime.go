// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"fmt"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/pkg/catalog"
)

func Uptime(d engine.Deps) module.Module {
	log := moduleLog(d)

	m := module.FromCatalog(catalog.ModUptime)
	m.Command("uptime").Run(func(ctx context.Context, c *module.Context, _ string, emit module.Emit) error {
		if !moduleEnabled(ctx, d, c.BroadcasterID, catalog.ModUptime) {
			return nil
		}
		bid := c.Env.BroadcasterUserID
		text := lookupCall[engine.UptimeResult]{
			log: log, logKey: catalog.ModUptime, unavailable: i18n.T(c.Locale, "uptime.unavailable"),
			read: readIf(d.Uptime != nil, func() (engine.UptimeResult, error) { return d.Uptime.Lookup(ctx, bid) }),
			format: func(res engine.UptimeResult) string {
				if !res.Live {
					return i18n.T(c.Locale, "uptime.offline")
				}
				return fmt.Sprintf(i18n.T(c.Locale, "uptime"), i18n.HumanizeDuration(c.Locale, time.Since(res.StartedAt)))
			},
		}.run()
		emitLookup(c, text, emit)
		return nil
	})
	return m.Build()
}
