// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/domain/rpc/projection"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
	"ItsBagelBot/web/dashboard/services"
)

type fakeBackend struct {
	enabled   bool
	configs   map[string]any
	staleRow  map[string]any
	rewards   []string
	remote    manage.Reward
	sent      *manage.Reward
	player    gossiprpc.SpotifyPlayerReply
	status    spotifyrpc.RefreshTokenStatusReply
	statusErr error
	conflict  bool
	patchErr  error
	revision  int
	patches   []services.ModulePatch
	onReward  func()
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
	f.patches = append(f.patches, patch)
	if f.conflict || f.patchErr != nil {
		return services.ModulePatchResult{Conflict: f.conflict}, f.patchErr
	}
	f.enabled = patch.IsEnabled
	for key, value := range patch.Partial {
		f.configs[key] = value
	}
	return services.ModulePatchResult{}, nil
}

func (f *fakeBackend) SaveDisabledTriggers(context.Context, string, string, services.TriggerEdit) (services.SavedTriggers, error) {
	return services.SavedTriggers{}, errors.New("unexpected command switch")
}

func (f *fakeBackend) SongqueueRewardCall(_ context.Context, verb string, request manage.RewardRequest) (manage.RewardReply, error) {
	if verb == "list" {
		return manage.RewardReply{Rewards: []manage.Reward{f.remote}}, nil
	}
	f.rewards, f.sent = append(f.rewards, verb), request.Reward
	if f.onReward != nil {
		f.onReward()
	}
	return manage.RewardReply{Reward: &manage.Reward{ID: "rew-new", Title: "New Reward", Cost: 100}}, nil
}

func (f *fakeBackend) LiveRewards(context.Context, string) services.LiveRewards {
	return services.LiveRewards{services.RewardID(f.remote.ID): f.remote}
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

func (f *fakeBackend) RemoveSongRequests(context.Context, gossiprpc.SpotifyUnqueueRequest) (int, error) {
	return 0, errors.New("unexpected request removal")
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
			if _, err := store.SaveLimits(context.Background(), nil, songqueue.Limits{MaxDepth: c.saved}); err != nil {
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
	if _, err := store.SaveSr(ctx, nil, songqueue.SrConfig{Enabled: true, Perm: "sub", AllowOffline: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetRedeemPath(ctx, nil, true, true); err != nil {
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
	if _, err := store.SaveLimits(ctx, nil, songqueue.Limits{MaxDepth: ptr(5)}); err != nil {
		t.Fatal(err)
	}
	draft := services.RewardCore{Title: "Reward", Cost: 50, Color: "#ff0000", OnRedeem: "leave", ReplyMessage: "queued {songqueue:track}"}
	if _, err := store.SaveReward(ctx, nil, draft); err != nil {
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

type saveAnswer struct {
	result songqueue.Result
	err    error
}

var (
	savedAnswer   = saveAnswer{result: songqueue.Result{OK: true}}
	refusedAnswer = saveAnswer{err: rpc.Refusal("module settings changed", rpc.CodeConflict)}
)

var songSaves = []struct {
	name    string
	save    func(context.Context, songqueue.Store) (songqueue.Result, error)
	want    services.ModulePatch
	refused saveAnswer
}{
	{"switching song requests off", func(ctx context.Context, store songqueue.Store) (songqueue.Result, error) {
		return store.SetEnabled(ctx, false)
	}, services.ModulePatch{UserID: "1", Name: "songqueue", Partial: map[string]any{}}, refusedAnswer},
	{"saving the redeem path", func(ctx context.Context, store songqueue.Store) (songqueue.Result, error) {
		return store.SetRedeemPath(ctx, nil, false, true)
	}, services.ModulePatch{UserID: "1", Name: "songqueue", IsEnabled: true, ExpectedRev: ptr(3), Partial: map[string]any{"redeem": map[string]any{
		"enabled": false, "allowOffline": true, "rewardId": "r1", "onRedeem": "fulfill", "replyMessage": "", "reward": &songqueue.Reward{RewardID: "r1"},
	}}}, saveAnswer{result: songqueue.Result{Code: "conflict"}}},
	{"saving the reward", func(ctx context.Context, store songqueue.Store) (songqueue.Result, error) {
		return store.SaveReward(ctx, nil, services.RewardCore{Title: "New Reward", Cost: 100, OnRedeem: "leave"})
	}, services.ModulePatch{UserID: "1", Name: "songqueue", ExpectedRev: ptr(4), Partial: map[string]any{"redeem": map[string]any{
		"enabled": true, "allowOffline": false, "rewardId": "rew-new", "onRedeem": "leave", "replyMessage": "",
		"reward": &songqueue.Reward{RewardID: "rew-new", Title: "New Reward", Cost: 100},
	}}}, refusedAnswer},
}

func TestSongSavesKeepLaterChanges(t *testing.T) {
	for _, c := range songSaves {
		for name, want := range map[string]saveAnswer{"on the latest settings": savedAnswer, "while somebody else saves": c.refused} {
			t.Run(c.name+" "+name, func(t *testing.T) {
				backend := newBackend(map[string]any{"redeem": map[string]any{"enabled": true, "rewardId": "r1"}})
				backend.revision, backend.conflict = 3, want != savedAnswer
				backend.onReward = func() { backend.enabled, backend.revision = false, 4 }

				result, err := c.save(t.Context(), songqueue.NewStore(backend, "1"))

				require.Equal(t, want, saveAnswer{result, err})
				require.Equal(t, []services.ModulePatch{c.want}, backend.patches)
			})
		}
	}
}

func TestSongRewardFollowsTwitchAndKeepsItsLimits(t *testing.T) {
	backend := newBackend(map[string]any{
		"redeem": map[string]any{"enabled": true, "rewardId": "r1", "reward": map[string]any{"rewardId": "r1", "title": "Old", "cost": 50}},
	})
	backend.remote = manage.Reward{ID: "r1", Title: "Renamed", Cost: 900, IsPaused: true, MaxPerStream: 1, MaxPerUserPerStreamEnabled: true, MaxPerUserPerStream: 2}
	store := songqueue.NewStore(backend, "1")
	view, err := store.ReadLive(context.Background())
	if err != nil || *view.Redeem.Reward != (songqueue.Reward{RewardID: "r1", Title: "Renamed", Cost: 900}) {
		t.Fatalf("reward = %+v, %v", view.Redeem.Reward, err)
	}
	if _, err := store.SaveReward(context.Background(), nil, services.RewardCore{Title: "Renamed", Cost: 100, OnRedeem: "fulfill"}); err != nil {
		t.Fatal(err)
	}
	got := [5]any{backend.sent.Cost, backend.sent.IsEnabled, backend.sent.IsPaused, backend.sent.MaxPerUserPerStreamEnabled, backend.sent.MaxPerUserPerStream}
	if got != [5]any{100, false, true, true, 2} {
		t.Fatalf("save changed what Twitch had: %+v", backend.sent)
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
