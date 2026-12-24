// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var automationsModule = ModuleDef{
	ID:               ModAutomations,
	Beta:             true,
	Label:            "Automations",
	Tagline:          "Chain a trigger, conditions and actions the bot runs for you.",
	Description:      "Build your own chains: pick a trigger, add conditions, and line up actions the bot runs for you.",
	Category:         "Chat",
	DefaultEnabled:   false,
	Section:          true,
	Href:             "/flows",
	DelegateSections: []string{"modules"},
	Replies:          []Reply{},
}
