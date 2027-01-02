// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/overlays/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const otherUserID = 1002

func overlayChanges(t *testing.T, pub *bustest.Publisher) []data.OverlayChangedDTO {
	t.Helper()
	var out []data.OverlayChangedDTO
	for _, msg := range pub.On(data.SubjectOverlayChanged) {
		var dto data.OverlayChangedDTO
		require.NoError(t, codec.Unmarshal(msg.Payload, &dto))
		out = append(out, dto)
	}
	return out
}

func configOf(t *testing.T, overlay overlaysrpc.Overlay) overlaysrpc.PoweredConfig {
	t.Helper()
	doc, err := overlays.Parse(overlay.Document)
	require.NoError(t, err)
	require.NotNil(t, doc.Config)
	return *doc.Config
}

func TestMigratePoweredKeepsTheExistingLink(t *testing.T) {
	pub, repo := setup(t)
	ctx := t.Context()
	legacy, err := repo.Get(ctx, userID)
	require.NoError(t, err)
	cfg := overlaysrpc.PoweredConfig{EveryMinutes: 30, ShowSeconds: 10, Directions: []overlaysrpc.Direction{overlaysrpc.DirectionLeft}, Align: overlaysrpc.AlignStart}
	_, err = repo.Save(ctx, userID, cfg, legacy.Revision)
	require.NoError(t, err)

	require.NoError(t, repo.MigratePowered(ctx))
	require.NoError(t, repo.MigratePowered(ctx))

	list, err := repo.ListOverlays(ctx, userID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	found, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(legacy.Token))
	require.NoError(t, err)
	assert.Equal(t, list[0], found)
	assert.Equal(t, [3]string{"system", "powered", "Powered by Bagel"}, [3]string{found.Kind, found.Template, found.Name})
	assert.Equal(t, cfg, configOf(t, found))
	assert.Empty(t, overlayChanges(t, pub), "the boot migration does not announce")
}

func TestPoweredLinkStaysDeletedAfterTheNextMigration(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove func(context.Context, *repository.Overlays, uint64) error
	}{
		{"overlay deleted", func(ctx context.Context, repo *repository.Overlays, id uint64) error {
			return repo.DeleteOverlay(ctx, userID, id)
		}},
		{"account deleted", func(ctx context.Context, repo *repository.Overlays, _ uint64) error {
			return repo.DeleteAccount(ctx, userID, time.Now().Add(time.Minute))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pub, repo := setup(t)
			ctx := t.Context()
			legacy, rotated, token := migrateAndRotate(t, repo)

			require.NoError(t, tc.remove(ctx, repo, rotated.ID))
			require.NoError(t, repo.MigratePowered(ctx))

			for _, link := range []string{legacy.Token, token} {
				_, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(link))
				require.ErrorIs(t, err, repository.ErrNotFound)
			}
			list, err := repo.ListOverlays(ctx, userID)
			require.NoError(t, err)
			assert.Empty(t, list)
			removed := data.PoweredOverlayChangedDTO{UserID: userID, PreviousToken: legacy.Token, Deleted: true, Overlay: &legacy}
			assert.Equal(t, []data.PoweredOverlayChangedDTO{{UserID: userID, Overlay: &legacy}, removed}, changes(t, pub))
		})
	}
}

func migrateAndRotate(t *testing.T, repo *repository.Overlays) (overlaysrpc.PoweredOverlay, overlaysrpc.Overlay, string) {
	t.Helper()
	ctx := t.Context()
	legacy, err := repo.Get(ctx, userID)
	require.NoError(t, err)
	require.NoError(t, repo.MigratePowered(ctx))
	migrated, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(legacy.Token))
	require.NoError(t, err)

	rotated, token, err := repo.RotateOverlay(ctx, userID, migrated.ID)
	require.NoError(t, err)
	require.NoError(t, repo.MigratePowered(ctx))
	list, err := repo.ListOverlays(ctx, userID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, overlaysrpc.HashToken(token), list[0].TokenHash)
	return legacy, rotated, token
}

func TestDeletingAnotherOverlayKeepsThePoweredRow(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	want, err := repo.Get(ctx, userID)
	require.NoError(t, err)
	songs, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "songqueue"})
	require.NoError(t, err)
	foreign, _, err := repo.AddTemplate(ctx, otherUserID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)

	require.NoError(t, repo.DeleteOverlay(ctx, userID, songs.ID))
	require.NoError(t, repo.DeleteOverlay(ctx, otherUserID, foreign.ID))

	kept, err := repo.Find(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, want, kept)
}

func TestAddTemplateIsOnePerUserAndTemplate(t *testing.T) {
	pub, repo := setup(t)
	ctx := t.Context()

	first, token, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)
	again, againToken, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)
	_, _, unknown := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "missing"})

	assert.Equal(t, first, again)
	assert.Equal(t, [2]bool{true, true}, [2]bool{token != "", againToken == ""})
	require.ErrorIs(t, unknown, repository.ErrUnknownTemplate)
	assert.Equal(t, overlaysrpc.HashToken(token), first.TokenHash)
	assert.Equal(t, []data.OverlayChangedDTO{{Overlay: first}}, overlayChanges(t, pub))
}

