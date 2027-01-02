// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/utils"
	autocore "ItsBagelBot/pkg/automation"

	"go.uber.org/zap"
)

type triggerMatch struct {
	plan          *automation.Plan
	args          string
	event         map[string]string
	left          *automation.CooldownCondition
	countdownLeft *automation.CountdownStartAction
	redemption    *redemptionSettlement
}

func (p *Pipeline) runAutomationStage(ctx context.Context, mctx *module.Context, emit module.Emit) {
	if p.automationsLocked(mctx) {
		return
	}
	env := &mctx.Env
	switch env.Type {
	case subMessageKind:
		p.runSubMessageTriggers(ctx, mctx, p.loadIndex(ctx, mctx).SubMessage(), emit)
	case eventsub.ChatMessage:
		p.runChatScanTriggers(ctx, mctx, p.loadIndex(ctx, mctx).ChatScan(), emit)
	}
}

func (p *Pipeline) runChatScanTriggers(ctx context.Context, mctx *module.Context, triggers []*automation.CompiledTrigger, emit module.Emit) {
	if len(triggers) == 0 {
		return
	}
	text := automation.NewMatchText(mctx.Env.Text)
	for _, t := range triggers {
		if args, ok := t.MatchChat(&text); ok {
			p.runChatTrigger(ctx, mctx, triggerMatch{plan: t.Plan, args: args, left: t.Left, countdownLeft: t.CountdownLeft}, emit)
		}
	}
}

func (p *Pipeline) runSubMessageTriggers(ctx context.Context, mctx *module.Context, triggers []*automation.CompiledTrigger, emit module.Emit) {
	if len(triggers) == 0 {
		return
	}
	kind, ok := automation.LookupEventKind(subMessageKind)
	if !ok {
		return
	}
	event := kind.Extract(mctx.Env.Event)
	text := automation.NewMatchText(event["message"])
	for _, t := range triggers {
		if args, ok := t.MatchSubMessage(&text); ok {
			p.startAutomation(ctx, mctx, triggerMatch{plan: t.Plan, args: args, event: event}, emit)
		}
	}
}

func (p *Pipeline) automationsLocked(mctx *module.Context) bool {
	return p.automationsBeta && !mctx.Regress.IsPremium()
}

// Fails closed: a projection error must not run paid-only behavior.
func (p *Pipeline) automationsLockedFor(ctx context.Context, broadcasterID uint64) bool {
	locked, _ := p.automationLock(ctx, broadcasterID)
	return locked
}

func (p *Pipeline) automationLock(ctx context.Context, broadcasterID uint64) (bool, error) {
	if !p.automationsBeta {
		return false, nil
	}
	u, err := p.proj.User(ctx, broadcasterID)
	return err != nil || !u.Premium(), err
}

func (p *Pipeline) runKindAutomations(ctx context.Context, mctx *module.Context, kind string, emit module.Emit) {
	if p.automationsLocked(mctx) {
		return
	}
	triggers := p.loadIndex(ctx, mctx).Kind(kind)
	if len(triggers) == 0 {
		return
	}
	matches := kindMatches(mctx, triggers)
	shareRedemption(matches, mctx.Redeemed != nil && mctx.Redeemed.Settled)
	for _, match := range matches {
		p.startAutomation(ctx, mctx, match, emit)
	}
}

func kindMatches(mctx *module.Context, triggers []*automation.CompiledTrigger) []triggerMatch {
	event := triggers[0].Kind.Extract(mctx.Env.Event)
	refunded := mctx.Redeemed != nil && mctx.Redeemed.Refunded
	var matches []triggerMatch
	for _, t := range triggers {
		if !compiledPasses(t, event) {
			continue
		}
		match := triggerMatch{plan: t.Plan, event: event, redemption: matchedRedemption(t, mctx.Env.Event)}
		if refunded && match.redemption != nil {
			continue
		}
		match.claimReward(mctx, t)
		matches = append(matches, match)
	}
	return matches
}

func compiledPasses(t *automation.CompiledTrigger, event map[string]string) bool {
	if t.RewardID != "" {
		return event["reward_id"] == t.RewardID
	}
	return autocore.FiltersPass(t.Kind, t.Filters, event)
}

func (p *Pipeline) loadIndex(ctx context.Context, mctx *module.Context) *automation.TriggerIndex {
	if p.automations.Source == nil || mctx.Env.Trial() {
		return nil
	}
	if mctx.AutomationLoaded {
		return mctx.AutomationIndex
	}
	mctx.AutomationLoaded = true
	index, err := p.automations.Source.AutomationIndex(ctx, mctx.BroadcasterID)
	if err != nil {
		p.log.Warn("automations: load failed", module.BIDField(mctx.BroadcasterID), zap.Error(err))
		return nil
	}
	mctx.AutomationIndex = index
	return index
}

func (p *Pipeline) startAutomation(ctx context.Context, mctx *module.Context, m triggerMatch, emit module.Emit) {
	plan := m.plan
	auto := &plan.Automation
	id, err := utils.NewID()
	if err != nil {
		p.log.Warn("automations: run id failed", module.BIDField(mctx.BroadcasterID), zap.Error(err))
		return
	}
	p.ensureLocale(ctx, mctx)
	run := getRun()
	defer putRun(run)
	fillTriggeredRun(run, mctx, m)
	run.ID = id.String()
	if EventIdentity(&mctx.Env) == "" {
		run.Identity = ":" + auto.ID
	}
	p.runAutomation(ctx, run, emit)
}

func fillTriggeredRun(run *AutomationRun, mctx *module.Context, m triggerMatch) {
	*run = AutomationRun{
		Plan:          m.plan,
		BroadcasterID: mctx.BroadcasterID,
		Channel:       mctx.Env.BroadcasterUserID,
		Regress:       mctx.Regress,
		Locale:        mctx.Locale,
		Env:           &mctx.Env,
		Ctx:           mctx,
		Identity:      EventIdentity(&mctx.Env),
		Viewer:        triggerViewer(&mctx.Env, m.event),
		Args:          m.args,
		Event:         m.event,
		redemption:    m.redemption,
		Source:        string(m.plan.Automation.Definition.Trigger.Type),
	}
}

func triggerViewer(env *lane.Envelope, event map[string]string) Viewer {
	if env.Type == eventsub.ChatMessage {
		id, _ := strconv.ParseUint(env.ChatterUserID, 10, 64)
		return Viewer{ID: id, Login: env.ChatterUserLogin, Name: env.ChatterUserName}
	}
	id, _ := strconv.ParseUint(event["user_id"], 10, 64)
	return Viewer{ID: id, Login: event["login"], Name: event["user"]}
}
