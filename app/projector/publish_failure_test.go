// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestFoldsReturnAFailedInvalidationSoTheEventIsRedelivered(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	nc := bustest.NATS(t)
	p := NewProjector(Deps{Store: store, Owner: &fakeOwner{}, Invalidations: bus.NewInvalidations(nc, "cache", nil), Log: zap.NewNop()})
	nc.Close()

	tts := overlaysrpc.TtsOverlay{UserID: cloudOverlayUser, Settings: overlaysrpc.DefaultTtsSettings(), Generation: 2, Revision: 3, CreatedAt: 1}
	folds := []struct {
		name   string
		handle func(*bus.Message) error
		event  any
	}{
		{"automation", p.HandleAutomationChanged, data.AutomationChangedDTO{UserID: 21, ID: "a1"}},
		{"overlay", p.HandleOverlayChanged, data.OverlayChangedDTO{Overlay: cloudOverlay(1, "first")}},
		{"powered overlay", p.HandlePoweredOverlayChanged, data.PoweredOverlayChangedDTO{UserID: poweredUser, Overlay: poweredOverlay(1, "first")}},
		{"tts", p.handleTtsChanged, data.TtsOverlayChangedDTO{Overlay: tts}},
	}
	for _, fold := range folds {
		t.Run(fold.name, func(t *testing.T) {
			msg := message(t, fold.name, fold.event)
			require.ErrorIs(t, fold.handle(msg), nats.ErrConnectionClosed)
			require.ErrorIs(t, fold.handle(msg), nats.ErrConnectionClosed, "the redelivery folds again")
		})
	}
}
