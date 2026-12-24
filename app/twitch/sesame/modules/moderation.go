// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/pkg/catalog"
)

func Moderation(d engine.Deps) module.Module {
	m := module.FromCatalog(catalog.ModModeration)
	m.Command("nuke").Run(func(ctx context.Context, c *module.Context, args string, emit module.Emit) error {
		if d.Nuke == nil {
			return nil
		}
		return d.Nuke.Execute(ctx, c, args, emit)
	})
	return m.Build()
}
