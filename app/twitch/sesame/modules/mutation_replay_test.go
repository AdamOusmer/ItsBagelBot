// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGambleReplayAcrossPodsSettlesOnce(t *testing.T) {
	client := valkeytest.Spawn(t)
	for msgID, wagerErr := range map[string]error{"answered-wager": nil, "unanswered-wager": context.DeadlineExceeded} {
		t.Run(msgID, func(t *testing.T) {
			fake := &fakeLoyalty{getPoints: 1000, wagerErr: wagerErr}
			c := loyaltyChat(viewer, "")
			c.Env.MsgID = msgID
			for range 2 {
				d := gambleDeps(fake, nil, nil)
				d.GambleRoll = pinnedRoll(1)
				d.Dedup = engine.NewEventDedup(idempotency.NewValkeyStore(client, "wager:", nil), "wager:", time.Hour, nil)
				runChat(t, Gamble(d), c, "!gamble 100")
				d.Dedup.Finish(t.Context())
			}
			require.Len(t, fake.wagers, 1)
		})
	}
}

func TestGoveeReplyReplayKeepsTheControlClaim(t *testing.T) {
	client := valkeytest.Spawn(t)
	gossip := goveeGossip(nil)
	c := eventCtx(eventInput{eventsub.RewardRedemption, goveePayload("rw-1", "blue"), goveeCfg})
	c.Env.EventID = "one-redemption"
	for range 2 {
		d := engine.Deps{Live: liveOnline.store(), Gossip: gossip}
		d.Dedup = engine.NewEventDedup(idempotency.NewValkeyStore(client, "lights:", nil), "lights:", time.Hour, nil)
		require.Len(t, runGovee(t, d, c), 2)
		d.Dedup.Finish(t.Context())
	}
	require.Len(t, gossip.calls, 1)
}

type unansweredSongQueue struct {
	*fakeSongQueue
}

func (q unansweredSongQueue) RetractOwn(ctx context.Context, id uint64, requester string) (engine.SongEntry, bool, error) {
	_, _, _ = q.fakeSongQueue.RetractOwn(ctx, id, requester)
	return engine.SongEntry{}, false, context.DeadlineExceeded
}

func (q unansweredSongQueue) RemoveAt(ctx context.Context, id uint64, position int) (engine.SongEntry, bool, error) {
	_, _, _ = q.fakeSongQueue.RemoveAt(ctx, id, position)
	return engine.SongEntry{}, false, context.DeadlineExceeded
}

func (unansweredSongQueue) Snapshot(context.Context, uint64, int) (engine.SongQueueSnapshot, error) {
	return engine.SongQueueSnapshot{}, context.DeadlineExceeded
}

func TestUnansweredSongQueueCommandActsOnceAndSaysSo(t *testing.T) {
	const unavailable = "@alice the music lookup is down right now, try again in a bit."
	first, second, third := entry("t1", "Human", "42", "alice"), entry("t2", "Mine", "7", "bob"), entry("t3", "Runaways", "42", "alice")
	for _, tc := range []struct {
		text, reply string
		playerCalls int
		queued      []engine.SongEntry
	}{
		{"!skip", "Skip sent to Spotify. The request queue will update when playback changes.", 2, []engine.SongEntry{first, second, third}},
		{"!sr remove 1", unavailable, 0, []engine.SongEntry{second, third}},
		{"!remove", unavailable, 0, []engine.SongEntry{first, second}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			store := &fakeSongQueue{up: []engine.SongEntry{first, second, third}}
			gossip := srSearchGossip()
			claims := loyaltyClaims{}
			c := chatCtx("42", "alice", "moderator")
			c.Env.MsgID = "chat-one"
			var replies []string
			for range 2 {
				d := songDeps(unansweredSongQueue{store}, gossip)
				d.Dedup = engine.NewEventDedup(claims, "", time.Hour, nil)
				replies = append(replies, texts(runChat(t, SongQueue(d), c, tc.text))...)
			}
			assert.Equal(t, []string{tc.reply}, replies)
			assert.Len(t, gossip.calls, tc.playerCalls)
			assert.Equal(t, tc.queued, store.up)
		})
	}
}
