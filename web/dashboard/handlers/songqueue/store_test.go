// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"errors"
	"maps"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/domain/rpc/projection"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

type fakeBackend struct {
	enabled   bool
	configs   map[string]any
	staleRow  map[string]any
	rewards   []string
	player    gossiprpc.SpotifyPlayerReply
	status    spotifyrpc.RefreshTokenStatusReply
	statusErr error
	revision  int
}

func (f *fakeBackend) rows(configs map[string]any) []projection.ModuleView {
	raw, _ := codec.Marshal(configs)
	return []projection.ModuleView{{Name: "songqueue", IsEnabled: f.enabled, Configs: raw, Revision: f.revision}}
}

func (f *fakeBackend) ListModules(context.Context, string) ([]projection.ModuleView, error) {
	if f.staleRow != nil {
		return f.rows(f.staleRow), nil
	}
	return f.rows(f.configs), nil
}

func (f *fakeBackend) ListModulesForEditing(context.Context, string) ([]projection.ModuleView, error) {
	return f.rows(f.configs), nil
}

func (f *fakeBackend) PatchModule(_ context.Context, patch services.ModulePatch) (services.ModulePatchResult, error) {
	if patch.ExpectedRev != nil && *patch.ExpectedRev != f.revision {
		return services.ModulePatchResult{Conflict: true, Rev: f.revision}, nil
	}
	f.enabled = patch.IsEnabled
	for key, value := range patch.Partial {
		f.configs[key] = value
	}
	f.revision++
	return services.ModulePatchResult{Rev: f.revision}, nil
}

func (f *fakeBackend) SongqueueRewardCall(_ context.Context, verb string, _ manage.RewardRequest) (manage.RewardReply, error) {
	f.rewards = append(f.rewards, verb)
	return manage.RewardReply{Reward: &manage.Reward{ID: "rew-new", Title: "New Reward", Cost: 100}}, nil
}

func (f *fakeBackend) SongqueueEnsureOptionalEventSub(context.Context, string) error { return nil }

func (f *fakeBackend) SpotifyStatus(context.Context, string) (spotifyrpc.RefreshTokenStatusReply, error) {
	return f.status, f.statusErr
}

func (f *fakeBackend) SpotifyAppStatus(context.Context, string) (spotifyrpc.AppStatusReply, error) {
	return spotifyrpc.AppStatusReply{}, nil
}

func (f *fakeBackend) SpotifyExchange(context.Context, gossiprpc.Request) (gossiprpc.SpotifyExchangeReply, error) {
	return gossiprpc.SpotifyExchangeReply{AppAccepted: true}, nil
}

func (f *fakeBackend) SpotifyAppSet(context.Context, spotifyrpc.AppSetRequest) (spotifyrpc.RefreshTokenMutateReply, error) {
	return spotifyrpc.RefreshTokenMutateReply{}, nil
}

func (f *fakeBackend) SpotifyAppClear(context.Context, string) (spotifyrpc.RefreshTokenMutateReply, error) {
	return spotifyrpc.RefreshTokenMutateReply{}, nil
}

func (f *fakeBackend) SpotifyClear(context.Context, string) (spotifyrpc.RefreshTokenMutateReply, error) {
	return spotifyrpc.RefreshTokenMutateReply{}, nil
}

func (f *fakeBackend) SpotifyNext(context.Context, string) (gossiprpc.SpotifyPlayerReply, error) {
	return f.player, nil
}

func newBackend(configs map[string]any) *fakeBackend {
	return &fakeBackend{enabled: true, configs: configs}
}

func samePtr(got, want *int) bool {
	if got == nil || want == nil {
		return got == want
	}
	return *got == *want
}

func TestQueueLengthRoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		saved *int
		want  *int
	}{
		{"a saved length round trips", ptr(25), ptr(25)},
		{"no length is saved as unlimited", nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			backend := newBackend(map[string]any{"maxDepth": float64(100)})
			store := songqueue.NewStore(backend, "1")
			if _, err := store.SaveLimits(context.Background(), songqueue.Quotas{}, c.saved); err != nil {
				t.Fatal(err)
			}
			view, _ := store.Read(context.Background())
			if !samePtr(view.MaxDepth, c.want) {
				t.Errorf("maxDepth %v, want %v", view.MaxDepth, c.want)
			}
		})
	}
}

