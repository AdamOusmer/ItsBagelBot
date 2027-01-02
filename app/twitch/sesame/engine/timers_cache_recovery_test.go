// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
)

func TestTimerCachesRetryFailuresWithoutDeliveryWork(t *testing.T) {
	for _, cache := range []string{"flags", "rearm"} {
		t.Run(cache, func(t *testing.T) {
			config, err := codec.Marshal(timersConfig{Timers: []timerDef{{ID: "t1", Enabled: true, MinChatLines: 1, AllowOffline: true, Interval: 60}}})
			require.NoError(t, err)
			reader := &countingReader{fakeReader: fakeReader{modules: map[string]projection.ModuleView{catalog.ModTimers: {IsEnabled: true, Configs: config}}}}
			f := newGateStoreFixture(t, reader)
			err = errors.New("temporary dependency failure")
			reader.modErr = err
			f.store.live = fakeLive{err: err}
			read := func() chatFlags {
				if cache == "rearm" {
					f.store.throttledRearm(t.Context(), f.bid)
					return chatFlags{}
				}
				return f.store.chatFlags(t.Context(), f.bid)
			}
			read()
			reader.modErr = nil
			f.store.live = fakeLive{live: true}
			before := reader.moduleReads
			flags := read()
			require.Greater(t, reader.moduleReads, before)
			if cache == "flags" {
				require.Equal(t, chatFlags{gated: true, offline: true}, flags)
			}
		})
	}
}

type deadlineTimerReader struct {
	fakeReader
	deadline time.Time
}

func (r *deadlineTimerReader) Module(ctx context.Context, _ uint64, _ string) (projection.ModuleView, bool, error) {
	r.deadline, _ = ctx.Deadline()
	<-ctx.Done()
	return projection.ModuleView{}, false, ctx.Err()
}

func TestCountChatLineDetachesCancellationAndPreservesDeadline(t *testing.T) {
	reader := &deadlineTimerReader{}
	f := newGateStoreFixture(t, reader)
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
	deadline, _ := ctx.Deadline()
	cancel()
	f.store.countChatLine(ctx, f.bid, timerChatConfig{})
	require.WithinDuration(t, deadline, reader.deadline, time.Millisecond)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
}

type timerDeadlineProbe struct {
	context.Context
	calls int
}

func (p *timerDeadlineProbe) Deadline() (time.Time, bool) {
	p.calls++
	return p.Context.Deadline()
}

func TestCountChatLineSkipsInactiveWorkUntilInvalidated(t *testing.T) {
	f := newGateStoreFixture(t, fakeReader{})
	ctx := &timerDeadlineProbe{Context: t.Context()}
	f.store.countChatLine(ctx, f.bid, timerChatConfig{})
	require.Equal(t, 1, ctx.calls)
	f.store.countChatLine(ctx, f.bid, timerChatConfig{})
	require.Equal(t, 1, ctx.calls)

	f.store.flagsCache.Set(f.bid, chatFlags{offline: true})
	f.store.rearmThrottle.Set(f.bid, true)
	f.store.countChatLine(ctx, f.bid, timerChatConfig{})
	require.Equal(t, 1, ctx.calls)
	f.store.flagsCache.Invalidate(f.bid)
	f.store.countChatLine(ctx, f.bid, timerChatConfig{})
	require.Equal(t, 2, ctx.calls)
}

func TestTimerFlagsRetryAutomationOutage(t *testing.T) {
	for _, ordinary := range []bool{false, true} {
		views := automationOn()
		if ordinary {
			views[catalog.ModTimers] = projection.ModuleView{IsEnabled: true, Configs: []byte(`{"timers":[{"enabled":true,"minChatLines":1}]}`)}
		}
		fx := newRPCFixture(t, views)
		source := &fakeAutoSource{err: errors.New("automation projection unavailable")}
		fx.p.automations.Source = source
		store := timerStoreFor(t, fx)
		require.Equal(t, chatFlags{gated: ordinary}, store.chatFlags(t.Context(), fx.bid))
		source.err = nil
		source.list = append(source.list, chatAutomation("a1", "tick", "timer", `{"interval_s":60,"offline_ok":true}`))
		require.Equal(t, chatFlags{gated: ordinary, offline: true}, store.chatFlags(t.Context(), fx.bid))
	}
}

func TestProjectedTimerActivationBypassesStaleInactiveFlags(t *testing.T) {
	reader := &countingReader{}
	f := newGateStoreFixture(t, reader)
	f.store.flagsCache.Set(f.bid, chatFlags{})
	views := map[string]projection.ModuleView{catalog.ModTimers: {IsEnabled: true, Configs: []byte(`{"timers":[{"enabled":true,"minChatLines":1}]}`)}}
	f.store.countChatLine(t.Context(), f.bid, projectedChatFlags(views))
	require.Eventually(t, func() bool { return f.chatLogSize(t) == 1 }, 5*chatLineFlushInterval, 5*time.Millisecond)
	require.Zero(t, reader.moduleReads)
}
