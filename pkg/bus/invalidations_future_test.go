// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"testing"

	"ItsBagelBot/pkg/cache"
	"github.com/stretchr/testify/require"
)

func TestInvalidationAfterConfirmedFuture(t *testing.T) {
	failure := errors.New("unacknowledged")
	for _, tc := range []struct {
		name     string
		ctx      context.Context
		err      error
		expected []uint64
	}{
		{"success", t.Context(), nil, []uint64{7, 7}},
		{"failed", t.Context(), failure, []uint64{7, 7}},
		{"skipped", SkipInvalidation(t.Context()), nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ids []uint64
			var pub Publisher = invalidationPublisher{err: tc.err}
			for range 2 {
				h := NewInvalidations(nil, "", nil)
				h.Watch("data.users.changed", func(e cache.Event) { ids = append(ids, e.ID) })
				pub = h.Publisher(pub)
			}
			event := Publication{Subject: "data.users.changed", ID: "change", Payload: []byte(`{"user_id":7}`)}
			f, err := BeginConfirmed(tc.ctx, pub, event)
			require.NoError(t, err)
			require.Empty(t, ids)
			clear(event.Payload)
			require.ErrorIs(t, f.Await(tc.ctx), tc.err)
			require.Equal(t, tc.expected, ids)
		})
	}
}
