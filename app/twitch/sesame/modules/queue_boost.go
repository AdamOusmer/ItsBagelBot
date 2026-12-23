// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strconv"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/playqueue"

	"go.uber.org/zap"
)

func (h queueHost) speakFor(viewer lane.Mention) queueHost {
	speaker := *h.c
	speaker.Env.BroadcasterUserID = strconv.FormatUint(h.c.BroadcasterID, 10)
	speaker.Env.ChatterUserID, speaker.Env.ChatterUserLogin, speaker.Env.ChatterUserName = viewer.UserID, viewer.UserLogin, viewer.UserName
	h.c = &speaker
	return h
}

var queueBoostAnswers = map[playqueue.BoostOutcome]replyKey{
	playqueue.BoostAbsent: "queue.boost.absent",
	playqueue.BoostFirst:  "queue.boost.first",
}

func (h queueHost) boostAnswer(result playqueue.BoostResult) string {
	if result.Outcome == playqueue.BoostMoved {
		return h.render(h.cfg.BoostMessage, "queue.boost.ok", "pos", i64(result.Position))
	}
	return h.render("", queueBoostAnswers[result.Outcome])
}

func (h queueHost) rewards(id string) bool { return id != "" && id == h.cfg.RewardID }

func (h queueHost) redeemed(ctx context.Context, emit module.Emit) error {
	ev, read := redemptionOf(h.c)
	if !read || !h.rewards(ev.Reward.ID) {
		return nil
	}
	ev.Claim(h.c)
	h = h.speakFor(lane.Mention{UserID: ev.UserID, UserLogin: ev.UserLogin, UserName: ev.UserName})
	answer, status := h.spendReward(ctx)
	h.say(emit, answer)
	emitRedemptionStatus(emit, ev, status)
	return nil
}

func (h queueHost) spendReward(ctx context.Context) (answer, status string) {
	if h.cfg.Blocks(h.viewer()) {
		return h.render("", "queue.join.blocked"), outgress.RedemptionCanceled
	}
	result, err := h.d.Queue.Boost(ctx, h.c.BroadcasterID, playqueue.BoostRequest{Viewer: h.viewer(), Now: h.now})
	if err != nil {
		h.d.Log.Warn("queue: reward boost failed", h.c.BID(), zap.Error(err))
		return h.render("", "queue.boost.failed"), outgress.RedemptionCanceled
	}
	if result.Outcome == playqueue.BoostMoved {
		return h.boostAnswer(result), outgress.RedemptionFulfilled
	}
	return h.boostAnswer(result), outgress.RedemptionCanceled
}

func (h queueHost) streamStarted(ctx context.Context, _ module.Emit) error {
	return h.d.Queue.StartStream(ctx, h.c.BroadcasterID)
}
