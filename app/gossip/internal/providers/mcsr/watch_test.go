// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providers/mcsr"
	"ItsBagelBot/app/gossip/internal/providertest"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/ratelimit"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	valkeygo "github.com/valkey-io/valkey-go"
)

const (
	feedState = "gossip:mcsr:feed:state"
	feedClaim = "gossip:mcsr:feed:claim"
	feedHold  = "gossip:mcsr:overlay:hold"
)

type rankedUpstream struct {
	mu      sync.Mutex
	matches []string
	user    string
	status  int
	calls   map[string]int
	order   []string
	onUser  func()
	stall   bool
	stalled string
	oneRead bool
}

func (u *rankedUpstream) stalls(r *http.Request) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.oneRead && r.URL.Query().Has("before") {
		return true
	}
	if u.stall && r.URL.Path == "/matches" {
		u.stall, u.stalled = false, r.URL.RawQuery
	}
	return u.stalled != "" && r.URL.RawQuery == u.stalled
}

func (u *rankedUpstream) beforeUser(path string) func() {
	u.mu.Lock()
	defer u.mu.Unlock()
	hook := u.onUser
	if hook == nil || path == "/matches" {
		return func() {}
	}
	u.onUser = nil
	return hook
}

func (u *rankedUpstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u.beforeUser(r.URL.Path)()
	if u.stalls(r) {
		<-r.Context().Done()
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls[r.URL.Path]++
	u.order = append(u.order, r.URL.Path)
	if u.status != 0 {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(u.status)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/matches") {
		_, _ = w.Write([]byte(`{"data":[` + strings.Join(u.page(r), ",") + `]}`))
		return
	}
	_, _ = w.Write([]byte(u.user))
}

func (u *rankedUpstream) page(r *http.Request) []string {
	bound := func(name string, missing int) int {
		n, err := strconv.Atoi(r.URL.Query().Get(name))
		if err != nil {
			return missing
		}
		return n
	}
	after, before, count := bound("after", 0), bound("before", len(u.matches)+1), bound("count", 20)
	var page []string
	for id := before - 1; id > after && len(page) < count; id-- {
		page = append(page, u.matches[id-1])
	}
	return page
}

func (u *rankedUpstream) play(body string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.matches = append(u.matches, fmt.Sprintf(`{"id":%d,"date":%d,%s}`, len(u.matches)+1, time.Now().Unix()+30, body))
}

func (u *rankedUpstream) set(change func()) {
	u.mu.Lock()
	defer u.mu.Unlock()
	change()
}

func (u *rankedUpstream) hits(path string) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.calls[path]
}

func duel(winner string, before, change int) string {
	return fmt.Sprintf(`"type":2,"players":[{"uuid":"u2","nickname":"Rival"},{"uuid":"u1","nickname":"Feinberg","eloRank":9}],
		"result":{"uuid":%s,"time":630000},"changes":[{"uuid":"u1","eloRate":%d,"change":%d},{"uuid":"u2","eloRate":1500,"change":%d}]`, winner, before, change, -change)
}

const strangers = `"type":2,"players":[{"uuid":"x1"},{"uuid":"x2"}],"result":{"uuid":"x1"},"changes":[]`

type rankedRig struct {
	*testing.T
	client   valkeygo.Client
	cache    *core.Cache
	upstream *rankedUpstream
	provider provider.Provider
	watch    *mcsr.Watch
	frames   map[string]chan feed.RankedFrame
}

func newRankedRig(t *testing.T, channels ...string) *rankedRig {
	t.Helper()
	return newRankedRigWith(t, mcsr.Config{RateLimit: 300000}, channels...)
}

