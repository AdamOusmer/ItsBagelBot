// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/pkg/catalog"
)

func Automations(d engine.Deps) module.Module {
	m := module.FromCatalog(catalog.ModAutomations)
	d.AutomationHook.Register(m)
	return m.Build()
}
