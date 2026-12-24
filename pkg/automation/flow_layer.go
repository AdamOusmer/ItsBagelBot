// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

type AlertKey string

var alertKeys = []AlertKey{"follow", "sub", "gift", "cheer", "raid"}

func AlertKeys() []AlertKey { return slices.Clone(alertKeys) }

var flAlertEventKinds = map[AlertKey]string{
	"follow": eventsub.ChannelFollow,
	"sub":    eventsub.ChannelSubscribe,
	"gift":   eventsub.ChannelSubGift,
	"cheer":  eventsub.ChannelCheer,
	"raid":   eventsub.ChannelRaid,
}

type SimpleCommand struct {
	Name         string
	Aliases      []string
	Response     string
	Perm         string
	Cooldown     int
	UserCooldown int
}

type FlowLayer struct {
	Layer   string
	Command SimpleCommand
	Alert   AlertKey
	Message string
}

var flAutomation = FlowLayer{Layer: "automation"}

func flOnlyChatLine(actions []domain.Action) (string, bool) {
	if len(actions) != 1 {
		return "", false
	}
	a := actions[0]
	if a.Type != "chat" || !a.IsEnabled() {
		return "", false
	}
	p, err := domain.DecodeParams[domain.TextAction](a.Params)
	if err != nil {
		return "", false
	}
	return p.Text, true
}

type flGates struct {
	Perm         string
	Cooldown     int
	UserCooldown int
}

func flClashes(wanted, held int) bool { return wanted > 0 && held > 0 }

func flCooldownHasReplies(p domain.CooldownCondition) bool {
	return p.LeftCommand != "" || p.LeftReply != "" || p.ReadyReply != ""
}

func flGatesClash(gates *flGates, global, user int) bool {
	return flClashes(global, gates.Cooldown) || flClashes(user, gates.UserCooldown)
}

func flReadCooldown(gates *flGates, p domain.CooldownCondition) bool {
	global, user := p.GlobalS, p.UserS
	if p.Name != "" || flCooldownHasReplies(p) {
		return false
	}
	if max(global, user) > domain.MaxValkeyCooldownSeconds {
		return false
	}
	if flGatesClash(gates, global, user) {
		return false
	}
	if gates.Cooldown == 0 {
		gates.Cooldown = global
	}
	if gates.UserCooldown == 0 {
		gates.UserCooldown = user
	}
	return true
}

func flReadGates(conditions []domain.Condition) (flGates, bool) {
	gates := flGates{Perm: "everyone"}
	seenPerm := false
	for _, cond := range conditions {
		if !flReadGate(&gates, &seenPerm, cond) {
			return flGates{}, false
		}
	}
	return gates, true
}

func flReadGate(gates *flGates, seenPerm *bool, cond domain.Condition) bool {
	switch {
	case cond.Type == "perm" && !*seenPerm:
		*seenPerm = true
		p, err := domain.DecodeParams[domain.PermCondition](cond.Params)
		gates.Perm = p.Level
		return err == nil
	case cond.Type == "cooldown":
		p, err := domain.DecodeParams[domain.CooldownCondition](cond.Params)
		return err == nil && flReadCooldown(gates, p)
	}
	return false
}

var flRoutedNamePattern = regexp.MustCompile(`^![^\s]+$`)

func flPlainChatCommand(p domain.CommandTrigger) bool {
	routedName := flRoutedNamePattern.MatchString(p.Name)
	chatOnly := len(p.Sources) == 1 && p.Sources[0] == "chat"
	plainMatch := p.Match == "start" && !p.CaseSensitive
	return routedName && chatOnly && plainMatch
}

func flIsSimpleCommand(readable bool, p domain.CommandTrigger) bool {
	return readable && flPlainChatCommand(p)
}

func flClassifyCommand(d Definition) FlowLayer {
	params, err := domain.DecodeParams[domain.CommandTrigger](d.Trigger.Params)
	if err != nil {
		return flAutomation
	}
	response, ok := flOnlyChatLine(d.Actions)
	gates, gatesOk := flReadGates(d.Conditions)
	if !flIsSimpleCommand(ok && gatesOk, params) {
		return flAutomation
	}
	aliases := make([]string, len(params.Aliases))
	for i, a := range params.Aliases {
		aliases[i] = tmpl.NormalizeName(a)
	}
	return FlowLayer{
		Layer: "command",
		Command: SimpleCommand{
			Name: tmpl.NormalizeName(params.Name), Aliases: aliases, Response: response,
			Perm: gates.Perm, Cooldown: gates.Cooldown, UserCooldown: gates.UserCooldown,
		},
	}
}

