// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strings"
	"unicode"

	domain "ItsBagelBot/internal/domain/automation"
)

func messageTarget(args, sender string) string {
	first := ""
	if fields := strings.FieldsFunc(args, unicode.IsSpace); len(fields) > 0 {
		first = fields[0]
	}
	target := sender
	if args != "" {
		target = strings.TrimPrefix(first, "@")
	}
	return strings.TrimPrefix(SanitizeVar(target), "@")
}

var eventTokens = map[string][][2]string{
	"channel.cheer":                {{"bits", "amount"}, {"message", "message"}},
	"channel.raid":                 {{"viewers", "viewers"}},
	"channel.subscribe":            {{"tier", "tier"}},
	"channel.subscription.message": {{"tier", "tier"}, {"months", "months"}, {"streak", "streak"}, {"message", "message"}},
	"channel.subscription.gift":    {{"tier", "tier"}, {"count", "amount"}, {"total", "total"}},
	domain.RewardRedemptionKind:    {{"input", "input"}, {"reward", "reward"}, {"cost", "cost"}},
	"channel.unban_request.create": {{"text", "text"}},
	"channel.ad_break.begin":       {{"seconds", "seconds"}},
	"channel.update":               {{"title", "title"}, {"game", "category"}},
}

var streamOnlineTokens = map[string]string{"title": "title", "category": "game"}

func bareToken(kind, field string) string {
	if kind == streamOnlineKind {
		return streamOnlineToken(field)
	}
	for _, pair := range eventTokens[kind] {
		if pair[1] == field {
			return pair[0]
		}
	}
	return "event." + field
}

func streamOnlineToken(field string) string {
	if bare, ok := streamOnlineTokens[field]; ok {
		return bare
	}
	return "event." + field
}

func eventValues(s Scenario, kind string) map[string]string {
	values := map[string]string{}
	for field, value := range scenarioEvent(s, kind) {
		token := "event." + field
		values[token] = value
		if bare := bareToken(kind, field); bare != token {
			values[bare] = value
		}
	}
	return values
}
