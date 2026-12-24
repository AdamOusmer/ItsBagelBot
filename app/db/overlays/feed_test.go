// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"testing"
	"time"

	"ItsBagelBot/app/db/overlays/ent"
	"ItsBagelBot/app/db/overlays/ent/enttest"
	"ItsBagelBot/app/db/overlays/livefeed"
	"ItsBagelBot/app/db/overlays/repository"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/objectstore/objectstoretest"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestAccountDeletionClearsTheLiveFeedAfterTheOverlays(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cutoff time.Duration
		kept   int64
	}{
		{"deleted account", time.Minute, 0},
		{"account registered again", -time.Minute, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const owner, key = 1001, "ovf:{1001}:latest"
			valkey := valkeytest.Spawn(t)
			client := testdb.Open(t, testdb.Name(t.Name()), func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
			repo := repository.New(client, bustest.NewPublisher(), objectstoretest.NewMemory(), "https://cdn.itsbagelbot.com")
			_, _, err := repo.AddTemplate(t.Context(), owner, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
			require.NoError(t, err)
			require.NoError(t, valkey.Do(t.Context(), valkey.B().Set().Key(key).Value("cheer").Build()).Error())

			remove := deleteAccount(repo, &livefeed.Service{Client: valkey, Channels: repo})
			require.NoError(t, remove(t.Context(), owner, time.Now().Add(tc.cutoff)))

			kept, err := valkey.Do(t.Context(), valkey.B().Exists().Key(key).Build()).AsInt64()
			require.NoError(t, err)
			require.Equal(t, tc.kept, kept)
		})
	}
}
