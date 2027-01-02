// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var timeModule = ModuleDef{
	ID:             ModTime,
	Label:          "Local Time",
	Tagline:        "Viewers ask what time it is for you with !time.",
	Description:    "Viewers type !time and the bot answers with your current local time. They can also ask about another place: !time Tokyo, !time EST, !time UTC+2. Pick your timezone below. The page suggests the one your browser reports, computed on your device only (nothing is read or stored until you save it). Choose a 12- or 24-hour clock and customize both replies.",
	Category:       "Chat",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "time",
			Label:          "!time",
			Tagline:        "Your current local time.",
			Event:          "!time",
			Command:        "time",
			MessageKey:     "message",
			DefaultMessage: "It is currently {time} for the streamer.",
			Tokens: ReplyTokens([]string{"time", "date", "timezone", "user"}, map[string]string{
				"time":     "2:30 PM",
				"date":     "Monday, July 13",
				"timezone": "America/Toronto",
				"user":     "Viewer",
			}, "time.time"),
		},
		{
			Key:            "lookup",
			Label:          "!time <place>",
			Tagline:        "Time somewhere else.",
			Event:          "!time Tokyo",
			Command:        "time",
			PreviewArgs:    "Tokyo",
			MessageKey:     "lookupMessage",
			DefaultMessage: "It is currently {time} in {place}.",
			Tokens: ReplyTokens([]string{"time", "date", "place", "timezone", "user"}, map[string]string{
				"time":     "3:30 AM",
				"date":     "Tuesday, July 14",
				"place":    "Tokyo",
				"timezone": "Asia/Tokyo",
				"user":     "Viewer",
			}, "time.lookup"),
		},
	},
	Settings: []Field{
		{
			Key:         "timezone",
			Label:       "Timezone",
			Type:        FieldTimezone,
			Placeholder: "America/Toronto",
			Help:        "IANA timezone name used to render {time} and {date}. The suggestion comes from your browser and is never stored until you save it.",
		},
		{
			Key:         "format",
			Label:       "Clock format",
			Type:        FieldSelect,
			Placeholder: "12",
			Options: []FieldOption{
				{Value: "12", Label: "12-hour (2:30 PM)"},
				{Value: "24", Label: "24-hour (14:30)"},
			},
		},
	},
	Commands: []CommandInfo{
		{Trigger: "!time", Summary: "Show the channel's current local time, or look up another place."},
	},
}