func newRankedRigWith(t *testing.T, cfg mcsr.Config, channels ...string) *rankedRig {
	t.Helper()
	client := valkeytest.Real(t)
	r := &rankedRig{T: t, client: client, upstream: &rankedUpstream{user: userBody(1650, 40, 20, 61), calls: map[string]int{}}, frames: map[string]chan feed.RankedFrame{}}
	d := providertest.Deps(core.NewValkeyStore(client))
	d.Limiter = ratelimit.New(client)
	r.cache = d.Cache
	cfg.BaseURL = providertest.Upstream(t, r.upstream)
	ranked := mcsr.New(cfg, d).(*mcsr.Ranked)
	r.provider = ranked
	for _, id := range channels {
		r.frames[id] = make(chan feed.RankedFrame, 64)
	}
	r.watch = ranked.BindWatch(client, func(_ context.Context, id string, f feed.RankedFrame) error {
		r.frames[id] <- f
		return nil
	})
	r.reset(channels)
	t.Cleanup(func() { r.reset(channels) })
	for range 3 {
		r.upstream.play(strangers)
	}
	return r
}

func (r *rankedRig) reset(channels []string) {
	ctx := context.Background()
	keys := []string{feedState, feedClaim, feedHold}
	for _, name := range []string{"player:u1", "player-seen:u1", "player-id:feinberg", "player-id:u1", "user:feinberg", "last-match:feinberg:0", "versus:feinberg:0|rival"} {
		keys = append(keys, "gossip:mcsr:"+name)
	}
	keys = append(keys, "mcsrwatch:player:u1", "mcsrwatch:due", "ratelimit:gossip:mcsr:system", "ratelimit:gossip:mcsr", "ratelimit:gossip:mcsr:standard", "ratelimit:gossip:mcsr:overlays", "ratelimit:gossip:mcsr:overlays:standard")
	for _, id := range channels {
		keys = append(keys, "gossip:mcsr:session:"+id, "gossip:mcsr:frame:preview:"+id+":page", "mcsrwatch:due:watch:"+id, "mcsrwatch:due:pages:"+id)
	}
	for _, key := range keys {
		require.NoError(r, r.cache.DelJSON(ctx, key))
	}
}

func (r *rankedRig) page(id string, state overlaysrpc.PresenceState) {
	r.Helper()
	channel, err := strconv.ParseUint(id, 10, 64)
	require.NoError(r, err)
	require.NoError(r, r.watch.Presence(r.Context(), channel, overlaysrpc.Presence{Template: "mcsr", Session: "page", State: state}))
}

func (r *rankedRig) start(id string) {
	r.Helper()
	require.Empty(r, providertest.Call[gossiprpc.McsrSnapshotReply](r, r.provider, "session_start", r.request(id)).Error)
}

func (r *rankedRig) request(id string) gossiprpc.Request {
	return gossiprpc.Request{ChannelID: id, Account: "Feinberg"}
}

func (r *rankedRig) run() {
	ctx, cancel := context.WithCancel(r.Context())
	done := make(chan struct{})
	go func() { defer close(done); r.watch.Run(ctx) }()
	r.Cleanup(func() { cancel(); <-done })
}

func (r *rankedRig) cursor() int64 {
	var state struct {
		Cursor int64 `json:"cursor"`
	}
	_, err := r.cache.GetJSON(r.Context(), feedState, &state)
	require.NoError(r, err)
	return state.Cursor
}

func (r *rankedRig) readFeed() {
	r.Helper()
	require.NoError(r, r.cache.DelJSON(r.Context(), feedClaim))
	want := func() int64 {
		r.upstream.mu.Lock()
		defer r.upstream.mu.Unlock()
		return int64(len(r.upstream.matches))
	}()
	require.Eventually(r, func() bool { return r.cursor() == want }, 5*time.Second, 10*time.Millisecond)
}

func (r *rankedRig) tracked() bool {
	ok, err := r.cache.Exists(r.Context(), "gossip:mcsr:player:u1")
	require.NoError(r, err)
	return ok
}

func (r *rankedRig) await(id string, match func(feed.RankedFrame) bool) feed.RankedFrame {
	r.Helper()
	deadline := time.After(12 * time.Second)
	for {
		select {
		case f := <-r.frames[id]:
			if match(f) {
				return f
			}
		case <-deadline:
			r.Fatalf("missing ranked frame for %s", id)
		}
	}
}

