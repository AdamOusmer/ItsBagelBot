// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
)

type Prepared struct {
	Starts   bool
	Reason   *Reason
	Issues   []Issue
	Scenario Scenario
}

func PrepareRehearsal(def Definition, scenario Scenario) Prepared {
	issues := domain.Validate(def)
	if issues == nil {
		issues = []Issue{}
	}
	if starts, reason := matchTrigger(def, scenario); !starts {
		return Prepared{Reason: reason, Issues: issues}
	}
	return Prepared{Starts: true, Issues: issues, Scenario: rehearsalScenario(def, scenario)}
}

func rehearsalScenario(def Definition, s Scenario) Scenario {
	s = scenarioIdentity(def, s)
	s.Args = scenarioArgs(def, s)
	triggerKind := map[domain.TriggerType]string{domain.TriggerReward: eventsub.RewardRedemption, domain.TriggerCountdown: countdownKind}[def.Trigger.Type]
	if triggerKind == "" {
		triggerKind = triggerParams[domain.EventTrigger](def).Kind
	}
	values := map[string]string{"args": s.Args, "command": triggerParams[domain.CommandTrigger](def).Name}
	for key, value := range eventValues(s, triggerKind) {
		values[key] = value
	}
	for key, value := range s.Values {
		values[key] = value
	}
	if s.User != "" {
		values["user"], values["sender"], values["user.login"] = s.User, s.User, strings.ToLower(s.User)
	}
	if s.UserID != "" {
		values["user.id"], values["userid"] = s.UserID, s.UserID
	}
	values["touser"] = messageTarget(s.Args, s.User)
	values["target"] = values["touser"]
	s.Values = values
	return s
}
