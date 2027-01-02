// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfirmedFuturesPreserveAdmissionOrderAndIdentity(t *testing.T) {
	f := newBusFixture(t)
	t.Setenv("NATS_PUBLISH_WIRE", "atomic")
	pub := openPublisher(t, f.url)
	futures := make([]PublishFuture, 64)
	for i := range futures {
		future, err := BeginConfirmed(t.Context(), pub, Publication{Subject: publishBurstSubject,
			ID: fmt.Sprintf("ordered-%d", i), Payload: []byte(fmt.Sprint(i))})
		require.NoError(t, err)
		futures[i] = future
	}
	for _, future := range futures {
		require.NoError(t, future.Await(t.Context()))
	}
	info, err := f.js.StreamInfo(DataStream.Name)
	require.NoError(t, err)
	for i := range futures {
		msg, err := f.js.GetMsg(DataStream.Name, info.State.FirstSeq+uint64(i))
		require.NoError(t, err)
		require.Equal(t, []string{fmt.Sprint(i), fmt.Sprintf("ordered-%d", i)}, []string{string(msg.Data), msg.Header.Get(MessageIDHeader)})
	}
}

func TestConfirmedBatchDeduplicationIsScopedToOptedInPublications(t *testing.T) {
	for _, wire := range []string{"single", "atomic", "fast"} {
		t.Run(wire, func(t *testing.T) {
			f := newBusFixture(t)
			t.Setenv("NATS_PUBLISH_WIRE", wire)
			pub := openPublisher(t, f.url)
			ctx := WithPublishDeduplication(t.Context())
			first := Publication{Subject: publishBurstSubject, ID: wire + "-stable", Payload: []byte("first")}
			require.NoError(t, PublishConfirmed(ctx, pub, first))
			second := Publication{Subject: publishBurstSubject, ID: wire + "-fresh", Payload: []byte("second")}
			retry, err := BeginConfirmed(ctx, pub, first)
			require.NoError(t, err)
			next, err := BeginConfirmed(ctx, pub, second)
			require.NoError(t, err)
			require.NoError(t, retry.Await(t.Context()))
			require.NoError(t, next.Await(t.Context()))

			info, err := f.js.StreamInfo(DataStream.Name)
			require.NoError(t, err)
			require.EqualValues(t, 2, info.State.Msgs)
			for i, want := range []Publication{first, second} {
				stored, err := f.js.GetMsg(DataStream.Name, info.State.FirstSeq+uint64(i))
				require.NoError(t, err)
				require.Equal(t, want.ID, stored.Header.Get(MessageIDHeader))
				require.Equal(t, want.Payload, stored.Data)
			}

			require.NoError(t, PublishConfirmed(t.Context(), pub, first))
			require.EqualValues(t, 3, f.storedMessages(t, DataStream.Name))
		})
	}
}
