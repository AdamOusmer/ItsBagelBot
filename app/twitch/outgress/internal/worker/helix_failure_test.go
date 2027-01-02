// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type deferredDelivery interface {
	ExpectedNack() bool
	RetryAfter() time.Duration
}

func markerFailure(t *testing.T, response scriptedResponse) deferredDelivery {
	t.Helper()
	w := pipelineWorker(t, &scriptedTransport{responses: []scriptedResponse{response}})
	err := testMessage{Type: "stream_marker", Payload: `{"description":"d"}`}.send(w)
	var deferred deferredDelivery
	require.True(t, errors.As(err, &deferred), "worker error: %v", err)
	return deferred
}

func TestRateLimitedJobIsAnExpectedNackCarryingTheReset(t *testing.T) {
	reset := strconv.FormatInt(time.Now().Add(30*time.Second).Unix(), 10)
	limited := markerFailure(t, scriptedResponse{status: http.StatusTooManyRequests, headers: http.Header{"Ratelimit-Reset": {reset}}})
	assert.True(t, limited.ExpectedNack())
	assert.InDelta(t, 30*time.Second, limited.RetryAfter(), float64(2*time.Second))

	headerless := markerFailure(t, scriptedResponse{status: http.StatusTooManyRequests})
	assert.InDelta(t, time.Second, headerless.RetryAfter(), float64(500*time.Millisecond))

	outage := markerFailure(t, scriptedResponse{status: http.StatusServiceUnavailable})
	assert.False(t, outage.ExpectedNack())
}

type grantsAfterReplies struct {
	fakeGrants
	chat    *scriptedTransport
	replies int
}

func (g *grantsAfterReplies) SetGrantState(ctx context.Context, broadcasterID string, state manage.GrantState) error {
	g.replies = g.chat.callCount()
	return g.fakeGrants.SetGrantState(ctx, broadcasterID, state)
}

func TestDeadBroadcasterGrantIsRecordedAfterTheReply(t *testing.T) {
	jobs := []struct {
		name, job string
		replies   int
	}{
		{"marker", `{"type":"stream_marker","broadcaster_id":"44322889","payload":{"description":"d"}}`, 1},
		{"title", `{"type":"channel_update","broadcaster_id":"44322889","payload":{"field":"title","value":"x"}}`, 1},
		{"redemption", `{"type":"redemption_update","broadcaster_id":"44322889","reward_id":"r","redemption_id":"x","status":"FULFILLED"}`, 0},
	}
	for _, tc := range jobs {
		t.Run(tc.name, func(t *testing.T) {
			rt := &scriptedTransport{}
			grants := &grantsAfterReplies{fakeGrants: fakeGrants{channel: manage.Channel{BroadcasterID: testBroadcaster}, found: true}, chat: rt}
			w := pipelineWorker(t, rt, withTwitch(newTwitch(rt, deadTokenSource)))
			w.grants = grants

			require.NoError(t, w.Process(bus.NewMessage(tc.name, []byte(tc.job))))

			assert.Equal(t, []manage.GrantState{manage.GrantDead}, grants.writes)
			assert.Equal(t, tc.replies, grants.replies)
		})
	}
}

func TestShoutoutLookupSpendsTheAppBucket(t *testing.T) {
	limiter := &scriptedLimiter{}
	rt := &scriptedTransport{responses: []scriptedResponse{{status: http.StatusOK, body: `{"data":[{"id":"12826","login":"somelogin"}]}`}}}

	require.NoError(t, testMessage{Type: "shoutout", To: "somelogin"}.send(pipelineWorker(t, rt, withLimiter(limiter))))

	spent := slices.DeleteFunc(limiter.keys(), func(key string) bool { return key != "ratelimit:helix:app" })
	assert.Len(t, spent, 2)
}