func TestLegacyLengthsRead(t *testing.T) {
	cases := []struct {
		name string
		raw  any
		want int
	}{
		{"a legacy string length", "10", 10},
		{"zero is unlimited", float64(0), 0},
		{"a missing length is unlimited", nil, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view, _ := songqueue.NewStore(newBackend(map[string]any{"maxDepth": c.raw}), "1").Read(context.Background())
			got := 0
			if view.MaxDepth != nil {
				got = *view.MaxDepth
			}
			if got != c.want {
				t.Errorf("maxDepth %d, want %d", got, c.want)
			}
		})
	}
}

func TestDisabledTriggersNormalizeAndSurviveLimitSaves(t *testing.T) {
	backend := newBackend(map[string]any{"maxDepth": float64(10)})
	store := songqueue.NewStore(backend, "1")
	ctx := context.Background()
	if _, err := store.SaveDisabledTriggers(ctx, " !SONG, bogus, sr "); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveLimits(ctx, songqueue.Quotas{}, ptr(20)); err != nil {
		t.Fatal(err)
	}
	if got := backend.configs["disabledTriggers"]; got != "song,sr" {
		t.Errorf("disabledTriggers %v, want song,sr", got)
	}
}

type disableDuringSave struct {
	*fakeBackend
	disabled   bool
	concurrent map[string]any
}

func (f *disableDuringSave) PatchModule(ctx context.Context, patch services.ModulePatch) (services.ModulePatchResult, error) {
	if !f.disabled {
		f.disabled = true
		f.enabled = false
		f.revision++
		maps.Copy(f.configs, f.concurrent)
	}
	return f.fakeBackend.PatchModule(ctx, patch)
}

func TestSettingsSaveKeepsConcurrentModuleDisable(t *testing.T) {
	cases := []struct {
		name string
		save func(context.Context, songqueue.Store) (songqueue.Result, error)
		kept func(songqueue.View) bool
	}{
		{"limits", func(ctx context.Context, s songqueue.Store) (songqueue.Result, error) {
			return s.SaveLimits(ctx, songqueue.Quotas{}, ptr(25))
		}, func(v songqueue.View) bool { return samePtr(v.MaxDepth, ptr(25)) }},
		{"disabled triggers", func(ctx context.Context, s songqueue.Store) (songqueue.Result, error) {
			return s.SaveDisabledTriggers(ctx, "song")
		}, func(v songqueue.View) bool { return v.DisabledTriggers == "song" }},
		{"chat requests", func(ctx context.Context, s songqueue.Store) (songqueue.Result, error) {
			return s.SaveSr(ctx, songqueue.SrConfig{Enabled: true, Perm: "vip"})
		}, func(v songqueue.View) bool { return v.Sr.Enabled && v.Sr.Perm == "vip" }},
		{"reward requests", func(ctx context.Context, s songqueue.Store) (songqueue.Result, error) {
			return s.SetRedeemPath(ctx, true, true)
		}, func(v songqueue.View) bool { return v.Redeem.Enabled && v.Redeem.AllowOffline }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend := &disableDuringSave{fakeBackend: newBackend(map[string]any{})}
			store := songqueue.NewStore(backend, "1")
			ctx := t.Context()
			if _, err := tc.save(ctx, store); err != nil {
				t.Fatal(err)
			}
			view, err := store.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if view.Enabled || !tc.kept(view) {
				t.Errorf("saved view = %+v", view)
			}
		})
	}
}

func TestFirstConnectPreservesChatSettingsSavedDuringConnect(t *testing.T) {
	backend := &disableDuringSave{fakeBackend: newBackend(map[string]any{}), concurrent: map[string]any{
		"sr": map[string]any{"enabled": false, "perm": "mod", "allowOffline": true},
	}}
	store := songqueue.NewStore(backend, "1")
	if _, err := store.EnableOnConnect(t.Context()); err != nil {
		t.Fatal(err)
	}
	view, err := store.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := songqueue.SrConfig{Perm: "mod", AllowOffline: true}
	if !view.Enabled || view.Sr != want {
		t.Errorf("saved view = %+v", view)
	}
}

