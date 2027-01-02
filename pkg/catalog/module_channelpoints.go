// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var channelpointsModule = ModuleDef{
	ID:               ModChannelpoints,
	Label:            "Channel Points",
	Tagline:          "Turn channel-point redemptions into bot actions.",
	Description:      "Create the custom rewards viewers redeem with channel points (made under the bot on Twitch, styled natively) and bind each one to a bot action, like posting a chat line. Choose whether each redemption is fulfilled, refunded, or left for a mod. Manage the rewards on this page.",
	Category:         "Channel",
	DefaultEnabled:   false,
	Href:             "/channelpoints",
	DelegateSections: []string{"channelpoints"},
	Replies: []Reply{
		{
			Key:            "reply",
			Label:          "Reward chat reply",
			Tagline:        "What the bot posts when a bound reward is redeemed.",
			Event:          "on redemption",
			MessageKey:     "message",
			DefaultMessage: "{user} redeemed {reward}!",
			Tokens: ReplyTokens(
				[]string{"user", "input", "reward", "cost", "channel", "counter", "points"},
				map[string]string{
					"user":    "PrincessBarney",
					"input":   "hello chat",
					"reward":  "Say Hi",
					"cost":    "500",
					"channel": "streamer",
					"counter": "12",
					"points":  "50",
				},
				"channelpoints.reply",
			),
		},
	},
}
