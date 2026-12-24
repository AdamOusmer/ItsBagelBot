// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var goveeModule = ModuleDef{
	ID:             ModGovee,
	Label:          "Govee Lights",
	Tagline:        "Let viewers recolour your Govee lights with channel points.",
	Description:    `Viewers redeem a channel-points reward, type a colour (a name like "blue" or a hex like #00ccff), and the bot turns your Govee light on and sets it. Live only: redemptions off-stream are refunded automatically. To get your Govee API key: in the Govee Home app, go to Profile → Settings → "Apply for API Key" and fill in the short form. Govee usually sends the key by email. If it does not arrive, check your spam folder. Then on this page: paste the key (we store it encrypted and never show it back), pick the light to control, and create the reward.`,
	Category:       "Gear",
	DefaultEnabled: false,
	Href:           "/govee",
	Replies: []Reply{
		{
			Key:            "reply",
			Label:          "Success reply",
			Tagline:        "What the bot posts after changing the lights.",
			Event:          "on redemption",
			MessageKey:     "replyMessage",
			DefaultMessage: "@{user} set the lights to {color}!",
			Tokens:         ReplyTokens([]string{"user", "input", "color"}, map[string]string{"user": "PrincessBarney", "input": "blue", "color": "Blue"}, "govee.reply"),
		},
	},
}