func eloIs(elo int) func(feed.RankedFrame) bool {
	return func(f feed.RankedFrame) bool { return f.Active && f.Elo == elo }
}

func (r *rankedRig) live(channels ...string) {
	r.Helper()
	r.page(channels[0], overlaysrpc.PresenceOpen)
	r.run()
	r.readFeed()
	for _, id := range channels {
		r.page(id, overlaysrpc.PresenceOpen)
		r.start(id)
	}
	r.await(channels[0], eloIs(1650))
	require.Eventually(r, r.tracked, 5*time.Second, 10*time.Millisecond)
}

func TestRankedFeedServesEveryChannelAndCommand(t *testing.T) {
	r := newRankedRig(t, "77", "78")
	r.live("77", "78")
	profiles := r.upstream.hits("/users/Feinberg") + r.upstream.hits("/users/feinberg")
	r.upstream.play(duel(`"u2"`, 1650, -10))
	r.upstream.play(strangers)
	r.upstream.play(duel(`"u1"`, 1640, 17))
	r.readFeed()
	want := feed.RankedFrame{Active: true, Elo: 1657, EloChange: 7, Wins: 1, Loses: 1, Played: 2, Best: 630000, Recent: []feed.RankedResult{{Outcome: "loss", Change: -10}, {Outcome: "win", Change: 17}}}
	for _, id := range []string{"77", "78"} {
		require.Equal(t, want, r.await(id, eloIs(1657)))
	}

	user := providertest.Call[gossiprpc.McsrUserReply](t, r.provider, "user", r.request("77"))
	require.Equal(t, gossiprpc.McsrUserReply{Nickname: "Feinberg", UUID: "u1", Country: "us", Elo: 1657, Rank: 9, Wins: 41, Loses: 21, Played: 63, BestTimeMS: 543210}, user)
	require.Equal(t, 7, providertest.Call[gossiprpc.McsrSessionReply](t, r.provider, "session", r.request("77")).EloChange)
	last := providertest.Call[gossiprpc.McsrLastMatchReply](t, r.provider, "last_match", r.request("77"))
	require.Equal(t, "Rival", last.Opponent)
	require.Equal(t, 17, last.EloChange)
	require.Equal(t, profiles, r.upstream.hits("/users/Feinberg")+r.upstream.hits("/users/feinberg"))
	require.Zero(t, r.upstream.hits("/users/Feinberg/matches"))

	r.upstream.set(func() {
		newest := len(r.upstream.matches) - 1
		r.upstream.matches[newest] = strings.Replace(r.upstream.matches[newest], `"eloRank":9`, `"eloRank":8`, 1)
	})
	require.NoError(t, r.cache.DelJSON(t.Context(), feedClaim))
	require.Eventually(t, func() bool {
		return providertest.Call[gossiprpc.McsrUserReply](t, r.provider, "user", r.request("77")).Rank == 8
	}, 5*time.Second, 10*time.Millisecond, "the ladder settles after the match and the feed carries the new rank")

	providertest.AgeSession(t, r.cache, sessionKey, time.Hour)
	_ = providertest.Call[gossiprpc.McsrSnapshotReply](t, r.provider, "session_end", r.request("77"))
	r.await("77", func(f feed.RankedFrame) bool { return !f.Active })
}

func TestRankedOverlayCoversTheRunningStream(t *testing.T) {
	r := newRankedRig(t, "84")
	r.live("84")
	require.Empty(t, providertest.Call[gossiprpc.McsrSnapshotReply](t, r.provider, "session_end", r.request("84")).Error)
	r.upstream.play(duel(`"u1"`, 1650, 12))
	r.readFeed()
	require.Equal(t, 12, r.await("84", eloIs(1662)).EloChange, "a late end of the previous stream leaves the overlay running")

	providertest.AgeSession(t, r.cache, gossiprpc.SessionSnapshotKey(gossiprpc.ProviderMCSR, "84"), 24*time.Hour)
	req := r.request("84")
	req.StreamStartedAt = time.Now().Add(-time.Hour)
	require.False(t, providertest.Call[gossiprpc.McsrSessionReply](t, r.provider, "session", req).HasSnapshot)
	r.upstream.play(duel(`"u1"`, 1662, 5))
	r.readFeed()
	require.Equal(t, 5, r.await("84", eloIs(1667)).EloChange, "the overlay counts from the new baseline")
}

