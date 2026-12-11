// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/projection"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/tmpl"

	"go.uber.org/zap"
)

type timerRun struct {
	ref     timerRef
	user    projection.User
	locale  string
	firedAt time.Time
}

func timerRunIdentity(ref timerRef, firedAt time.Time) string {
	return "timer:" + strconv.FormatUint(ref.broadcasterID, 10) + ":" + ref.id + ":" + strconv.FormatInt(firedAt.UnixNano(), 10)
}

func (p *Pipeline) timerChain(ctx context.Context, run timerRun, toks []tmpl.Token) autocore.Chain {
	regress := module.RegressStandard
	if run.user.Premium() {
		regress = module.RegressPremium
	}
	c := &module.Context{
		Regress:       regress,
		BroadcasterID: run.ref.broadcasterID,
		Locale:        run.locale,
		Env: lane.Envelope{
			BroadcasterUserID: strconv.FormatUint(run.ref.broadcasterID, 10),
			MsgID:             timerRunIdentity(run.ref, run.firedAt),
		},
	}
	chain := autocore.Chain{
		autocore.Pure{Locale: run.locale},
		p.chattersScope(c, toks),
	}
	if emotes, mounted := p.emotesScope(toks); mounted {
		chain = append(chain, emotes)
	}
	if channel, mounted := p.channelScope(ctx, c, toks); mounted {
		chain = append(chain, channel)
	}
	if mods, mounted := p.moduleScope(ctx, c, toks); mounted {
		chain = append(chain, mods)
	}
	if p.customFetch != nil {
		chain = append(chain, scope.External{
			Fetcher: urlFetches{p: p, run: commandRun{c: c, command: "timer:" + run.ref.id}},
			Max:     maxUrlFetchTokens,
		})
	}
	return p.namespaceChain(ctx, commandRun{c: c, command: "timer:" + run.ref.id}, toks, chain)
}

func (p *Pipeline) logTimerScopeFailure(ref timerRef) func(error) {
	return func(err error) {
		p.log.Warn("timer scope plan failed", module.BIDField(ref.broadcasterID), zap.String("timer_id", ref.id), zap.Error(err))
	}
}

func (p *Pipeline) expandTimerText(ctx context.Context, run timerRun, text string) string {
	r := textRender{
		lex:     tmpl.Lex,
		chainOf: func(toks []tmpl.Token) autocore.Chain { return p.timerChain(ctx, run, toks) },
		onErr:   p.logTimerScopeFailure(run.ref),
	}
	return r.expand(ctx, text)
}

func defangTimerSlashLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = autocore.TrimLeadingSlashSpace(line)
	}
	return strings.Join(lines, "\n")
}
