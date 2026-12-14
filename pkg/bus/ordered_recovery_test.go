// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"testing"
	"time"

	jsapi "github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
)

type orderedStatus struct {
	jsapi.Consumer
	current jsapi.ConsumerInfo
}

func (s *orderedStatus) Info(ctx context.Context) (*jsapi.ConsumerInfo, error) {
	return &s.current, ctx.Err()
}

type pinRecorder struct {
	jsapi.Stream
	released []string
}

func (r *pinRecorder) UnpinConsumer(_ context.Context, name, group string) error {
	r.released = append(r.released, name+"/"+group)
	return nil
}

func TestOrderedShutdownOnlyReleasesOwnedPin(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name, owner      string
		created, started time.Time
		want             []string
	}{
		{"owner", "local", now, now, []string{"lane/ordered"}},
		{"peer", "other", now, now, nil},
		{"replaced", "local", now.Add(time.Second), now, nil},
		{"expired", "local", now, now.Add(-orderedPinnedTTL), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := &orderedStatus{}
			status.current.Name = "lane"
			status.current.Created = tc.created
			status.current.PriorityGroups = []jsapi.PriorityGroupState{{Group: orderedPriorityGroup, PinnedClientID: tc.owner}}
			lane := orderedLane{consumer: status, name: "lane", pinID: "local", bound: now, lastPull: tc.started}
			stream := new(pinRecorder)
			require.NoError(t, lane.unpin(t.Context(), stream))
			require.Equal(t, tc.want, stream.released)
		})
	}
}

func TestOrderedEmptyFetchKeepsUnconfirmedAckUnhealthy(t *testing.T) {
	status := &orderedStatus{}
	lane := orderedLane{consumer: status, uncertainAck: 42}
	status.current.AckFloor.Stream = 41
	require.ErrorIs(t, lane.checkAck(t.Context()), errOrderedUnresolved)
	status.current.AckFloor.Stream = 42
	require.NoError(t, lane.checkAck(t.Context()))
	require.Zero(t, lane.uncertainAck)
}
