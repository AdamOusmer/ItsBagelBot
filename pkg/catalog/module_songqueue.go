// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var songqueueModule = ModuleDef{
	ID:               ModSongqueue,
	Label:            "Song Requests",
	Tagline:          "!sr and a channel-points reward that queue songs from Spotify.",
	Description:      "Register your own Spotify app and connect your account to it once, then let viewers queue music two ways: the !sr chat command (with a permission tier you pick, from everyone down to just you) and a channel-points reward whose typed input is the song query: a name, \"artist - song\", or a pasted Spotify link. The bot announces what is playing, resolves links and search names against Spotify, and keeps one song per viewer in the up-next list. !current reads your Spotify player directly, so it answers even for tracks nobody requested. Moderators manage the queue with !sr next, remove and clear.",
	Category:         "Gear",
	DefaultEnabled:   false,
	Href:             "/songqueue",
	DelegateSections: []string{"modules", "channelpoints"},
	Replies: []Reply{
		{
			Key:            "redeem",
			Label:          "Redeem reply",
			Tagline:        "What the bot posts when the queue reward is redeemed.",
			Event:          "on redemption",
			MessageKey:     "replyMessage",
			DefaultMessage: "@{user} queued {track}, position #{pos}.",
			Tokens: ReplyTokens(
				[]string{"user", "track", "input", "pos"},
				map[string]string{"user": "PrincessBarney", "track": "Song Title", "input": "song title", "pos": "3"},
				"songqueue.redeem",
			),
		},
	},
	Commands: []CommandInfo{
		{
			Trigger: "!sr",
			Aliases: []string{"!songrequest", "!songreq"},
			Summary: "Show now playing, or queue a track by name, \"artist - song\", or a Spotify link.",
		},
		{Trigger: "!remove", Summary: "Take back your queued request, or drop a position as a mod."},
		{
			Trigger: "!skip",
			Aliases: []string{"!next"},
			Summary: "Mark the current track played and promote the next.",
			Perm:    PermMod,
		},
		{Trigger: "!clear", Summary: "Empty the queue.", Perm: PermMod},
		{Trigger: "!srlist", Aliases: []string{"!songlist"}, Summary: "Show the next five songs in the queue."},
		{
			Trigger: "!current",
			Aliases: []string{"!song", "!nowplaying", "!np"},
			Summary: "Say what your Spotify is playing right now.",
		},
	},
}
