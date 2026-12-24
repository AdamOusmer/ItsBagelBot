// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strings"
	"unicode"

	"ItsBagelBot/internal/domain/event/eventsub"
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
	eventsub.ChannelCheer:        {{"bits", "amount"}, {"message", "message"}},
	eventsub.ChannelRaid:         {{"viewers", "viewers"}},
	eventsub.ChannelSubscribe:    {{"tier", "tier"}},
	eventsub.ChannelSubMessage:   {{"tier", "tier"}, {"months", "months"}, {"streak", "streak"}, {"message", "message"}},
	eventsub.ChannelSubGift:      {{"tier", "tier"}, {"count", "amount"}, {"total", "total"}},
	eventsub.RewardRedemption:    {{"input", "input"}, {"reward", "reward"}, {"cost", "cost"}},
	eventsub.ChannelUnbanRequest: {{"text", "text"}},
	eventsub.ChannelAdBreakBegin: {{"seconds", "seconds"}},
	eventsub.ChannelUpdate:       {{"title", "title"}, {"game", "category"}},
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
