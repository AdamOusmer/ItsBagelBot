// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"cmp"
	"context"
	"time"

	"ItsBagelBot/internal/domain/rpc/manage"

	"go.uber.org/zap"
)

const (
	chatDropRefresh = time.Minute
	chatDropUnknown = "unknown"
)

var repeatedTextDrops = map[string]bool{"msg_duplicate": true, "unique_mode": true}

type chatHealthStore interface {
	SetChatDrop(ctx context.Context, broadcasterID, code string) error
}

func (w *Worker) noteChatDelivery(ctx context.Context, broadcasterID string, result chatDeliveryResult) {
	if w.chatHealth == nil {
		return
	}
	ch, found := w.chatChannel(ctx, broadcasterID)
	if !found {
		return
	}
	if *result.IsSent {
		w.noteChatSent(ctx, ch)
		return
	}
	w.noteChatDropped(ctx, ch, cmp.Or(result.DropReason.Code, chatDropUnknown))
}

func (w *Worker) noteChatSent(ctx context.Context, ch manage.Channel) {
	if ch.ChatDropCode == "" {
		return
	}
	if ch.ChatDropCode == manage.ChatDropAutomodHeld && w.lane != LaneSystem {
		return
	}
	w.setChatDrop(ctx, ch.BroadcasterID, "")
}

func (w *Worker) noteChatDropped(ctx context.Context, ch manage.Channel, code string) {
	if repeatedTextDrops[code] {
		return
	}
	if ch.ChatDropCode == code && time.Since(ch.ChatDroppedAt) < chatDropRefresh {
		return
	}
	w.setChatDrop(ctx, ch.BroadcasterID, code)
	w.scheduleModStatus(ctx, ch.BroadcasterID, "")
}

func (w *Worker) setChatDrop(ctx context.Context, broadcasterID, code string) {
	if err := w.chatHealth.SetChatDrop(ctx, broadcasterID, code); err != nil {
		w.log.Warn("chat delivery state not saved", zap.String("broadcaster_id", broadcasterID), zap.Error(err))
	}
}
