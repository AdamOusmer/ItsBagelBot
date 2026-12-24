// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var hueModule = ModuleDef{
	ID:             "hue",
	Label:          "Philips Hue",
	Tagline:        "Let viewers recolour your Philips Hue lights with channel points.",
	Description:    `Viewers redeem a channel-points reward, type a colour (a name like "blue" or a hex like #00ccff), and the bot sets that colour on a Hue light, room or zone. Live only: redemptions off-stream are refunded automatically. To connect: open the Hue app and check that your bridge works away from home, then press Connect on this page and sign in with your Hue account. Then pick what to control and create the reward.`,
	Category:       "Gear",
	DefaultEnabled: false,
	Href:           "/hue",
	Replies: []Reply{
		{
			Key:            "reply",
			Label:          "Success reply",
			Tagline:        "What the bot posts after changing the lights.",
			Event:          "on redemption",
			MessageKey:     "replyMessage",
			DefaultMessage: "@{user} set the lights to {color}!",
			Tokens:         ReplyTokens([]string{"user", "input", "color"}, map[string]string{"user": "PrincessBarney", "input": "blue", "color": "Blue"}, "hue.reply"),
		},
	},
}
