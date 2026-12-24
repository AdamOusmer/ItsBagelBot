// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

func channelRecords(id string) []string {
	return []string{
		"automation:runs:{" + id + "}",
		"outgress:rewards:snapshot:" + id,
		"outgress:rewards:result:{" + id + "}:run",
		"alert:follow:" + id + ":77",
		"reauthScope:" + id + ":version",
		"gossip:fortnite:session:" + id,
		"gossip:mcsr:session:" + id,
		"gossip:mcsr:frame:preview:" + id + ":page",
		"mcsrwatch:due:watch:" + id,
		"mcsrwatch:due:pages:" + id,
	}
}

func storeRecords(t *testing.T, client valkey.Client, keys []string) {
	t.Helper()
	for _, key := range keys {
		require.NoError(t, client.Do(t.Context(), client.B().Set().Key(key).Value("record").Build()).Error())
	}
}

func storedRecords(t *testing.T, client valkey.Client, keys []string) int {
	t.Helper()
	count, err := client.Do(t.Context(), client.B().Exists().Key(keys...).Build()).AsInt64()
	require.NoError(t, err)
	return int(count)
}

func TestAccountDeletionClearsChannelRecordsUnlessTheAccountIsNewer(t *testing.T) {
	records := channelRecords("1001")
	others := append(channelRecords("10011"), "alert:follow:9:1001")
	for _, tc := range []struct {
		name       string
		registered int64
		kept       int
	}{
		{"deleted account", 100, 0},
		{"account registered again", 101, len(records)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testValkey(t)
			store := projection.NewStore(client)
			require.NoError(t, store.SetUser(t.Context(), 1001, projection.UserProjection{AccountCreatedAt: tc.registered, StateRevision: 1, Status: "paid", IsActive: true}))
			storeRecords(t, client, records)
			storeRecords(t, client, others)
			p := NewProjector(Deps{Store: store, Invalidations: bus.NewInvalidations(nil, "", nil), Log: zap.NewNop()})

			require.NoError(t, p.HandleUserDeleted(message(t, "delete-records", data.UserDeletedDTO{UserID: 1001, AccountCreatedAt: 100})))

			require.Equal(t, tc.kept, storedRecords(t, client, records))
			require.Equal(t, len(others), storedRecords(t, client, others))
		})
	}
}
