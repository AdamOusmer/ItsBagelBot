// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/codec"
)

var (
	pollStatuses = map[string]string{
		"terminate": outgress.PollTerminated,
		"archive":   outgress.PollArchived,
	}
	predictionStatuses = map[string]string{
		"lock":    outgress.PredictionLocked,
		"cancel":  outgress.PredictionCanceled,
		"resolve": outgress.PredictionResolved,
	}
	unbanStatuses = map[string]string{
		"approve": outgress.UnbanApproved,
		"deny":    outgress.UnbanDenied,
	}
	chatModeNames = map[string]string{
		"emote_only":  outgress.ChatModeEmote,
		"followers":   outgress.ChatModeFollower,
		"slow":        outgress.ChatModeSlow,
		"subscribers": outgress.ChatModeSubscriber,
		"unique":      outgress.ChatModeUnique,
		"chat_delay":  outgress.ChatModeDelay,
	}
	toggleTypes = map[string][2]string{
		"mod": {outgress.TypeModRemove, outgress.TypeModAdd},
		"vip": {outgress.TypeVIPRemove, outgress.TypeVIPAdd},
	}
)

func streamActions(b *actionTableBuilder) *actionTableBuilder {
	return b.
		Step("poll", typed((*actionExec).poll)).
		Step("poll_end", typed((*actionExec).pollEnd)).
		Step("prediction", typed((*actionExec).prediction)).
		Step("prediction_end", typed((*actionExec).predictionEnd)).
		Step("raid", typed((*actionExec).raid)).
		Step("raid_cancel", typed(bareAction(outgress.TypeRaidCancel))).
		Step("mod", typed(toggleAction("mod"))).
		Step("vip", typed(toggleAction("vip"))).
		Step("chat_mode", typed((*actionExec).chatMode)).
		Step("clear_chat", typed(bareAction(outgress.TypeClearChat))).
		Step("ad_snooze", typed((*actionExec).adSnooze)).
		Step("whisper", typed((*actionExec).whisper)).
		Step("unban_resolve", typed((*actionExec).unbanResolve)).
		Step("branded_content", typed((*actionExec).brandedContent))
}

func (x *actionExec) typedOut(typ, to string, payload any) error {
	o := x.out(typ)
	o.To, o.Action = to, payload
	return x.queue(o)
}

func (x *actionExec) loginOut(typ, template string, payload any) error {
	login := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(x.expand(template)), "@"))
	if login == "" {
		return failure("empty_login")
	}
	return x.typedOut(typ, login, payload)
}

func (x *actionExec) expandChoices(list []string) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, s := range list {
		if choice := utils.TruncateRunes(strings.TrimSpace(x.expand(s)), outgress.MaxChoiceRunes); choice != "" {
			out = append(out, choice)
		}
	}
	if len(out) < 2 {
		return nil, failure("too_few_choices")
	}
	return out, nil
}

func bareAction(typ string) func(*actionExec, step, automation.EmptyParams) error {
	return func(x *actionExec, _ step, _ automation.EmptyParams) error { return x.typedOut(typ, "", nil) }
}

func toggleAction(name string) func(*actionExec, step, automation.LoginToggleAction) error {
	return func(x *actionExec, _ step, p automation.LoginToggleAction) error {
		types := toggleTypes[name]
		typ := types[0]
		if p.On {
			typ = types[1]
		}
		return x.roleOut(typ, p.TargetAction)
	}
}

func (x *actionExec) roleOut(typ string, target automation.TargetAction) error {
	if usesLegacyLogin(target) {
		return x.loginOut(typ, target.Login, nil)
	}
	resolved, err := x.target(target, false)
	if err != nil {
		return err
	}
	o := x.out(typ)
	o.TargetUserID = strconv.FormatUint(resolved.id, 10)
	return x.queue(o)
}