func TestSavesIgnoreStaleCacheAndKeepSiblings(t *testing.T) {
	backend := newBackend(map[string]any{
		"disabledTriggers": "skip",
		"maxDepth":         float64(10),
		"sr":               map[string]any{"enabled": true, "perm": "everyone", "allowOffline": false},
		"redeem":           map[string]any{"enabled": true, "allowOffline": true, "rewardId": "r1"},
	})
	backend.staleRow = map[string]any{"redeem": map[string]any{"enabled": false, "allowOffline": false, "rewardId": ""}}
	store := songqueue.NewStore(backend, "1")
	ctx := context.Background()
	if _, err := store.SaveSr(ctx, songqueue.SrConfig{Enabled: true, Perm: "sub", AllowOffline: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetRedeemPath(ctx, true, true); err != nil {
		t.Fatal(err)
	}
	backend.staleRow = nil
	view, _ := store.Read(ctx)
	got := []any{view.Sr, view.Redeem.AllowOffline, view.Redeem.RewardID, *view.MaxDepth, view.DisabledTriggers}
	want := []any{songqueue.SrConfig{Enabled: true, Perm: "sub", AllowOffline: true}, true, "r1", 10, "skip"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("field %d is %v, want %v", i, got[i], want[i])
		}
	}
}

func TestEnableLimitsAndRewardKeepRedeemMetadata(t *testing.T) {
	backend := newBackend(map[string]any{
		"sr":     map[string]any{"enabled": true, "perm": "everyone", "allowOffline": true},
		"redeem": map[string]any{"enabled": true, "allowOffline": true, "rewardId": "r1", "onRedeem": "fulfill", "replyMessage": "old"},
	})
	store := songqueue.NewStore(backend, "1")
	ctx := context.Background()
	if _, err := store.SetEnabled(ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveLimits(ctx, songqueue.Quotas{}, ptr(5)); err != nil {
		t.Fatal(err)
	}
	draft := services.RewardCore{Title: "Reward", Cost: 50, Color: "#ff0000", OnRedeem: "leave", ReplyMessage: "queued {songqueue:track}"}
	if _, err := store.SaveReward(ctx, draft); err != nil {
		t.Fatal(err)
	}
	view, _ := store.Read(ctx)
	got := []any{view.Enabled, *view.MaxDepth, view.Sr.AllowOffline, view.Redeem.AllowOffline, view.Redeem.RewardID, view.Redeem.OnRedeem, view.Redeem.ReplyMessage}
	want := []any{false, 5, true, true, "rew-new", "leave", "queued {songqueue:track}"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("field %d is %v, want %v", i, got[i], want[i])
		}
	}
}

func TestSkipRefusesAGrantWithoutPlaybackControl(t *testing.T) {
	backend := newBackend(map[string]any{})
	backend.status = spotifyrpc.RefreshTokenStatusReply{Present: true, Scopes: []string{"user-read-playback-state"}}
	result, err := songqueue.NewStore(backend, "1").Skip(context.Background())
	if err != nil || !result.MissingSpotifyScope {
		t.Errorf("skip = %+v, %v; want a missing playback scope", result, err)
	}
}

func TestGrantLookupFailureIsUnknownNotDisconnected(t *testing.T) {
	backend := newBackend(map[string]any{})
	backend.statusErr = errors.New("timeout")
	grant := songqueue.NewStore(backend, "1").Grant(context.Background())
	if !grant.Unknown || grant.Connected {
		t.Errorf("grant = %+v; want unknown and not disconnected", grant)
	}
}

func TestRewardChangeDoesNotOverwriteConcurrentReplacement(t *testing.T) {
	for _, verb := range []string{"delete", "update"} {
		t.Run(verb, func(t *testing.T) {
			initial := newBackend(map[string]any{"redeem": map[string]any{"rewardId": "original"}})
			backend := &disableDuringSave{fakeBackend: initial, concurrent: map[string]any{
				"redeem": map[string]any{"rewardId": "replacement"},
			}}
			store := songqueue.NewStore(backend, "1")
			var err error
			if verb == "delete" {
				_, err = store.DeleteReward(t.Context())
			} else {
				_, err = store.SaveReward(t.Context(), services.RewardCore{Title: "Song", Cost: 50})
			}
			if rpc.CodeOf(err) != rpc.CodeConflict {
				t.Fatalf("expected a conflict, got %v", err)
			}
			view, _ := store.Read(t.Context())
			if view.Redeem.RewardID != "replacement" || len(initial.rewards) != 1 {
				t.Errorf("reward %q, Twitch requests %v", view.Redeem.RewardID, initial.rewards)
			}
		})
	}
}
