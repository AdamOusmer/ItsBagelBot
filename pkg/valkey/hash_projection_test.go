// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"testing"

	"ItsBagelBot/internal/valkeytest"
	"github.com/stretchr/testify/require"
)

func TestHashProjectionReadsOnceFromLocalReplica(t *testing.T) {
	ctx := t.Context()
	local := &countingClient{Client: valkeytest.Spawn(t)}
	client := &Client{Client: newFakeValkey(t).client, local: local}
	ref := HashField{Key: "projected", Field: "short"}
	section := HashProjection{RowPrefix: "row:", AliasPrefix: "alias:", Marker: "ready"}
	seed := HSetCmd(local, ref.Key,
		HashFieldValue{Field: "ready", Value: "1"},
		HashFieldValue{Field: "alias:short", Value: "full"},
		HashFieldValue{Field: "row:full", Value: "payload"},
	)
	require.NoError(t, local.Do(ctx, seed).Error())
	_, err := section.Read(ctx, client, ref)
	require.NoError(t, err)

	for _, tc := range []struct {
		aliasPrefix string
		name        string
		want        ProjectionRow
	}{
		{"alias:", "short", ProjectionRow{AliasTarget: "payload", Projected: true}},
		{"alias:", "full", ProjectionRow{Body: "payload", Projected: true}},
		{"alias:", "absent", ProjectionRow{Projected: true}},
		{"", "short", ProjectionRow{Projected: true}},
		{"", "full", ProjectionRow{Body: "payload", Projected: true}},
	} {
		ref.Field, section.AliasPrefix = tc.name, tc.aliasPrefix
		local.calls.Store(0)
		got, err := section.Read(ctx, client, ref)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
		require.EqualValues(t, 1, local.calls.Load())
	}
}
