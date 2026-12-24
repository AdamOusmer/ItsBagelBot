//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"context"

	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/handlers/settings/importflow"
)

func importLegs() importflow.Legs {
	legs := importflow.Legs{}
	for _, source := range importer.Sources() {
		legs[source] = fixtureLeg
	}
	return legs
}

func sourceConnected(*web.Request, importer.Source) bool { return true }

func (c *importCall) credential(_ importer.Source, input importer.SourceInput) (string, bool) {
	return input.Credential, true
}

func fixtureLeg(context.Context, importflow.PreviewRequest) importer.Outcome {
	return importer.Outcome{Result: &importer.ParseResult{Manifest: fixtureManifest(), Diagnostics: fixtureDiagnostics()}}
}

func fixtureManifest() importer.Manifest {
	offline := false
	return importer.Manifest{
		Commands: []importer.ManifestCommand{
			{Name: "social", Aliases: []string{"links"}, Responses: []string{"Find the stream schedule on our channel"}, Permission: "everyone", CooldownSeconds: 10},
			{Name: "socials", Aliases: []string{"twitter"}, Responses: []string{"Follow everywhere: twitter.com/itsmavey - bsky.app/itsmavey"}, Permission: "everyone", CooldownSeconds: 30},
			{Name: "lurk", Responses: []string{"{user} slips into the shadows. Enjoy the lurk!"}, Permission: "everyone", CooldownSeconds: 5, UserCooldownSeconds: 60},
			{
				Name: "followage", Responses: []string{"{user}, thanks for following the channel!"}, Permission: "everyone", CooldownSeconds: 15,
				Warnings: []string{"Source variable $(user.followage) has no BagelBot equivalent yet, so it was replaced with static text."},
			},
			{Name: "deaths", Responses: []string{"{target} has died {counter:deaths} times. Skill issue."}, Permission: "everyone", CooldownSeconds: 5},
			{Name: "so", Aliases: []string{"shoutout"}, Responses: []string{"Go check out {target} at twitch.tv/{target}, worth the follow!"}, Permission: "mod", CooldownSeconds: 15},
		},
		Timers: []importer.ManifestTimer{
			{Message: "Enjoying the stream? Hit follow so you catch the next raid!", IntervalSeconds: 900, MinChatLines: 10, ChatWindowMinutes: 5},
			{Message: "Lurkers welcome. Loyalty points tick up while you watch.", IntervalSeconds: 1200, OnlineOnly: &offline},
		},
		Triggers: []importer.ManifestTrigger{
			{Phrase: "good vibes", Response: "Right back at you!"},
			{Phrase: "waffle", Response: "The bagel defends the waffle. Barely."},
		},
		Quotes: []importer.ManifestQuote{
			{Text: "Is a hotdog a sandwich? Asking for chat.", AddedBy: "Mavey"},
			{Text: "I did not die, I respawned tactically.", AddedBy: "pixlpuff"},
			{Text: "This boss has two phases: me winning, then not.", AddedBy: "Mavey"},
		},
	}
}

func fixtureDiagnostics() []importer.Diagnostic {
	return []importer.Diagnostic{
		{Severity: importer.SeverityWarn, ItemIndex: 3, Code: "command_variable_unmapped", Message: "followage: source variable had no BagelBot equivalent, response rewritten around it."},
		{Severity: importer.SeverityWarn, ItemIndex: 1, Code: "timer_offline_interval_dropped", Message: `timer "lurkers" used a different interval while offline upstream; only the online interval was kept`},
	}
}
