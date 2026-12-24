// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"strings"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
)

type commandInput struct {
	name string
	args string
}

func parseCommand(text string) (commandInput, bool) {
	trimmed := strings.TrimLeft(text, " ")
	if !strings.HasPrefix(trimmed, "!") {
		return commandInput{}, false
	}
	body := strings.TrimPrefix(trimmed, "!")
	name, args, _ := strings.Cut(body, " ")
	if name == "" {
		return commandInput{}, false
	}
	return commandInput{name: name, args: strings.TrimSpace(args)}, true
}

func splitTrailingDigits(s string) (base, digits string) {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	return s[:i], s[i:]
}

type commandIntent struct {
	input     commandInput
	name, num string
	owners    []BoundCommand
	plan      *chatPlan
}

func (r *Registry) commandIntent(c *module.Context) commandIntent {
	if c.Env.Type != eventsub.ChatMessage || len(c.Env.Senders) > 0 {
		return commandIntent{}
	}
	input, ok := parseCommand(c.Env.Text)
	if !ok {
		return commandIntent{}
	}
	name := strings.ToLower(input.name)
	owners, num := r.resolveOwners(name)
	return commandIntent{input: input, name: name, num: num, owners: owners}
}
