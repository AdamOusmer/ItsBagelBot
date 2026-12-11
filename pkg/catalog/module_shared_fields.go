// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var linkedOnlyField = Field{
	Key:   "linkedOnly",
	Label: "Only look up my linked account",
	Type:  FieldToggle,
	Help:  "When on, viewers cannot name another player: every command shows your linked account (or your Twitch username if none is linked) and any typed name is ignored without a chat reply. Off by default.",
}

var minecraftUUIDField = Field{
	Key:    "accountUuid",
	Label:  "Minecraft UUID",
	Type:   FieldText,
	Hidden: true,
}
