// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/dbtest"
	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/enttest"
	"ItsBagelBot/app/db/modules/repository"
	"ItsBagelBot/internal/testdb"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func hueSetup(t *testing.T) (*ent.Client, *repository.HueCreds) {
	t.Helper()
	client := testdb.Open(t, "huecreds", func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
	creds := repository.NewHueCreds(client, dbtest.NewPacker(t))
	require.NoError(t, creds.Set(t.Context(), 1001, repository.HueConnection{RefreshToken: "refresh-1", AppKey: "app-key"}))
	return client, creds
}

func TestHueConnectionIsSealedToItsOwner(t *testing.T) {
	client, creds := hueSetup(t)
	ctx := t.Context()

	got, err := creds.Connection(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, repository.HueConnection{RefreshToken: "refresh-1", AppKey: "app-key"}, got)

	row := client.HueCredential.Query().OnlyX(ctx)
	assert.NotContains(t, string(row.ConnectionEnc), "refresh-1")
	client.HueCredential.Create().SetUserID(2002).SetConnectionEnc(row.ConnectionEnc).ExecX(ctx)
	_, err = creds.Connection(ctx, 2002)
	assert.Error(t, err, "a copied envelope must not open for another channel")
}

func TestHueConnectionRequiresBothSecrets(t *testing.T) {
	_, creds := hueSetup(t)
	for _, incomplete := range []repository.HueConnection{{AppKey: "app-key"}, {RefreshToken: "refresh"}} {
		assert.Error(t, creds.Set(t.Context(), 1001, incomplete))
	}
}

func TestHueRefreshOutcomesFollowTheStoredToken(t *testing.T) {
	healthy, broken := repository.HueStatus{Present: true}, repository.HueStatus{Present: true, NeedsReconnect: true}
	for _, tc := range []struct {
		name   string
		act    func(*testing.T, *repository.HueCreds) error
		fails  error
		token  string
		status repository.HueStatus
	}{
		{"rotation keeps the bridge key", func(t *testing.T, c *repository.HueCreds) error {
			return c.Rotate(t.Context(), 1001, "refresh-1", "refresh-2")
		}, nil, "refresh-2", healthy},
		{"rotation from an older token is refused", func(t *testing.T, c *repository.HueCreds) error {
			return c.Rotate(t.Context(), 1001, "refresh-0", "refresh-2")
		}, repository.ErrHueConnectionChanged, "refresh-1", healthy},
		{"dead token asks for a reconnect", func(t *testing.T, c *repository.HueCreds) error {
			return c.MarkDead(t.Context(), 1001, "refresh-1")
		}, nil, "refresh-1", broken},
		{"dead older token changes nothing", func(t *testing.T, c *repository.HueCreds) error {
			return c.MarkDead(t.Context(), 1001, "refresh-0")
		}, nil, "refresh-1", healthy},
		{"rotation clears the reconnect flag", func(t *testing.T, c *repository.HueCreds) error {
			require.NoError(t, c.MarkDead(t.Context(), 1001, "refresh-1"))
			return c.Rotate(t.Context(), 1001, "refresh-1", "refresh-2")
		}, nil, "refresh-2", healthy},
		{"signing in again clears the reconnect flag", func(t *testing.T, c *repository.HueCreds) error {
			require.NoError(t, c.MarkDead(t.Context(), 1001, "refresh-1"))
			return c.Set(t.Context(), 1001, repository.HueConnection{RefreshToken: "refresh-9", AppKey: "app-key"})
		}, nil, "refresh-9", healthy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, creds := hueSetup(t)
			assert.ErrorIs(t, tc.act(t, creds), tc.fails)
			got, err := creds.Connection(t.Context(), 1001)
			require.NoError(t, err)
			assert.Equal(t, repository.HueConnection{RefreshToken: tc.token, AppKey: "app-key"}, got)
			status, err := creds.Status(t.Context(), 1001)
			require.NoError(t, err)
			assert.Equal(t, tc.status, status)
		})
	}
}

func TestClearedHueConnectionIsAbsent(t *testing.T) {
	_, creds := hueSetup(t)
	ctx := t.Context()
	require.NoError(t, creds.Clear(ctx, 1001))
	require.NoError(t, creds.Clear(ctx, 1001))

	_, err := creds.Connection(ctx, 1001)
	assert.ErrorIs(t, err, repository.ErrNoHueConnection)
	assert.NoError(t, creds.MarkDead(ctx, 1001, "refresh-1"))
	status, err := creds.Status(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, repository.HueStatus{}, status)
}

func TestAccountDeletionTakesOnlyTheCapturedHueConnection(t *testing.T) {
	for _, tc := range []struct {
		name        string
		current     int64
		reconnected bool
		left        int
	}{
		{"deleted account", 0, false, 0},
		{"reconnected while deleting", 0, true, 1},
		{"account created again", 101, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _, repo := setup(t)
			ctx := t.Context()
			row := client.HueCredential.Create().SetUserID(1001).SetConnectionEnc([]byte("old")).SaveX(ctx)
			repo.SetAccountInstanceResolver(func(ctx context.Context, _ uint64) (int64, error) {
				if tc.reconnected {
					client.HueCredential.UpdateOneID(row.ID).SetConnectionEnc([]byte("new")).ExecX(ctx)
				}
				return tc.current, nil
			})
			require.NoError(t, repo.DeleteAccount(ctx, 1001, 100))
			assert.Equal(t, tc.left, client.HueCredential.Query().CountX(ctx))
		})
	}
}