func TestRotateChangesTokenAndGeneration(t *testing.T) {
	pub, repo := setup(t)
	ctx := t.Context()
	created, oldToken, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)

	rotated, newToken, err := repo.RotateOverlay(ctx, userID, created.ID)
	require.NoError(t, err)

	assert.NotEqual(t, oldToken, newToken)
	assert.Equal(t, overlaysrpc.HashToken(newToken), rotated.TokenHash)
	assert.Greater(t, rotated.Generation, created.Generation)
	assert.Equal(t, created.Revision+1, rotated.Revision)
	_, err = repo.OverlayByHash(ctx, overlaysrpc.HashToken(oldToken))
	require.ErrorIs(t, err, repository.ErrNotFound)
	events := overlayChanges(t, pub)
	require.Len(t, events, 2)
	assert.Equal(t, data.OverlayChangedDTO{Overlay: rotated, PreviousTokenHash: created.TokenHash}, events[1])
}

func TestSaveOverlayChecksConfigAndRevision(t *testing.T) {
	fresh := func(t *testing.T) (*repository.Overlays, overlaysrpc.Overlay) {
		_, r := setup(t)
		created, _, err := r.AddTemplate(t.Context(), userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
		require.NoError(t, err)
		return r, created
	}
	valid := overlaysrpc.PoweredConfig{EveryMinutes: 45, ShowSeconds: 12, Directions: []overlaysrpc.Direction{overlaysrpc.DirectionTop}, Align: overlaysrpc.AlignCenter}
	invalid := valid
	invalid.EveryMinutes = 1
	for _, tc := range []struct {
		name     string
		cfg      overlaysrpc.PoweredConfig
		revision uint64
		want     error
	}{
		{"saved", valid, 1, nil},
		{"stale revision", valid, 7, repository.ErrRevisionConflict},
		{"invalid config", invalid, 1, repository.ErrInvalidConfig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, created := fresh(t)
			req := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: created.ID}, Config: tc.cfg, Revision: tc.revision}
			saved, err := r.SaveOverlay(t.Context(), userID, req)
			if tc.want != nil {
				require.ErrorIs(t, err, tc.want)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.cfg, configOf(t, saved))
		})
	}
}

func TestDeleteOverlayIsScopedToTheOwner(t *testing.T) {
	pub, repo := setup(t)
	ctx := t.Context()
	created, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)

	require.ErrorIs(t, repo.DeleteOverlay(ctx, otherUserID, created.ID), repository.ErrNotFound)
	require.NoError(t, repo.DeleteOverlay(ctx, userID, created.ID))

	_, err = repo.GetOverlay(ctx, userID, created.ID)
	require.ErrorIs(t, err, repository.ErrNotFound)
	events := overlayChanges(t, pub)
	require.Len(t, events, 2)
	assert.Equal(t, data.OverlayChangedDTO{Overlay: created, Deleted: true}, events[1])
}

func TestDeleteAccountHonorsTheCutoffForOverlays(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	created, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "powered"})
	require.NoError(t, err)
	createdAt := time.UnixMicro(created.CreatedAt)

	require.NoError(t, repo.DeleteAccount(ctx, userID, createdAt.Add(-time.Nanosecond)))
	_, err = repo.GetOverlay(ctx, userID, created.ID)
	require.NoError(t, err)

	require.NoError(t, repo.DeleteAccount(ctx, userID, createdAt))
	_, err = repo.GetOverlay(ctx, userID, created.ID)
	require.ErrorIs(t, err, repository.ErrNotFound)
}

func TestIndependentSongCopies(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	req := overlaysrpc.OverlayAddTemplateRequest{Template: "songqueue", Instance: true, Style: overlaysrpc.SongStyleFluid}
	first, token, err := repo.AddTemplate(ctx, userID, req)
	require.NoError(t, err)
	second, other, err := repo.AddTemplate(ctx, userID, req)
	require.NoError(t, err)
	require.NotEqual(t, token, other)
	require.NotEqual(t, first.ID, second.ID)

	cfg := overlaysrpc.SongsConfig{Style: overlaysrpc.SongStyleHalo, ProgressColor: "#234567"}
	save := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: first.ID}, Revision: first.Revision, Songs: cfg}
	_, err = repo.SaveOverlay(ctx, otherUserID, save)
	require.ErrorIs(t, err, repository.ErrNotFound)
	_, err = repo.SaveOverlay(ctx, userID, save)
	require.NoError(t, err)
	for _, test := range []struct {
		token string
		want  overlaysrpc.SongsConfig
	}{
		{token, cfg}, {other, overlaysrpc.SongsConfig{Style: req.Style, UpNext: true}},
	} {
		found, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(test.token))
		require.NoError(t, err)
		doc, err := overlays.Parse(found.Document)
		require.NoError(t, err)
		assert.Equal(t, test.want, *doc.Songs)
		assert.Equal(t, "songqueue", found.Template)
	}
}