func (x *actionExec) poll(_ step, p automation.PollAction) error {
	choices, err := x.expandChoices(p.Choices)
	if err != nil {
		return err
	}
	return x.typedOut(outgress.TypePollCreate, "", outgress.PollCreate{
		Title:   utils.TruncateRunes(strings.TrimSpace(x.expand(p.Title)), outgress.MaxPollTitleRunes),
		Choices: choices, Duration: p.Seconds, ChannelPointsPerVote: p.PointsPerVote,
	})
}

func (x *actionExec) pollEnd(_ step, p automation.PollEndAction) error {
	return x.typedOut(outgress.TypePollEnd, "", outgress.PollEnd{Status: pollStatuses[p.Status]})
}

func (x *actionExec) prediction(_ step, p automation.PredictionAction) error {
	outcomes, err := x.expandChoices(p.Outcomes)
	if err != nil {
		return err
	}
	return x.typedOut(outgress.TypePredictionCreate, "", outgress.PredictionCreate{
		Title:    utils.TruncateRunes(strings.TrimSpace(x.expand(p.Title)), outgress.MaxPredictionTitleRunes),
		Outcomes: outcomes, Window: p.Seconds,
	})
}

func (x *actionExec) predictionEnd(_ step, p automation.PredictionEndAction) error {
	end := outgress.PredictionEnd{Status: predictionStatuses[p.Status]}
	if end.Status == outgress.PredictionResolved {
		end.Winner = p.Winner
		end.Outcome = strings.TrimSpace(x.expand(p.Outcome))
	}
	return x.typedOut(outgress.TypePredictionEnd, "", end)
}

func (x *actionExec) raid(_ step, p automation.LoginAction) error {
	target, err := x.loginTarget(p.Login, false)
	if err != nil {
		return err
	}
	if target.id == x.run.BroadcasterID {
		return failure("self_target")
	}
	o := x.out(outgress.TypeRaidStart)
	o.To, o.TargetUserID = target.login, strconv.FormatUint(target.id, 10)
	return x.queue(o)
}

func (x *actionExec) adSnooze(_ step, _ automation.EmptyParams) error {
	if err := x.requireLive(); err != nil {
		return err
	}
	return x.typedOut(outgress.TypeAdSnooze, "", nil)
}

func (x *actionExec) chatMode(_ step, p automation.ChatModeAction) error {
	settings := outgress.ChatSettings{Mode: chatModeNames[p.Mode], Enabled: p.On}
	if p.On {
		settings.Duration = chatModeDuration(settings.Mode, p.Value)
	}
	return x.typedOut(outgress.TypeChatSettings, "", settings)
}

func chatModeDuration(mode string, value int) int {
	switch {
	case mode == outgress.ChatModeSlow && value == 0:
		return 30
	case mode == outgress.ChatModeSlow, mode == outgress.ChatModeFollower, mode == outgress.ChatModeDelay:
		return value
	default:
		return 0
	}
}

func (x *actionExec) whisper(_ step, p automation.WhisperAction) error {
	message := utils.TruncateRunes(x.expand(p.Text), outgress.MaxWhisperRunes)
	return x.loginOut(outgress.TypeWhisper, p.Login, outgress.Whisper{Message: message})
}

func (x *actionExec) unbanResolve(_ step, p automation.UnbanResolveAction) error {
	id := x.eventID()
	if id == "" {
		return failure("no_unban_request")
	}
	return x.typedOut(outgress.TypeUnbanResolve, "", outgress.UnbanResolve{
		RequestID: id, Status: unbanStatuses[p.Status], Resolution: x.expand(p.Resolution),
	})
}

func (x *actionExec) eventID() string {
	if x.run.Env == nil || len(x.run.Env.Event) == 0 {
		return ""
	}
	var ev struct {
		ID string `json:"id"`
	}
	if err := codec.Unmarshal(x.run.Env.Event, &ev); err != nil {
		return ""
	}
	return ev.ID
}

func (x *actionExec) brandedContent(_ step, p automation.BrandedContentAction) error {
	return x.typedOut(outgress.TypeBrandedContent, "", outgress.BrandedContent{Enabled: p.On})
}
