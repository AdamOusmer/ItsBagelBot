// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"

	"go.uber.org/zap"
)

func songqueueRedemption(d engine.Deps, log *zap.Logger, warn *cache.Keyed[string, bool]) module.EventHandler {
	return func(ctx context.Context, c *module.Context, emit module.Emit) error {
		qc, cfg, ev, ok := decodeSongqueueRedemption(d, c, log, warn)
		if !ok {
			return nil
		}
		ev.Claim(c)
		c.Redeemed.Settled = true
		r := songqueueRedeemRun{qc: qc, cfg: cfg, ev: ev, emit: emit}
		if defaultFulfillStatus(cfg.OnRedeem) == outgress.RedemptionFulfilled {
			r.qc.reward = &engine.SongReward{RewardID: ev.Reward.ID, RedemptionID: ev.ID}
		}
		if !cfg.Enabled {
			return r.beforeAdmissionRefund(ctx, i18n.T(r.qc.c.Locale, "songqueue.refund.off"))
		}
		if !qc.livePermits(ctx, cfg.AllowOffline) {
			return r.beforeAdmissionRefund(ctx, i18n.T(r.qc.c.Locale, "songqueue.refund.offline"))
		}
		return r.apply(ctx)
	}
}

func decodeSongqueueRedemption(d engine.Deps, c *module.Context, log *zap.Logger, warn *cache.Keyed[string, bool]) (songQueueCmd, songqueueRedeem, engine.RedemptionEvent, bool) {
	var none songQueueCmd
	qc, ok := newSongQueueCmd(d, c, log, warn)
	if !ok {
		return none, songqueueRedeem{}, engine.RedemptionEvent{}, false
	}
	cfg, bound := qc.redeemBinding()
	if !bound {
		return none, songqueueRedeem{}, engine.RedemptionEvent{}, false
	}
	ev, read := redemptionOf(c)
	if !read {
		return none, songqueueRedeem{}, ev, false
	}
	if ev.Reward.ID != cfg.RewardID {
		return none, songqueueRedeem{}, ev, false
	}
	return qc, cfg, ev, true
}

func (qc songQueueCmd) redeemBinding() (songqueueRedeem, bool) {
	if qc.cfg.Redeem == nil {
		return songqueueRedeem{}, false
	}
	if qc.cfg.Redeem.RewardID == "" {
		return songqueueRedeem{}, false
	}
	return *qc.cfg.Redeem, true
}

func redemptionOf(c *module.Context) (engine.RedemptionEvent, bool) {
	if len(c.Env.Event) == 0 {
		return engine.RedemptionEvent{}, false
	}
	var ev engine.RedemptionEvent
	if err := codec.Unmarshal(c.Env.Event, &ev); err != nil {
		return ev, false
	}
	return ev, true
}

type songqueueRedeemRun struct {
	qc   songQueueCmd
	cfg  songqueueRedeem
	ev   engine.RedemptionEvent
	emit module.Emit
}

func (r songqueueRedeemRun) apply(ctx context.Context) error {
	query := strings.TrimSpace(r.ev.UserInput)
	if query == "" {
		return r.beforeAdmissionRefund(ctx, i18n.T(r.qc.c.Locale, "songqueue.refund.empty"))
	}
	r.qc.c.Env.ChatterUserID = r.ev.UserID
	r.qc.c.Env.ChatterUserLogin = r.ev.UserLogin
	r.qc.c.Env.ChatterUserName = r.ev.UserName

	if r.qc.bannedRequester() {
		return r.beforeAdmissionRefund(ctx, r.withRefund(r.qc.render("", "songqueue.sr.banned")))
	}
	track, refusal := r.qc.requestableTrack(ctx, query)
	if refusal.refused() {
		return r.beforeAdmissionRefund(ctx, r.withRefund(refusal.text))
	}
	status := defaultFulfillStatus(r.cfg.OnRedeem)
	r.qc.allowOffline = r.cfg.AllowOffline
	pos, refusal, err := r.qc.addRequest(ctx, *track)
	if errors.Is(err, songqueue.ErrAdmissionUnknown) {
		return err
	}
	if err != nil {
		r.reject(err)
		return nil
	}
	if refusal.refused() {
		r.refund(r.withRefund(refusal.text))
		return nil
	}
	r.chat(renderSongqueueRedeemReply(songqueueRedeemReplyParams{
		locale: r.qc.c.Locale,
		text:   r.cfg.ReplyMessage,
		event:  r.ev,
		track:  track.Name,
		pos:    pos,
	}))
	if status != outgress.RedemptionFulfilled {
		emitRedemptionStatus(r.emit, r.ev, status)
	}
	return nil
}

func (r songqueueRedeemRun) beforeAdmissionRefund(ctx context.Context, reason string) error {
	if r.qc.reward != nil {
		pos, err := r.qc.store.ResolveAdmission(ctx, songqueue.AdmissionKey{Channel: r.qc.c.BroadcasterID, RequestID: r.qc.requestID()})
		if err != nil || pos > 0 {
			return err
		}
	}
	r.refund(reason)
	return nil
}

func (r songqueueRedeemRun) withRefund(reason string) string {
	return reason + " " + i18n.T(r.qc.c.Locale, "songqueue.refund.suffix")
}

func (r songqueueRedeemRun) refund(reason string) {
	r.chat(r.addressed(reason))
	r.ev.Refund(r.qc.c.Redeemed, r.emit)
}

func (r songqueueRedeemRun) addressed(reason string) string {
	// Rendered songqueue replies already open with the viewer's mention.
	if strings.HasPrefix(reason, "@") {
		return reason
	}
	user := strings.TrimPrefix(displayName(r.ev.UserName, r.ev.UserLogin), "@")
	return "@" + user + " " + reason
}

func (r songqueueRedeemRun) chat(text string) {
	r.emit(&module.Output{
		Type:          outgress.TypeChat,
		BroadcasterID: r.ev.BroadcasterUserID,
		Text:          text,
	})
}

const defaultSongqueueRedeemReply = "@{songqueue:user} queued {songqueue:track}, position #{songqueue:pos}."

type songqueueRedeemReplyParams struct {
	locale string
	text   string
	event  engine.RedemptionEvent
	track  string
	pos    int
}

func renderSongqueueRedeemReply(p songqueueRedeemReplyParams) string {
	text := p.text
	if strings.TrimSpace(text) == "" {
		text = defaultSongqueueRedeemReply
	}
	user := strings.TrimPrefix(displayName(p.event.UserName, p.event.UserLogin), "@")
	return module.KV(
		"user", user,
		"track", p.track,
		"input", sanitizeRewardInput(p.event.UserInput),
		"pos", strconv.Itoa(p.pos),
	).WithLocale(module.Locale(p.locale)).WithNamespace("songqueue").ExpandString(text)
}

func (r songqueueRedeemRun) reject(err error) {
	switch {
	case errors.Is(err, engine.ErrSongQuotaReached):
		r.refund(i18n.T(r.qc.c.Locale, "songqueue.refund.quota"))
	case errors.Is(err, engine.ErrSongQueueFull):
		r.refund(i18n.T(r.qc.c.Locale, "songqueue.refund.full"))
	default:
		r.qc.log.Warn("songqueue: redeem add failed", r.qc.c.BID(), zap.Error(err))
		r.refund(i18n.T(r.qc.c.Locale, "songqueue.refund.failed"))
	}
}
