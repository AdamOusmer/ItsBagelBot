// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/db/overlays/repository"
	"ItsBagelBot/internal/analytics/analyticstest"
	catalog "ItsBagelBot/internal/domain/analytics"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func usageCapture(t *testing.T, repo *repository.Overlays) *analyticstest.Capture {
	t.Helper()
	capture := analyticstest.New(t)
	capture.Recorder.Register(map[catalog.Kind][]string{catalog.KindOverlayVariant: repository.UsageVariants()})
	repo.SetAnalytics(capture.Recorder)
	return capture
}

func TestOverlayInstallsCountAddsRestylesAndRemoves(t *testing.T) {
	_, repo := setup(t)
	capture := usageCapture(t, repo)
	ctx := t.Context()
	powered, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)
	songs, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "songqueue"})
	require.NoError(t, err)
	_, _, err = repo.AddStarter(ctx, userID, "alerts")
	require.NoError(t, err)

	restyle := overlaysrpc.OverlaySaveRequest{
		OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: songs.ID}, Revision: songs.Revision,
		Songs: overlaysrpc.SongsConfig{Style: overlaysrpc.SongStyleStrip, UpNext: true},
	}
	_, err = repo.SaveOverlay(ctx, userID, restyle)
	require.NoError(t, err)
	unchanged := overlaysrpc.OverlaySaveRequest{
		OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: powered.ID}, Revision: powered.Revision,
		Config: overlaysrpc.DefaultPoweredConfig(),
	}
	saved, err := repo.SaveOverlay(ctx, userID, unchanged)
	require.NoError(t, err)
	rebadge := unchanged
	rebadge.Revision = saved.Revision
	rebadge.Config.Style = overlaysrpc.PoweredTide
	_, err = repo.SaveOverlay(ctx, userID, rebadge)
	require.NoError(t, err)
	require.NoError(t, repo.DeleteOverlay(ctx, userID, powered.ID))

	require.Equal(t, map[string]int64{
		"overlay.adds|system|powered|classic":     1,
		"overlay.adds|system|songqueue|glass":     1,
		"overlay.adds|custom|custom|alerts":       1,
		"overlay.restyles|system|songqueue|strip": 1,
		"overlay.restyles|system|powered|tide":    1,
		"overlay.removes|system|powered|tide":     1,
	}, capture.Counters())
}

func TestUsageNoticesRecordStreamCounters(t *testing.T) {
	_, repo := setup(t)
	capture := usageCapture(t, repo)
	nc := testnats.Connect(t)
	usage, err := bus.QueueSubscribeCore(t.Context(), bus.CoreQueue{
		URL: nc.ConnectedUrl(), Subject: overlaysrpc.UsageSubject, Queue: overlaysrpc.UsageQueue,
		Connect: func(url string) (*nats.Conn, error) { return nats.Connect(url, nats.PermissionErrOnSubscribe(true)) },
	}, repo.RecordUsage)
	require.NoError(t, err)
	defer usage.Close()
	require.Eventually(t, usage.Ready, 5*time.Second, time.Millisecond)

	songs := overlaysrpc.Usage{Section: overlaysrpc.SectionSystem, Kind: overlaysrpc.UsageSongs, Variant: "glass"}
	tts := overlaysrpc.Usage{Section: overlaysrpc.SectionTTS, Kind: overlaysrpc.UsageTTS, Variant: overlaysrpc.NoVariant}
	unknown := overlaysrpc.Usage{Section: overlaysrpc.SectionSystem, Kind: overlaysrpc.UsageSongs, Variant: "vinyl"}
	for _, notice := range []overlaysrpc.UsageNotice{
		{Event: overlaysrpc.UsageOpened, UserID: 7, Usage: songs},
		{Event: overlaysrpc.UsageActive, UserID: 7, Usage: songs, Seconds: 15},
		{Event: overlaysrpc.UsageActive, UserID: 7, Usage: songs, Seconds: 15},
		{Event: overlaysrpc.UsageClosed, UserID: 7, Usage: songs},
		{Event: overlaysrpc.UsageOpened, UserID: 8, Usage: tts},
		{Event: overlaysrpc.UsageShown, UserID: 8, Usage: tts},
		{Event: overlaysrpc.UsageOpened, UserID: 9, Usage: unknown},
		{Event: "paused", UserID: 9, Usage: songs},
	} {
		payload, err := codec.Marshal(notice)
		require.NoError(t, err)
		require.NoError(t, nc.Publish(overlaysrpc.UsageSubject, payload))
	}
	require.NoError(t, nc.Flush())

	want := map[string]int64{
		"overlay.opens|system|songqueue|glass":   1,
		"overlay.seconds|system|songqueue|glass": 30,
		"overlay.closes|system|songqueue|glass":  1,
		"overlay.opens|tts|tts|-":                1,
		"overlay.shows|tts|tts|-":                1,
	}
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Equal(c, want, capture.Counters())
	}, 5*time.Second, 20*time.Millisecond)
}
