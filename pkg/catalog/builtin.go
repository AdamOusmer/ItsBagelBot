// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"slices"
	"time"
)

var builtinSources = []BuiltinCommand{
	{
		ID:          "accountage",
		Label:       "Account age",
		Summary:     "Built-in · shows how long a Twitch account has existed.",
		Description: "Shows how old your Twitch account is, or the age of another Twitch user's account when you add their username.",
		Usage:       []string{"!accountage", "!accountage <user>"},
		Preview:     "@{target}'s account is 4 years, 2 months old.",
		PreviewArgs: "viewer",
		Tokens:      ReplyTokens([]string{"target"}, map[string]string{"target": "viewer"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "followage",
		Label:       "Followage",
		Summary:     "Built-in · shows how long a viewer has followed the channel.",
		Description: "Shows how long you or another Twitch user has followed the channel. Add a username to look up someone else.",
		Usage:       []string{"!followage", "!followage <user>"},
		Preview:     "@{target} has followed for 8 months.",
		PreviewArgs: "viewer",
		Tokens:      ReplyTokens([]string{"target"}, map[string]string{"target": "viewer"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "uptime",
		Label:       "Uptime",
		Summary:     "Built-in · shows how long the current stream has been live.",
		Description: "Shows how long your current stream has been running. Replies that you are offline when no stream is up.",
		Usage:       []string{"!uptime"},
		Preview:     "The stream has been live for 2 hours, 5 minutes.",

		DefaultActive: true,
	},
	{
		ID:          "clip",
		Label:       "Clip",
		Summary:     "Built-in · clips the last moments of the stream and posts the link.",
		Description: "Viewers create a clip of the recent stream and the bot replies in chat with the clip link. Add an optional title after the command. Only works while you are live.",
		Usage:       []string{"!clip", "!clip <title>"},
		Preview:     "{user} clipped: {target} → {clip}",
		PreviewArgs: "That is amazing",

		DefaultActive: true,
		Editable:      true,
		ReplyKey:      "reply",
		Tokens: ReplyTokens([]string{"clip", "user", "target"},
			map[string]string{"user": "PrincessBarney", "target": "That is amazing", "clip": "clips.twitch.tv/AbCdEf"}, "builtin.clip"),
	},
	{
		ID:          "tts",
		Label:       "Text to speech",
		Summary:     "Built-in · reads a viewer message aloud on stream.",
		Description: "Viewers type !tts with a message and the bot reads it aloud through your OBS voice source. Voice, style, length and cooldowns are set on the Voice page. Only works while you are live.",
		Usage:       []string{"!tts <message>"},
		Preview:     "PrincessBarney said: that was a clean play!",
		PreviewArgs: "that was a clean play!",

		Premium:      true,
		SettingsHref: "/voice",
	},
	{
		ID:          "title",
		Label:       "Title",
		Summary:     "Built-in · show or set the stream title.",
		Description: "Show the current title with !title, or set a new one with !title <title> / !settitle <title>. Empty !settitle prints usage instead of reading. Max 140 characters.",
		Usage:       []string{"!title", "!title <title>", "!settitle <title>"},
		Preview:     "@{user} updated the title to: {title}",
		PreviewArgs: "Ranked grind",
		Tokens:      ReplyTokens([]string{"user", "title"}, map[string]string{"user": "lead_mod", "title": "Ranked grind"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "game",
		Label:       "Game",
		Summary:     "Built-in · show or set the stream category.",
		Description: "Show the current category with !game, or set it with !game <name> / !setgame <name>. The bot searches Twitch categories and applies the first match. Empty !setgame prints usage.",
		Usage:       []string{"!game", "!game <name>", "!setgame <name>"},
		Preview:     "@{user} updated the game to: {game}",
		PreviewArgs: "Fortnite",
		Tokens:      ReplyTokens([]string{"user", "game"}, map[string]string{"user": "lead_mod", "game": "Fortnite"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "tags",
		Label:       "Tags",
		Summary:     "Built-in · show or set stream tags.",
		Description: "Show the current tags with !tags, or replace them with a comma-separated list (!tags just chatting, english). At most 10 tags, 25 characters each. Empty !settags prints usage.",
		Usage:       []string{"!tags", "!tags <tag1, tag2>", "!settags <tag1, tag2>"},
		Preview:     "@{user} updated tags to: {tags}",
		PreviewArgs: "English, family friendly",
		Tokens:      ReplyTokens([]string{"user", "tags"}, map[string]string{"user": "lead_mod", "tags": "English, family friendly"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "commercial",
		Label:       "Commercial",
		Summary:     "Built-in · run a mid-roll commercial on the live stream.",
		Description: "Start a Twitch mid-roll while you are live. Bare !commercial runs 30 seconds; otherwise pick 30, 60, 90, 120, 150 or 180. Needs the channel:edit:commercial grant.",
		Usage:       []string{"!commercial", "!commercial 60", "!ad 90"},
		Preview:     "@{user} started a {length}s commercial.",
		PreviewArgs: "60",
		Tokens:      ReplyTokens([]string{"user", "length"}, map[string]string{"user": "lead_mod", "length": "60"}, ""),

		DefaultActive: true,
	},
	{
		ID:          "marker",
		Label:       "Marker",
		Summary:     "Built-in · drop a stream marker on the live broadcast.",
		Description: "Drop a Twitch stream marker while you are live, with an optional description (max 140 characters). Needs the channel:manage:broadcast grant.",
		Usage:       []string{"!marker", "!marker <description>"},
		Preview:     "@{user} dropped a stream marker.",
		PreviewArgs: "Boss fight",
		Tokens:      ReplyTokens([]string{"user"}, map[string]string{"user": "lead_mod"}, ""),

		DefaultActive: true,
	},
}

func runtimeCommandNamed(name string) RuntimeCommand {
	for _, m := range runtimeModules {
		if c, ok := m.Command(name); ok {
			return c
		}
	}
	panic("catalog: builtin " + name + " has no runtime command")
}

func namespacedBuiltin(def BuiltinCommand) BuiltinCommand {
	runtime := runtimeCommandNamed(def.ID)
	def.Aliases = runtime.Aliases
	def.DefaultPerm = runtime.Perm
	def.DefaultCooldown = int(runtime.Cooldown / time.Second)
	def.LiveOnly = runtime.LiveOnly
	def.Yields = runtime.Yield
	def.Preview = NamespaceReplyTemplate(def.ID, def.Tokens, def.Preview)
	def.Tokens = prefixTokens(def.ID, def.Tokens)
	return def
}

var builtinCommands = func() []BuiltinCommand {
	out := make([]BuiltinCommand, len(builtinSources))
	for i, def := range builtinSources {
		out[i] = namespacedBuiltin(def)
	}
	return out
}()

func BuiltinCommands() []BuiltinCommand { return cloneEach(builtinCommands, BuiltinCommand.clone) }

func builtinIndex(id string) int {
	return slices.IndexFunc(builtinCommands, func(b BuiltinCommand) bool { return b.ID == id })
}

func Builtin(id string) (BuiltinCommand, bool) {
	i := builtinIndex(id)
	if i < 0 {
		return BuiltinCommand{}, false
	}
	return builtinCommands[i].clone(), true
}

func IsBuiltinName(id string) bool { return builtinIndex(id) >= 0 }
