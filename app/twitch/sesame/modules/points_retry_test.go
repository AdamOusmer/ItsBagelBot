// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type unansweredPoints struct {
	fakeLoyalty
}

func (s *unansweredPoints) BalanceAdjustViewer(ctx context.Context, a engine.BalanceAdjustment) (loyaltyrpc.Balance, bool, error) {
	_, _, _ = s.fakeLoyalty.BalanceAdjustViewer(ctx, a)
	return loyaltyrpc.Balance{}, false, context.DeadlineExceeded
}

func (s *unansweredPoints) BalanceTransfer(ctx context.Context, transfer engine.PointTransfer) (loyaltyrpc.Balance, bool, bool, error) {
	_, _, _, _ = s.fakeLoyalty.BalanceTransfer(ctx, transfer)
	return loyaltyrpc.Balance{}, false, false, context.DeadlineExceeded
}

func TestUnansweredPointsCommandMovesPointsOnceAndSaysSo(t *testing.T) {
	for _, verb := range []string{"add", "remove", "set", "give"} {
		t.Run(verb, func(t *testing.T) {
			store := &unansweredPoints{}
			claims := loyaltyClaims{}
			c := loyaltyChat(streamer, "")
			c.Env.MsgID = "chat-one"
			var replies []string
			for range 2 {
				m := Loyalty(engine.Deps{Loyalty: store, Dedup: engine.NewEventDedup(claims, "", time.Hour, nil), Log: zap.NewNop()})
				replies = append(replies, texts(runChat(t, m, c, "!points "+verb+" @receiver 100"))...)
			}
			assert.Equal(t, 1, len(store.adjusts)+len(store.transfers))
			assert.Equal(t, []string{"@coolviewer that didn't work, please try again."}, replies)
		})
	}
}
