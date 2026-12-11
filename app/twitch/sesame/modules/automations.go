// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
)

func Automations(d engine.Deps) module.Module {
	m := module.FromCatalog("automations")
	d.AutomationHook.Register(m)
	return m.Build()
}
