// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"cmp"
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/idempotency"
)

type RedemptionEvent struct {
	ID                   string `json:"id"`
	BroadcasterUserID    string `json:"broadcaster_user_id"`
	BroadcasterUserLogin string `json:"broadcaster_user_login"`
	UserID               string `json:"user_id"`
	UserName             string `json:"user_name"`
	UserLogin            string `json:"user_login"`
	UserInput            string `json:"user_input"`
	Reward               struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Cost  int    `json:"cost"`
	} `json:"reward"`
}

func (e RedemptionEvent) Resolve(status string) *module.Output {
	return &module.Output{
		Type:          outgress.TypeRedemptionUpdate,
		BroadcasterID: e.BroadcasterUserID,
		RewardID:      e.Reward.ID,
		RedemptionID:  e.ID,
		Status:        status,
	}
}

func (e RedemptionEvent) Claim(c *module.Context) {
	if c.Redeemed == nil {
		c.Redeemed = &module.Redemption{Reward: e.Reward.Title, Viewer: cmp.Or(e.UserName, e.UserLogin), Points: int64(e.Reward.Cost)}
	}
}

func (e RedemptionEvent) Refund(redeemed *module.Redemption, emit module.Emit) {
	redeemed.Refunded = true
	emit(e.Resolve(outgress.RedemptionCanceled))
}

func (p *Pipeline) recordRedemption(ctx context.Context, c *module.Context) {
	if c.Redeemed == nil {
		return
	}
	redeemed := *c.Redeemed
	err := p.dedup.Effect(ctx, EffectRef{Identity: EventIdentity(&c.Env), Effect: effectRedeem}, func(ctx context.Context) error {
		if p.stats != nil {
			p.stats.record(ctx, func() { p.stats.countRedeemed(c.BroadcasterID, redeemed.Points) })
		}
		activity.Emit(ctx, c.Env.BroadcasterUserID, activity.Row{
			Kind: activity.KindReward,
			Text: fmt.Sprintf(i18n.T(c.Locale, "activity.reward.redeemed"), redeemed.Reward, redeemed.Viewer),
			Meta: fmt.Sprintf(i18n.T(c.Locale, "activity.reward.points"), redeemed.Points),
			At:   time.UnixMilli(c.EventVersion()),
		})
		return nil
	})
	idempotency.Fail(ctx, err)
}

type redemptionSettlement struct {
	Event    RedemptionEvent `json:"event"`
	OnRedeem string          `json:"on_redeem,omitempty"`
	Shared   bool            `json:"shared,omitempty"`
	open     *atomic.Int32
}

func (s *redemptionSettlement) lastRefusal() bool {
	if s.open == nil {
		return !s.Shared
	}
	return s.open.Add(-1) == 0
}

func (s *redemptionSettlement) saved() *redemptionSettlement {
	if s == nil {
		return nil
	}
	return &redemptionSettlement{Event: s.Event, OnRedeem: s.OnRedeem, Shared: s.open.Load() > 1}
}

func matchedRedemption(t *automation.CompiledTrigger, raw codec.RawMessage) *redemptionSettlement {
	if t.Plan.Automation.Definition.Trigger.Type != automation.TriggerReward {
		return nil
	}
	var ev RedemptionEvent
	if err := codec.Unmarshal(raw, &ev); err != nil || ev.ID == "" {
		return nil
	}
	return &redemptionSettlement{Event: ev, OnRedeem: t.OnRedeem}
}

func (m triggerMatch) claimReward(c *module.Context, t *automation.CompiledTrigger) {
	if t.RewardID != "" && m.redemption != nil {
		m.redemption.Event.Claim(c)
	}
}

func (run *AutomationRun) settleRedemption(admitted bool, emit module.Emit) {
	redemption := run.redemption
	run.redemption = nil
	if redemption == nil {
		return
	}
	var status string
	switch {
	case admitted:
		status, _ = outgress.RedeemStatus(redemption.OnRedeem)
	case redemption.lastRefusal():
		status = outgress.RedemptionCanceled
	}
	if status != "" {
		emit(redemption.Event.Resolve(status))
	}
}

func (run *AutomationRun) refundIfRefused(emit module.Emit) {
	if run.Record.Outcome != outcomeDeferred {
		run.settleRedemption(false, emit)
	}
}

func shareRedemption(matches []triggerMatch, settled bool) {
	open := new(atomic.Int32)
	if settled {
		open.Add(1)
	}
	for _, m := range matches {
		if m.redemption != nil {
			m.redemption.open = open
			open.Add(1)
		}
	}
}
