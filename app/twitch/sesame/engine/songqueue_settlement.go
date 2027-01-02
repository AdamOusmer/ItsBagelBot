// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/valkey"
)

func (c AnnouncementConfig) ResolveSong(ctx context.Context, channel uint64, payment valkey.SongSettlement) error {
	ev := RedemptionEvent{ID: payment.RedemptionID, BroadcasterUserID: strconv.FormatUint(channel, 10)}
	ev.Reward.ID = payment.RewardID
	status := outgress.RedemptionCanceled
	if payment.Fulfill {
		status = outgress.RedemptionFulfilled
	}
	body, err := buildOutgress(ctx, c.Runtime, ev.Resolve(status))
	if err != nil {
		return err
	}
	return publishWithin(ctx, c.Pub, bus.Publication{Subject: c.subject(ctx, channel), ID: "song-redemption-" + payment.RedemptionID, Payload: body})
}
