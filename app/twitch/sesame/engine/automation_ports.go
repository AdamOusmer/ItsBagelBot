// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/internal/moderation"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/tmpl"

	"go.uber.org/zap"
)

type chatPort interface {
	prepareCommand(o module.Output) (module.Output, bool)
	appendChatLines(dst []module.Output, o module.Output) []module.Output
}

type subrunPort interface {
	runAutomation(ctx context.Context, run *AutomationRun, emit module.Emit)
	automationsLockedFor(ctx context.Context, broadcasterID uint64) bool
	detach(ctx context.Context, c continuation)
}

type scopePort interface {
	automationContext(ctx context.Context, run *AutomationRun) *module.Context
	namespaceModule(tok tmpl.Token) (module.Module, bool)
	commandChain(ctx context.Context, run commandRun, toks []tmpl.Token) autocore.Chain
}

type randPort interface {
	automationIntN(n int) int
}

type cooldownPort interface {
	claimCooldownWindows(ctx context.Context, broadcasterID uint64, windows []CooldownWindow) (bool, error)
	windowsLeft(ctx context.Context, broadcasterID uint64, windows []CooldownWindow) ([]time.Duration, error)
}

type speechPort interface {
	Premium(ctx context.Context, broadcasterID uint64) bool
	Allowed(ctx context.Context, broadcasterID uint64) (bool, error)
	Screen(ctx context.Context, subject SpeechSubject, in moderation.SpeechInput, policy moderation.SpeechPolicy) (string, bool, error)
	Publish(ctx context.Context, r SpeechRequest) error
}

type execObserver interface {
	enter(x *actionExec, s step)
	done(x *actionExec, s step, rec automationrpc.ActionRecord)
	checked(x *actionExec, cond *automation.PlannedCondition, pass bool) bool
	picked(x *actionExec, s step, branch int)
	path(x *actionExec, s step, branch int, entering bool)
	looped(x *actionExec, total int)
}

type execPorts struct {
	obs       execObserver
	chat      chatPort
	runs      subrunPort
	scope     scopePort
	rand      randPort
	cooldowns cooldownPort
	dedup     *EventDedup
	speech    speechPort

	gossip        GossipCaller
	loyalty       LoyaltyStore
	live          IsLiveChecker
	accounts      TwitchAccountLookup
	followage     FollowageLookup
	accountAge    AccountAgeLookup
	streamInfo    StreamInfoLookup
	source        AutomationSource
	variables     autocore.VariableStore
	longCooldowns LongCooldownStore
	countdowns    CountdownStore
	runtime       channelruntime.Reader
	segment       time.Duration
	log           *zap.Logger
	clock         func() time.Time
}

func (p *execPorts) now() time.Time {
	if p.clock == nil {
		return time.Now()
	}
	return p.clock()
}

func (p *Pipeline) ports() execPorts {
	ports := execPorts{
		chat: p, runs: p, scope: p, rand: p, dedup: p.dedup, speech: &p.speech,

		gossip: p.gossip, loyalty: p.loyalty, live: p.live, accounts: p.accounts,
		followage: p.followage, accountAge: p.accountAge, streamInfo: p.streamInfo,
		source: p.automations.Source, variables: p.automations.Variables,
		longCooldowns: p.automations.LongCooldowns, countdowns: p.automations.Countdowns,
		segment: p.autoSegment, log: p.log,
	}
	if p.runtime != nil {
		ports.runtime = p.runtime
	}
	if p.cooldown != nil {
		ports.cooldowns = p
	}
	return ports
}
