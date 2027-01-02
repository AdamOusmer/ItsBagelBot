// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type channelTotals map[string]int64

func (channelTotals) BumpBot(string, int64) {}

func (c channelTotals) BumpChannel(_ uint64, name string, delta int64) { c[name] += delta }

func (c channelTotals) redeemed() [2]int64 {
	return [2]int64{c[data.CounterRewardsRedeemed], c[data.CounterPointsRedeemed]}
}

func TestBagelRewardsAreCountedOncePerRedemption(t *testing.T) {
	received := time.Date(2026, 12, 23, 18, 5, 0, 0, time.UTC)
	client := valkeytest.Spawn(t)
	for name, tc := range map[string]struct {
		module, config string
		counted        bool
	}{
		"channel points page": {catalog.ModChannelpoints, rewardConfig(`{"id":"rw-1","action":"none"}`), true},
		"song request":        {catalog.ModSongqueue, songRedeemConfig("rw-1", ""), true},
		"lights":              {catalog.ModGovee, goveeCfg, true},
		"play queue":          {catalog.ModQueue, queueRewardConfig, true},
		"made elsewhere":      {catalog.ModChannelpoints, rewardConfig(`{"id":"rw-other","action":"none"}`), false},
	} {
		t.Run(name, func(t *testing.T) {
			totals, feed := channelTotals{}, captureActivity(t)
			d := songDeps(&fakeSongQueue{}, srSearchGossip())
			d.Live, d.Stats, d.Pub, d.Cooldown, d.Queue = liveOffline.store(), totals, bustest.NewPublisher(), engine.NoopCooldown{}, &fakeQueue{}
			d.Dedup = engine.NewEventDedup(idempotency.NewValkeyStore(client, name, nil), name, time.Hour, nil)
			d.Proj = &fakeProj{user: projection.User{IsActive: true, Status: "free"}, modules: []projection.ModuleView{{Name: tc.module, IsEnabled: true, Configs: []byte(tc.config)}}}
			p := engine.NewPipeline(d, engine.NewRegistry(zap.NewNop(), ChannelPoints(d), SongQueue(d), Govee(d), Queue(d)), engine.Config{OutgressStandard: "out"})
			env := lane.Envelope{
				Type: eventsub.RewardRedemption, Lane: "standard", MsgID: "redeem-1", EventID: "redeem-1", BroadcasterUserID: "2",
				ReceivedAt: received.Format(time.RFC3339), Event: []byte(redemptionPayload("9", "blue")),
			}
			for range 2 {
				processAlertEnvelope(t, p, env)
			}
			p.Close()

			if !tc.counted {
				assert.Zero(t, totals.redeemed())
				assert.Empty(t, feed.rows)
				return
			}
			assert.Equal(t, [2]int64{1, 500}, totals.redeemed())
			require.Len(t, feed.rows, 1)
			assert.True(t, received.Equal(feed.rows[0].At))
			feed.rows[0].At = time.Time{}
			assert.Equal(t, activity.Row{Kind: activity.KindReward, Text: "Say hi redeemed by @CoolViewer", Meta: "500 pts"}, feed.rows[0])
		})
	}
}