var flAlertTokens = map[AlertKey][]string{
	"follow": {"user"},
	"sub":    {"user", "tier"},
	"gift":   {"user", "count", "tier"},
	"cheer":  {"user", "bits"},
	"raid":   {"user", "viewers"},
}

var flPalettePureTokens = []string{"random", "choice"}

func flAlertCanRender(alert AlertKey, message string) bool {
	tokens := flAlertTokens[alert]
	return !slices.ContainsFunc(tmpl.Heads(message), func(head string) bool {
		return !slices.Contains(tokens, head) && !slices.Contains(flPalettePureTokens, head)
	})
}

func flAlertForKind(kind string) (AlertKey, bool) {
	for _, k := range alertKeys {
		if flAlertEventKinds[k] == kind {
			return k, true
		}
	}
	return "", false
}

func flAlertLine(d Definition) (AlertKey, string, bool) {
	params, _ := domain.DecodeParams[domain.EventTrigger](d.Trigger.Params)
	alert, found := flAlertForKind(params.Kind)
	if !found || len(params.Filters) > 0 {
		return "", "", false
	}
	line, lineOk := flOnlyChatLine(d.Actions)
	if !lineOk || len(d.Conditions) > 0 {
		return "", "", false
	}
	return alert, line, true
}

func flClassifyEvent(d Definition) FlowLayer {
	alert, line, ok := flAlertLine(d)
	if !ok {
		return flAutomation
	}
	message := fgEventTokensToBuilder(flAlertEventKinds[alert], PlainAlertLine(line), false)
	if !flAlertCanRender(alert, message) {
		return flAutomation
	}
	return FlowLayer{Layer: "alert", Alert: alert, Message: message}
}

func ClassifyFlow(d Definition) FlowLayer {
	if d.Queue != "" {
		return flAutomation
	}
	switch d.Trigger.Type {
	case domain.TriggerCommand:
		return flClassifyCommand(d)
	case domain.TriggerEvent:
		return flClassifyEvent(d)
	default:
		return flAutomation
	}
}

func flCommandConditions(c SimpleCommand) []domain.Condition {
	var conds []domain.Condition
	if c.Perm != "everyone" {
		p, _ := codec.Marshal(domain.PermCondition{Level: c.Perm})
		conds = append(conds, domain.Condition{Type: "perm", Params: codec.RawMessage(p)})
	}
	if c.Cooldown > 0 {
		p, _ := codec.Marshal(domain.CooldownCondition{GlobalS: c.Cooldown})
		conds = append(conds, domain.Condition{Type: "cooldown", Params: codec.RawMessage(p)})
	}
	if c.UserCooldown > 0 {
		p, _ := codec.Marshal(domain.CooldownCondition{UserS: c.UserCooldown})
		conds = append(conds, domain.Condition{Type: "cooldown", Params: codec.RawMessage(p)})
	}
	return conds
}

func CommandDefinition(c SimpleCommand) Definition {
	conditions := flCommandConditions(c)
	params := map[string]any{"name": "!" + c.Name}
	if len(c.Aliases) > 0 {
		aliases := make([]string, len(c.Aliases))
		for i, a := range c.Aliases {
			aliases[i] = "!" + a
		}
		params["aliases"] = aliases
	}
	triggerParams, _ := codec.Marshal(params)
	actionParams, _ := codec.Marshal(domain.TextAction{Text: c.Response})
	def := Definition{
		Version: domain.Version,
		Trigger: domain.Trigger{Type: domain.TriggerCommand, Params: codec.RawMessage(triggerParams)},
		Actions: []domain.Action{{Type: "chat", Params: codec.RawMessage(actionParams)}},
	}
	if len(conditions) > 0 {
		def.Conditions = conditions
	}
	return def
}

func PlainAlertLine(message string) string {
	return strings.ReplaceAll(message, "{alerts:", "{")
}

func AlertDefinition(alert AlertKey, message string) Definition {
	kind := flAlertEventKinds[alert]
	triggerParams, _ := codec.Marshal(map[string]any{"kind": kind})
	text := fgBuilderTokensToEvent(kind, PlainAlertLine(message))
	actionParams, _ := codec.Marshal(domain.TextAction{Text: text})
	return Definition{
		Version: domain.Version,
		Trigger: domain.Trigger{Type: domain.TriggerEvent, Params: codec.RawMessage(triggerParams)},
		Actions: []domain.Action{{Type: "chat", Params: codec.RawMessage(actionParams)}},
	}
}