func TestRankedFeedKeepsScore(t *testing.T) {
	for _, tc := range []struct {
		name    string
		matches []string
		profile string
		elo     int
		played  int
		resyncs int
	}{
		{"a draw counts without moving elo", []string{duel("null", 1650, 0)}, "", 1650, 1, 0},
		{"a casual match leaves the score alone", []string{strings.Replace(duel(`"u1"`, 1650, 5), `"type":2`, `"type":1`, 1), duel(`"u1"`, 1650, 5)}, "", 1655, 1, 0},
		{"a match the profile already includes is not counted twice", []string{duel(`"u1"`, 1640, 10), duel(`"u1"`, 1650, 5)}, "", 1655, 1, 0},
		{"an elo gap reloads the profile", []string{duel(`"u1"`, 1300, 15)}, userBody(1315, 41, 20, 62), 1315, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRankedRig(t, "79")
			r.live("79")
			before := r.upstream.hits("/users/feinberg")
			if tc.profile != "" {
				r.upstream.set(func() { r.upstream.user = tc.profile })
			}
			require.NoError(t, r.cache.SetJSON(t.Context(), feedClaim, true, time.Minute))
			for _, m := range tc.matches {
				r.upstream.play(m)
			}
			r.readFeed()
			f := r.await("79", func(f feed.RankedFrame) bool { return f.Elo == tc.elo && f.Played == tc.played })
			require.Equal(t, tc.elo-1650, f.EloChange)
			require.Equal(t, tc.resyncs, r.upstream.hits("/users/feinberg")-before)
		})
	}
}

func TestRankedFeedGapDistrustsTrackedPlayers(t *testing.T) {
	r := newRankedRig(t, "80")
	r.live("80")
	require.NoError(t, r.cache.SetJSON(t.Context(), feedClaim, true, time.Minute))
	r.upstream.set(func() { r.upstream.oneRead = true })
	for range 150 {
		r.upstream.play(strangers)
	}
	r.readFeed()
	before := r.upstream.hits("/users/Feinberg")
	require.NoError(t, r.cache.DelJSON(t.Context(), core.Key("mcsr", "user", "feinberg")))
	_ = providertest.Call[gossiprpc.McsrUserReply](t, r.provider, "user", r.request("80"))
	require.Equal(t, before+1, r.upstream.hits("/users/Feinberg"))
}

func TestRankedFeedForgetsAnOldPosition(t *testing.T) {
	r := newRankedRig(t, "86")
	r.live("86")
	left, err := valkey.PTTLs(t.Context(), r.client, []string{feedState})
	require.NoError(t, err)
	require.Positive(t, left[0])
	require.LessOrEqual(t, left[0], time.Minute, "a position the upstream stops answering for must not outlive a short stall")
}

func TestRankedFeedRecoversFromAStalledRequest(t *testing.T) {
	r := newRankedRig(t, "85")
	for range 100 {
		r.upstream.play(strangers)
	}
	r.live("85")
	r.upstream.set(func() { r.upstream.stall = true })
	r.upstream.play(duel(`"u1"`, 1650, 12))
	require.Equal(t, 12, r.await("85", eloIs(1662)).EloChange, "the next read must not wait on the stalled one")
}

func TestRankedFeedDropsProfileRacingAMatch(t *testing.T) {
	r := newRankedRig(t, "82")
	r.page("82", overlaysrpc.PresenceOpen)
	r.run()
	r.readFeed()
	r.upstream.set(func() {
		r.upstream.onUser = func() {
			r.upstream.play(duel(`"u1"`, 1650, 12))
			r.readFeed()
		}
	})
	r.start("82")
	require.False(t, r.tracked())
}

