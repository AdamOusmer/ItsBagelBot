// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"io"
	"net/http"

	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

type chatDeliveryKey struct{}

type chatDelivery struct{ sent bool }

type chatDeliveryResult struct {
	IsSent     *bool `json:"is_sent"`
	DropReason struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"drop_reason"`
}

func (w *Worker) recordChatResult(ctx context.Context, payload *outgress.Message, res *http.Response) {
	if payload.Type != outgress.TypeChat || res.StatusCode != http.StatusOK {
		return
	}
	result, ok := readChatDelivery(res.Body)
	if !ok || result.IsSent == nil {
		return
	}
	if delivery, ok := ctx.Value(chatDeliveryKey{}).(*chatDelivery); ok {
		delivery.sent = *result.IsSent
	}
	w.noteChatDelivery(ctx, payload.BroadcasterID, result)
	if !*result.IsSent {
		w.analytics.Count(catalog.OutgressDropped, "chat", "chat_dropped")
		w.log.Warn("twitch dropped chat message",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("drop_code", result.DropReason.Code),
			zap.String("drop_reason", result.DropReason.Message))
	}
}

func readChatDelivery(r io.Reader) (chatDeliveryResult, bool) {
	var reply struct {
		Data []chatDeliveryResult `json:"data"`
	}
	body, err := io.ReadAll(io.LimitReader(r, maxResponseDrain))
	if err != nil || codec.Unmarshal(body, &reply) != nil {
		return chatDeliveryResult{}, false
	}
	if len(reply.Data) == 0 {
		return chatDeliveryResult{}, false
	}
	return reply.Data[0], true
}
