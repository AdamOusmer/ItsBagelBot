// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var shoutoutModule = ModuleDef{
	ID:             ModShoutout,
	Label:          "Auto Shoutout",
	Tagline:        "Welcome incoming raids with an automatic shoutout.",
	Description:    "When another channel raids in, the bot posts a shoutout pointing your chat at the raider. Turn the module on and customize the shoutout line.",
	Category:       "Channel",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "shoutout",
			Label:          "Raid shoutout",
			Tagline:        "Automated chat shoutout when raided",
			Event:          "on raid",
			MessageKey:     "message",
			DefaultMessage: "Massive shoutout to {raider} for the raid with {viewers} viewers! Check them out at twitch.tv/{raider.login}",
			Tokens:         ReplyTokens([]string{"raider", "raider.login", "viewers"}, map[string]string{"raider": "CrustyCrumbs", "raider.login": "crustycrumbs", "viewers": "42"}, "shoutout.shoutout"),
		},
	},
	Settings: []Field{
		{
			Key:   "native_shoutout",
			Label: "Also send Twitch shoutout",
			Type:  FieldToggle,
			Help:  "Fires Twitch's own /shoutout on the raider alongside the chat line, which shows their current category and profile card natively. Off by default.",
		},
	},
}