func TestRankedHeadToHeadHoldsUntilTheNextMatch(t *testing.T) {
	r := newRankedRig(t, "83")
	r.live("83")
	rival := "rival" + strconv.FormatInt(time.Now().UnixNano(), 36)
	record := func() int {
		req := r.request("83")
		req.AccountB = rival
		_ = providertest.Call[gossiprpc.McsrRecordReply](t, r.provider, "versus", req)
		return r.upstream.hits("/users/Feinberg/versus/" + rival)
	}
	require.Equal(t, []int{1, 1}, []int{record(), record()})
	r.upstream.play(duel(`"u1"`, 1650, 12))
	r.readFeed()
	require.Equal(t, []int{2, 2}, []int{record(), record()})
}

func TestRankedFeedIdlesWithoutOverlays(t *testing.T) {
	r := newRankedRig(t, "81")
	r.run()
	r.start("81")
	require.Never(t, func() bool { return r.upstream.hits("/matches") > 0 }, 1500*time.Millisecond, 20*time.Millisecond)
	r.page("81", overlaysrpc.PresenceOpen)
	require.Eventually(t, func() bool { return r.upstream.hits("/matches") == 1 }, 3*time.Second, 10*time.Millisecond)
	require.Never(t, func() bool { return r.upstream.hits("/matches") > 1 }, 2*time.Second, 20*time.Millisecond, "one read per interval however many overlays run")
}

var free = []string{"970101", "970102", "970103", "970104", "970105"}

const premium = "970106"

func newTieredRig(t *testing.T) *rankedRig {
	t.Helper()
	r := newRankedRigWith(t, mcsr.Config{RateLimit: 630}, append(slices.Clone(free), premium)...)
	settings := projection.NewStore(r.client)
	for id := range r.frames {
		channel, err := strconv.ParseUint(id, 10, 64)
		require.NoError(t, err)
		require.NoError(t, settings.SetUser(t.Context(), channel, projection.UserProjection{Status: map[bool]string{true: "paid"}[id == premium], IsActive: true}))
		require.NoError(t, settings.SetModule(t.Context(), channel, projection.ModuleView{Name: "mcsr", IsEnabled: true, Configs: []byte(`{"account":"runner` + id + `"}`)}))
	}
	require.NoError(t, r.cache.SetJSON(t.Context(), feedClaim, true, time.Minute))
	return r
}

func TestRankedPremiumOverlaysLoadFirst(t *testing.T) {
	r := newTieredRig(t)
	for _, id := range append(slices.Clone(free), premium) {
		r.page(id, overlaysrpc.PresenceOpen)
	}
	r.run()
	r.await(premium, eloIs(1650))
	r.upstream.set(func() { require.Equal(t, "/users/runner"+premium, r.upstream.order[0]) })
}

func TestRankedFeedOutlivesSpentBudgets(t *testing.T) {
	r := newTieredRig(t)
	run := strconv.FormatInt(time.Now().UnixNano(), 36)
	refused := func(i int) bool {
		req := gossiprpc.Request{Account: run + strconv.Itoa(i), IsPremium: true}
		return providertest.Call[gossiprpc.McsrUserReply](t, r.provider, "user", req).Error != ""
	}
	spent := 0
	for spent < 400 && !refused(spent) {
		spent++
	}
	require.Less(t, spent, 400)
	r.page(premium, overlaysrpc.PresenceOpen)
	r.run()
	r.readFeed()
}

func TestRankedOverlaysReserveCapacityForPremium(t *testing.T) {
	r := newTieredRig(t)
	for _, id := range free {
		r.page(id, overlaysrpc.PresenceOpen)
	}
	r.run()
	loads := func() (n int) {
		for id := range r.frames {
			n += r.upstream.hits("/users/runner" + id)
		}
		return n
	}
	require.Eventually(t, func() bool { return loads() == 3 }, 5*time.Second, 10*time.Millisecond)
	require.Never(t, func() bool { return loads() > 3 }, time.Second, 20*time.Millisecond, "free channels must leave the reserved share alone")
	r.page(premium, overlaysrpc.PresenceOpen)
	r.await(premium, eloIs(1650))
}