func TestPoweredStyleOnExistingLink(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	req := overlaysrpc.OverlayAddTemplateRequest{Template: "powered", Instance: true, Style: "flare"}
	created, token, err := repo.AddTemplate(ctx, userID, req)
	require.NoError(t, err)
	doc, err := overlays.Parse(created.Document)
	require.NoError(t, err)
	assert.Equal(t, overlaysrpc.PoweredFlare, doc.Config.Style)

	cfg := *doc.Config
	cfg.Style = overlaysrpc.PoweredInk
	cfg.EveryMinutes = 36
	save := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: created.ID}, Revision: created.Revision, Config: cfg}
	_, err = repo.SaveOverlay(ctx, userID, save)
	require.NoError(t, err)
	found, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(token))
	require.NoError(t, err)
	updated, err := overlays.Parse(found.Document)
	require.NoError(t, err)
	assert.Equal(t, cfg, *updated.Config)

	req.Style = "deck"
	_, _, err = repo.AddTemplate(ctx, userID, req)
	require.ErrorIs(t, err, repository.ErrInvalidConfig)
}

func TestRankedLayoutsHaveIndependentSources(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	sources := map[string]string{}
	layouts := []string{"detailed", "compact", "minimal", "bastion"}
	for _, style := range layouts {
		req := overlaysrpc.OverlayAddTemplateRequest{Template: "mcsr", Instance: true, Style: overlaysrpc.SongStyle(style)}
		_, token, err := repo.AddTemplate(ctx, userID, req)
		require.NoError(t, err)
		sources[token] = style
	}
	require.Len(t, sources, len(layouts))
	for token, style := range sources {
		found, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(token))
		require.NoError(t, err)
		doc, err := overlays.Parse(found.Document)
		require.NoError(t, err)
		assert.Equal(t, style, doc.Widget.Settings["layout"])
	}
}

func TestPetIsOneOverlayPerChannel(t *testing.T) {
	_, repo := setup(t)
	ctx := t.Context()
	for _, tc := range []struct {
		name string
		req  overlaysrpc.OverlayAddTemplateRequest
	}{
		{"instance", overlaysrpc.OverlayAddTemplateRequest{Template: "pet", Instance: true}},
		{"style", overlaysrpc.OverlayAddTemplateRequest{Template: "pet", Style: "flare"}},
	} {
		_, _, err := repo.AddTemplate(ctx, userID, tc.req)
		require.ErrorIs(t, err, repository.ErrInvalidConfig, tc.name)
	}

	created, _, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: "pet"})
	require.NoError(t, err)
	found, err := repo.OverlayByOwner(ctx, userID, overlays.TemplatePet)
	require.NoError(t, err)
	assert.Equal(t, created, found)
	_, err = repo.OverlayByOwner(ctx, otherUserID, overlays.TemplatePet)
	require.ErrorIs(t, err, repository.ErrNotFound)

	save := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: created.ID}, Revision: created.Revision}
	_, err = repo.SaveOverlay(ctx, userID, save)
	require.ErrorIs(t, err, repository.ErrInvalidConfig)
}

func TestLiveWidgetLinkKeepsItsKindAndRevision(t *testing.T) {
	for _, kind := range []string{"chatbox", "mcsr"} {
		t.Run(kind, func(t *testing.T) { checkWidgetLink(t, kind) })
	}
}

func checkWidgetLink(t *testing.T, kind string) {
	settings := map[string]any{"moderationDelay": float64(5)}
	if kind == "mcsr" {
		settings = map[string]any{"layout": "minimal", "tint": true}
	}
	_, repo := setup(t)
	ctx := t.Context()
	created, token, err := repo.AddTemplate(ctx, userID, overlaysrpc.OverlayAddTemplateRequest{Template: kind, Instance: true})
	require.NoError(t, err)
	req := overlaysrpc.OverlaySaveRequest{OverlayRefRequest: overlaysrpc.OverlayRefRequest{ID: created.ID}, Revision: created.Revision,
		Widget: &overlaysrpc.WidgetConfig{Kind: kind, Settings: settings}}
	_, err = repo.SaveOverlay(ctx, userID, req)
	require.NoError(t, err)
	_, err = repo.SaveOverlay(ctx, userID, req)
	require.ErrorIs(t, err, repository.ErrRevisionConflict)

	found, err := repo.OverlayByHash(ctx, overlaysrpc.HashToken(token))
	require.NoError(t, err)
	doc, err := overlays.Parse(found.Document)
	require.NoError(t, err)
	assert.Equal(t, req.Widget, doc.Widget)

	req.Revision = found.Revision
	req.Widget.Kind = "powered"
	_, err = repo.SaveOverlay(ctx, userID, req)
	require.ErrorIs(t, err, repository.ErrInvalidConfig)
}