func TestAPIKeyRaisesTheAllowance(t *testing.T) {
	for _, tc := range []struct {
		key  string
		busy bool
	}{{"", true}, {"key", false}} {
		t.Run("key="+tc.key, func(t *testing.T) {
			r := newRankedRigWith(t, mcsr.Config{APIKey: tc.key})
			run := strconv.FormatInt(time.Now().UnixNano(), 36)
			refused := 0
			for i := range 250 {
				if providertest.Call[gossiprpc.McsrUserReply](t, r.provider, "user", gossiprpc.Request{Account: run + strconv.Itoa(i)}).Error != "" {
					refused++
				}
			}
			require.Equal(t, tc.busy, refused > 0)
		})
	}
}

func TestRankedWatchBackoff(t *testing.T) {
	r := newRankedRig(t, "91")
	r.upstream.set(func() { r.upstream.status = http.StatusTooManyRequests })
	r.page("91", overlaysrpc.PresenceOpen)
	r.run()
	held := func() bool {
		ok, err := r.cache.Exists(t.Context(), feedHold)
		return ok && err == nil
	}
	require.Eventually(t, held, 5*time.Second, 10*time.Millisecond)
	calls := r.upstream.hits("/matches")
	require.NoError(t, r.cache.DelJSON(t.Context(), feedClaim))
	require.Never(t, func() bool { return r.upstream.hits("/matches") > calls }, 1500*time.Millisecond, 20*time.Millisecond)
	r.upstream.set(func() { r.upstream.status = 0 })
	require.NoError(t, r.cache.DelJSON(t.Context(), feedHold))
	r.readFeed()
}

func TestRankedWatchBeforeStream(t *testing.T) {
	r := newRankedRig(t, "970045")
	settings := projection.NewStore(r.client)
	require.NoError(t, settings.SetModule(t.Context(), 970045, projection.ModuleView{Name: "mcsr", IsEnabled: true, Configs: []byte(`{"account":"name","accountUuid":"u1"}`)}))
	r.page("970045", overlaysrpc.PresenceOpen)
	r.run()
	r.await("970045", eloIs(1650))
	r.readFeed()
	require.NoError(t, valkey.WatchedDue{DueIndex: valkey.DueIndex{Key: "mcsrwatch:due"}}.Wake(t.Context(), r.client, valkey.WatchedWake{Member: "970045"}))
	r.await("970045", eloIs(1650))
	require.Eventually(t, r.tracked, 5*time.Second, 10*time.Millisecond)
	r.upstream.play(duel(`"u1"`, 1650, 12))
	r.readFeed()
	require.Equal(t, feed.RankedFrame{Active: true, Elo: 1662}, r.await("970045", eloIs(1662)))
	r.page("970045", overlaysrpc.PresenceClosed)
	r.page("970045", overlaysrpc.PresenceAlive)
	watched, err := valkey.WatchedDue{DueIndex: valkey.DueIndex{Key: "mcsrwatch:due"}}.Watched(t.Context(), r.client)
	require.NoError(t, err)
	require.Zero(t, watched)
}

func TestRankedPreviewStartsOverAfterAccountDeletion(t *testing.T) {
	const id, channel = "970046", 970046
	r := newRankedRig(t, id)
	settings := projection.NewStore(r.client)
	r.start(id)
	r.await(id, eloIs(1650))
	require.NoError(t, settings.DeleteChannelRecords(t.Context(), channel))

	require.NoError(t, settings.SetModule(t.Context(), channel, projection.ModuleView{Name: "mcsr", IsEnabled: true, Configs: []byte(`{"account":"name","accountUuid":"u1"}`)}))
	r.page(id, overlaysrpc.PresenceOpen)
	r.run()
	r.await(id, eloIs(1650))

	stored := func() bool {
		ok, err := r.cache.Exists(t.Context(), "gossip:mcsr:frame:preview:"+id+":page")
		require.NoError(t, err)
		return ok
	}
	require.True(t, stored())
	require.NoError(t, settings.DeleteChannelRecords(t.Context(), channel))
	require.False(t, stored())
}
