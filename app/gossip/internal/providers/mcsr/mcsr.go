// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/monitor"
	"ItsBagelBot/pkg/ratelimit"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	userTTL     = 6 * time.Minute
	snapshotTTL = 49 * time.Hour

	lastMatchTTL         = 3 * time.Minute
	recordTTL            = 10 * time.Minute
	leaderboardTTL       = 5 * time.Minute
	recordLeaderboardTTL = 10 * time.Minute
	raceTTL              = lastMatchTTL
	negativeTTL          = 5 * time.Minute

	httpTimeout    = 10 * time.Second
	handlerTimeout = 15 * time.Second
)

type Config struct {
	BaseURL   string
	APIKey    string
	RateLimit float64
}

const providerName = gossiprpc.ProviderMCSR

const (
	rateWindowSeconds = 600.0
	publicAllowance   = 500.0
	keyedAllowance    = 3000.0
	systemAllowance   = 150.0
)

type api struct {
	watch         *Watch
	http          *core.HTTPClient
	cache         *core.Cache
	log           *zap.Logger
	limiter       *ratelimit.Limiter
	buckets       core.Buckets
	overlayBudget core.Buckets
	systemBudget  core.Buckets
}

func New(cfg Config, d provider.Deps) provider.Provider {
	b := provider.NewProvider(providerName, d).Trusted()
	p := newAPI(cfg, d, b)
	b.Endpoint(gossiprpc.EndpointUser).Timeout(handlerTimeout).Handle(p.user)
	b.Endpoint(gossiprpc.EndpointSessionStart).Timeout(handlerTimeout).Handle(p.sessionStart)
	b.Endpoint(gossiprpc.EndpointSession).Timeout(handlerTimeout).Handle(p.session)
	b.Endpoint(gossiprpc.EndpointSessionEnd).Timeout(handlerTimeout).Handle(p.sessionEnd)
	b.Endpoint(gossiprpc.EndpointLastMatch).Timeout(handlerTimeout).Handle(p.lastMatch)
	b.Endpoint(gossiprpc.EndpointVersus).Timeout(handlerTimeout).Handle(p.versus)
	b.Endpoint(gossiprpc.EndpointLeaderboard).Timeout(handlerTimeout).Handle(p.leaderboard)
	b.Endpoint(gossiprpc.EndpointWeeklyRace).Timeout(handlerTimeout).Handle(p.weeklyRace)
	return &Ranked{Provider: b.Build(), api: p}
}

func newAPI(cfg Config, d provider.Deps, b *provider.Builder) *api {
	base := strings.TrimSuffix(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.mcsrranked.com"
	}
	var headers map[string]string
	allowance := publicAllowance
	if cfg.APIKey != "" {
		headers = map[string]string{"Private-Key": cfg.APIKey}
		allowance = keyedAllowance
	}
	if cfg.RateLimit <= 0 {
		cfg.RateLimit = allowance
	}
	system := min(systemAllowance, cfg.RateLimit/2)
	shared := cfg.RateLimit - system
	budget := max(1, shared/3)
	return &api{
		systemBudget:  core.NewPacedBuckets("ratelimit:gossip:mcsr:system", system, rateWindowSeconds, feedBurst),
		overlayBudget: core.NewPacedBuckets("ratelimit:gossip:mcsr:overlays", budget, rateWindowSeconds, math.Floor(budget/40)),
		http:          b.Client(base, headers, httpTimeout),
		cache:         d.Cache,
		log:           d.Logger(),
		limiter:       d.Limiter,
		buckets:       core.NewBuckets("ratelimit:gossip:mcsr", shared, rateWindowSeconds),
	}
}

type userResponse struct {
	Status string `json:"status"`
	Data   struct {
		UUID       string `json:"uuid"`
		Nickname   string `json:"nickname"`
		EloRate    *int   `json:"eloRate"`
		EloRank    *int   `json:"eloRank"`
		Country    string `json:"country"`
		Statistics struct {
			Season map[string]struct {
				Ranked *int64 `json:"ranked"`
			} `json:"season"`
		} `json:"statistics"`
	} `json:"data"`
}

type snapshot struct {
	Stream   string `json:"stream,omitempty"`
	Account  string `json:"account"`
	Nickname string `json:"nickname"`
	Elo      int    `json:"elo"`
	Wins     int    `json:"wins"`
	Loses    int    `json:"loses"`
	Played   int    `json:"played"`
	AtUnix   int64  `json:"at_unix"`
}

func (s snapshot) covers(req gossiprpc.Request) bool {
	return s.Account == strings.ToLower(req.Account) && s.AtUnix >= req.StreamStartedAt.Unix()
}

func snapshotKey(channelID string) string {
	return gossiprpc.SessionSnapshotKey(providerName, channelID)
}

func friendlyError(err error) string {
	var ue *core.UpstreamError
	if errors.As(err, &ue) {
		switch ue.Status {
		case 400, 401, 404:
			return "player not found"
		case 429:
			return "MCSR Ranked API is busy, try again in a minute"
		}
	}
	return ""
}

func (p *api) enforceRateLimit(ctx context.Context, isPremium bool) error {
	return p.buckets.Enforce(ctx, p.limiter, isPremium)
}

func (p *api) admit(isPremium bool) func(context.Context) error {
	return func(ctx context.Context) error { return p.enforceRateLimit(ctx, isPremium) }
}

// Escape every path segment: raw chat text with "?" or "#" would reshape the keyed request.
func (p *api) fetchUser(ctx context.Context, account string) (gossiprpc.McsrUserReply, error) {
	var resp userResponse
	if err := p.http.GetJSON(ctx, "/users/"+url.PathEscape(strings.TrimSpace(account)), nil, &resp); err != nil {
		return gossiprpc.McsrUserReply{}, err
	}
	d := resp.Data

	season := func(cat string) int {
		if s, ok := d.Statistics.Season[cat]; ok && s.Ranked != nil {
			return int(*s.Ranked)
		}
		return 0
	}
	bestTime := int64(0)
	if s, ok := d.Statistics.Season["bestTime"]; ok && s.Ranked != nil {
		bestTime = *s.Ranked
	}

	reply := gossiprpc.McsrUserReply{
		Nickname:   d.Nickname,
		UUID:       d.UUID,
		Elo:        -1,
		Rank:       -1,
		Country:    d.Country,
		Wins:       season("wins"),
		Loses:      season("loses"),
		Played:     season("playedMatches"),
		BestTimeMS: bestTime,
	}
	if d.EloRate != nil {
		reply.Elo = *d.EloRate
	}
	if d.EloRank != nil {
		reply.Rank = *d.EloRank
	}
	return reply, nil
}

func userKey(req gossiprpc.Request) string {
	return core.Key(providerName, "user", core.CacheID(req.Account))
}

func (p *api) cachedUser(ctx context.Context, req gossiprpc.Request) (gossiprpc.McsrUserReply, error) {
	if t, ok := p.watch.tracked(ctx, req.Account); ok && time.Since(time.Unix(t.At, 0)) < rankMaxAge {
		return t.User, nil
	}
	key := userKey(req)
	return core.Cached(ctx, p.cache, key, userTTL, 5*time.Minute, p.admit(req.IsPremium), func(ctx context.Context) (gossiprpc.McsrUserReply, error) {
		return p.fetchUser(ctx, strings.TrimSpace(req.Account))
	})
}

func (p *api) user(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	account := strings.TrimSpace(req.Account)
	if account == "" {
		return gossiprpc.McsrUserReply{Error: "missing account"}
	}
	reply, err := p.cachedUser(ctx, req)
	if err != nil {
		if msg := friendlyError(err); msg != "" {
			return gossiprpc.McsrUserReply{Nickname: account, Error: msg}
		}
		log.Warn("mcsr user fetch failed", zap.String("account", account), zap.Error(err))
		return gossiprpc.McsrUserReply{Nickname: account, Error: "stats lookup failed"}
	}
	return reply
}

func (p *api) sessionStart(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	account := strings.TrimSpace(req.Account)
	if account == "" || req.ChannelID == "" {
		return gossiprpc.McsrSnapshotReply{Error: "missing account or channel"}
	}
	user, err := p.baseline(ctx, req)
	if err != nil {
		if msg := friendlyError(err); msg != "" {
			return gossiprpc.McsrSnapshotReply{Error: msg}
		}
		log.Warn("mcsr snapshot fetch failed", zap.String("account", account), zap.Error(err))
		return gossiprpc.McsrSnapshotReply{Error: "stats lookup failed"}
	}
	if err := p.writeSnapshot(ctx, req, user, uuid.NewString()); err != nil {
		log.Warn("mcsr snapshot write failed", zap.String("channel_id", req.ChannelID), zap.Error(err))
		return gossiprpc.McsrSnapshotReply{Error: "snapshot store failed"}
	}
	if err := p.watch.session(ctx, req.ChannelID, feed.RankedFrame{Active: true, Elo: user.Elo}); err != nil {
		log.Warn("ranked session scheduling failed", zap.Error(err))
		return gossiprpc.McsrSnapshotReply{Error: "session schedule failed"}
	}
	return gossiprpc.McsrSnapshotReply{Nickname: user.Nickname, Elo: user.Elo}
}

func (p *api) freshUser(ctx context.Context, req gossiprpc.Request, admit func(context.Context) error) (gossiprpc.McsrUserReply, error) {
	if err := admit(ctx); err != nil {
		return gossiprpc.McsrUserReply{}, err
	}
	user, err := p.fetchUser(ctx, req.Account)
	if err != nil {
		return user, err
	}
	core.StoreCached(ctx, p.cache, core.StoreRequest[gossiprpc.McsrUserReply]{
		Key: userKey(req), TTL: userTTL, NegativeTTL: negativeTTL, Value: user,
	})
	return user, nil
}

func (p *api) baseline(ctx context.Context, req gossiprpc.Request) (gossiprpc.McsrUserReply, error) {
	admit := p.admit(req.IsPremium)
	if p.watch == nil {
		return p.freshUser(ctx, req, admit)
	}
	if t, ok := p.watch.tracked(ctx, req.Account); ok {
		return t.User, p.watch.follow(ctx, t.id(), req.ChannelID)
	}
	t, err := p.watch.sync(ctx, syncRequest{Request: req, admit: admit})
	return t.User, err
}

func (p *api) writeSnapshot(ctx context.Context, req gossiprpc.Request, user gossiprpc.McsrUserReply, stream string) error {
	return p.cache.SetJSON(ctx, snapshotKey(req.ChannelID), snapshot{
		Stream:   stream,
		Account:  strings.ToLower(strings.TrimSpace(req.Account)),
		Nickname: user.Nickname,
		Elo:      user.Elo,
		Wins:     user.Wins,
		Loses:    user.Loses,
		Played:   user.Played,
		AtUnix:   time.Now().Unix(),
	}, snapshotTTL)
}

func (p *api) sessionEnd(ctx context.Context, req gossiprpc.Request) any {
	if req.ChannelID == "" {
		return gossiprpc.McsrSnapshotReply{Error: "missing channel"}
	}
	var snap snapshot
	if _, err := p.cache.GetJSON(ctx, snapshotKey(req.ChannelID), &snap); err != nil {
		return gossiprpc.McsrSnapshotReply{Error: "snapshot read failed"}
	}
	if snap.Stream != "" && core.SessionJustStarted(snap.AtUnix) {
		return gossiprpc.McsrSnapshotReply{}
	}
	if err := p.cache.DelJSON(ctx, snapshotKey(req.ChannelID)); err != nil {
		return gossiprpc.McsrSnapshotReply{Error: "snapshot delete failed"}
	}
	if err := p.watch.session(ctx, req.ChannelID, feed.RankedFrame{}); err != nil {
		return gossiprpc.McsrSnapshotReply{Error: "session stop failed"}
	}
	return gossiprpc.McsrSnapshotReply{}
}

type sessionRequest struct {
	log *zap.Logger
	gossiprpc.Request
}

func (p *api) session(ctx context.Context, req gossiprpc.Request) any {
	account := strings.TrimSpace(req.Account)
	if account == "" || req.ChannelID == "" {
		return gossiprpc.McsrSessionReply{Error: "missing account or channel"}
	}
	req.Account = account
	sreq := sessionRequest{
		log:     monitor.TxnLogger(ctx, p.log),
		Request: req,
	}

	user, errReply, ok := p.sessionUser(ctx, sreq)
	if !ok {
		return errReply
	}

	snap, hasSnapshot := p.sessionSnapshot(ctx, sreq)
	if !hasSnapshot {
		return p.startSession(ctx, sreq, user, snap)
	}
	return sessionDelta(user, snap)
}

func (p *api) sessionUser(ctx context.Context, req sessionRequest) (user gossiprpc.McsrUserReply, errReply gossiprpc.McsrSessionReply, ok bool) {
	user, err := p.cachedUser(ctx, req.Request)
	if err != nil {
		if msg := friendlyError(err); msg != "" {
			return gossiprpc.McsrUserReply{}, gossiprpc.McsrSessionReply{Nickname: req.Account, Error: msg}, false
		}
		req.log.Warn("mcsr session fetch failed", zap.String("account", req.Account), zap.Error(err))
		return gossiprpc.McsrUserReply{}, gossiprpc.McsrSessionReply{Nickname: req.Account, Error: "stats lookup failed"}, false
	}
	return user, gossiprpc.McsrSessionReply{}, true
}

func (p *api) sessionSnapshot(ctx context.Context, req sessionRequest) (snap snapshot, hasSnapshot bool) {
	ok, err := p.cache.GetJSON(ctx, snapshotKey(req.ChannelID), &snap)
	if err != nil {
		req.log.Warn("mcsr snapshot read failed", zap.String("channel_id", req.ChannelID), zap.Error(err))
	}
	return snap, ok && snap.covers(req.Request)
}

func (p *api) startSession(ctx context.Context, req sessionRequest, user gossiprpc.McsrUserReply, previous snapshot) gossiprpc.McsrSessionReply {
	stream := ""
	if previous.Stream != "" {
		stream = uuid.NewString()
	}
	if err := p.writeSnapshot(ctx, req.Request, user, stream); err != nil {
		req.log.Warn("mcsr snapshot write failed", zap.String("channel_id", req.ChannelID), zap.Error(err))
	}
	return gossiprpc.McsrSessionReply{
		Nickname:    user.Nickname,
		Elo:         user.Elo,
		HasSnapshot: false,
		SinceUnix:   time.Now().Unix(),
	}
}

func sessionDelta(user gossiprpc.McsrUserReply, snap snapshot) gossiprpc.McsrSessionReply {
	reply := gossiprpc.McsrSessionReply{
		Nickname:    user.Nickname,
		Elo:         user.Elo,
		Wins:        user.Wins - snap.Wins,
		Loses:       user.Loses - snap.Loses,
		Played:      user.Played - snap.Played,
		SinceUnix:   snap.AtUnix,
		HasSnapshot: true,
	}
	if user.Elo >= 0 && snap.Elo >= 0 {
		reply.EloChange = user.Elo - snap.Elo
	}
	return reply
}

type matchPlayer struct {
	UUID     string `json:"uuid"`
	Nickname string `json:"nickname"`
	EloRank  *int   `json:"eloRank"`
}

type matchChange struct {
	Before *int   `json:"eloRate"`
	UUID   string `json:"uuid"`
	Change *int   `json:"change"`
}

type matchResultRef struct {
	UUID *string `json:"uuid"`
	Time int64   `json:"time"`
}

type matchInfo struct {
	ID          int64          `json:"id"`
	Type        int            `json:"type"`
	Date        int64          `json:"date"`
	SeedType    *string        `json:"seedType"`
	BastionType *string        `json:"bastionType"`
	Forfeited   bool           `json:"forfeited"`
	Decayed     bool           `json:"decayed"`
	Players     []matchPlayer  `json:"players"`
	Result      matchResultRef `json:"result"`
	Changes     []matchChange  `json:"changes"`
}

type matchesResponse struct {
	Status string      `json:"status"`
	Data   []matchInfo `json:"data"`
}

type versusResponse struct {
	Status string `json:"status"`
	Data   struct {
		Players []matchPlayer `json:"players"`
		Results struct {
			Ranked map[string]int64 `json:"ranked"`
			Casual map[string]int64 `json:"casual"`
		} `json:"results"`
	} `json:"data"`
}

type lbUser struct {
	Nickname     string `json:"nickname"`
	SeasonResult struct {
		EloRate        *int `json:"eloRate"`
		PhasePoint     *int `json:"phasePoint"`
		PredPhasePoint *int `json:"predPhasePoint"`
	} `json:"seasonResult"`
}

type usersLeaderboardResponse struct {
	Status string `json:"status"`
	Data   struct {
		Users []lbUser `json:"users"`
	} `json:"data"`
}

type recordEntry struct {
	Rank int   `json:"rank"`
	Time int64 `json:"time"`
	User struct {
		Nickname string `json:"nickname"`
	} `json:"user"`
}

type recordLeaderboardResponse struct {
	Status string        `json:"status"`
	Data   []recordEntry `json:"data"`
}

type weeklyRaceEntry struct {
	Rank   int `json:"rank"`
	Player struct {
		Nickname string `json:"nickname"`
	} `json:"player"`
	Time int64 `json:"time"`
}

type weeklyRaceResponse struct {
	Status string `json:"status"`
	Data   struct {
		ID          int               `json:"id"`
		Leaderboard []weeklyRaceEntry `json:"leaderboard"`
	} `json:"data"`
}

const leaderboardLimit = 5

func mcsrFormatTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	minutes := ms / 60000
	seconds := (ms % 60000) / 1000
	millis := ms % 1000
	return fmt.Sprintf("%d:%02d.%03d", minutes, seconds, millis)
}

func mcsrTitleCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	return strings.Join(parts, " ")
}

func mcsrCacheID(account string, season int) string {
	return core.CacheID(account, strconv.Itoa(season))
}

func matchSelf(account string, players []matchPlayer) (self, opponent matchPlayer, ok bool) {
	if len(players) < 2 {
		return matchPlayer{}, matchPlayer{}, false
	}
	a, b := players[0], players[1]
	if matchPlayerIs(account, b) {
		return b, a, true
	}
	return a, b, true
}

func matchPlayerIs(account string, p matchPlayer) bool {
	needle := strings.ToLower(strings.TrimSpace(account))
	if strings.ToLower(p.Nickname) == needle {
		return true
	}
	return strings.EqualFold(strings.ReplaceAll(p.UUID, "-", ""), strings.ReplaceAll(needle, "-", ""))
}

func matchResult(m matchInfo, selfUUID string) string {
	switch {
	case m.Result.UUID == nil:
		return "draw"
	case *m.Result.UUID == selfUUID:
		return "win"
	default:
		return "loss"
	}
}

func matchEloChange(changes []matchChange, selfUUID string) int {
	for _, c := range changes {
		if c.UUID == selfUUID && c.Change != nil {
			return *c.Change
		}
	}
	return 0
}

func (p *api) fetchLastMatch(ctx context.Context, account string, season int) (matchesResponse, error) {
	var resp matchesResponse
	q := url.Values{"count": {"1"}}
	if season > 0 {
		q.Set("season", strconv.Itoa(season))
	}
	if err := p.http.GetJSON(ctx, "/users/"+url.PathEscape(strings.TrimSpace(account))+"/matches", q, &resp); err != nil {
		return matchesResponse{}, err
	}
	return resp, nil
}

func (p *api) cachedLastMatch(ctx context.Context, account string, season int, isPremium bool) (matchesResponse, error) {
	if season == 0 {
		if t, _ := p.watch.tracked(ctx, account); t.Last != nil {
			return matchesResponse{Data: []matchInfo{*t.Last}}, nil
		}
	}
	id, ttl := p.settled(ctx, mcsrCacheID(account, season), account, lastMatchTTL)
	return core.Cached(ctx, p.cache, core.Key(providerName, "last-match", id), ttl, negativeTTL, p.admit(isPremium), func(ctx context.Context) (matchesResponse, error) {
		return p.fetchLastMatch(ctx, account, season)
	})
}

type versusQuery struct {
	A      string
	B      string
	Season int
}

func (p *api) fetchVersus(ctx context.Context, q versusQuery) (versusResponse, error) {
	var resp versusResponse
	var vals url.Values
	if q.Season > 0 {
		vals = url.Values{"season": {strconv.Itoa(q.Season)}}
	}
	path := "/users/" + url.PathEscape(strings.TrimSpace(q.A)) + "/versus/" + url.PathEscape(strings.TrimSpace(q.B))
	if err := p.http.GetJSON(ctx, path, vals, &resp); err != nil {
		return versusResponse{}, err
	}
	return resp, nil
}

func (p *api) cachedVersus(ctx context.Context, q versusQuery, isPremium bool) (versusResponse, error) {
	id := mcsrCacheID(q.A, q.Season) + "|" + core.CacheID(url.QueryEscape(strings.TrimSpace(q.B)))
	id, ttl := p.settled(ctx, id, q.A, recordTTL)
	return core.Cached(ctx, p.cache, core.Key(providerName, "versus", id), ttl, negativeTTL, p.admit(isPremium), func(ctx context.Context) (versusResponse, error) {
		return p.fetchVersus(ctx, q)
	})
}

func leaderboardQuery(season int, country string) url.Values {
	q := url.Values{}
	if season > 0 {
		q.Set("season", strconv.Itoa(season))
	}
	if country != "" {
		q.Set("country", strings.ToLower(strings.TrimSpace(country)))
	}
	return q
}

func (p *api) fetchEloLeaderboard(ctx context.Context, season int, country string) ([]lbUser, error) {
	var resp usersLeaderboardResponse
	if err := p.http.GetJSON(ctx, "/leaderboard", leaderboardQuery(season, country), &resp); err != nil {
		return nil, err
	}
	return resp.Data.Users, nil
}

type lbQuery struct {
	Season    int
	Country   string
	Predicted bool
}

func (p *api) fetchPhaseLeaderboard(ctx context.Context, q lbQuery) ([]lbUser, error) {
	var resp usersLeaderboardResponse
	vals := leaderboardQuery(q.Season, q.Country)
	if q.Predicted {
		vals.Set("predicted", "true")
	}
	if err := p.http.GetJSON(ctx, "/phase-leaderboard", vals, &resp); err != nil {
		return nil, err
	}
	return resp.Data.Users, nil
}

func (p *api) fetchRecordLeaderboard(ctx context.Context, season int) ([]recordEntry, error) {
	var resp recordLeaderboardResponse
	q := url.Values{"season": {strconv.Itoa(season)}}
	if err := p.http.GetJSON(ctx, "/record-leaderboard", q, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func leaderboardCacheID(season int, country string, predicted bool) string {
	parts := []string{strconv.Itoa(season), url.QueryEscape(strings.TrimSpace(country))}
	if predicted {
		parts = append(parts, "predicted")
	}
	return core.CacheID(parts...)
}

func (p *api) cachedEloLeaderboard(ctx context.Context, season int, country string, isPremium bool) ([]lbUser, error) {
	key := core.Key(providerName, "leaderboard-elo", leaderboardCacheID(season, country, false))
	return core.Cached(ctx, p.cache, key, leaderboardTTL, negativeTTL, p.admit(isPremium), func(ctx context.Context) ([]lbUser, error) {
		return p.fetchEloLeaderboard(ctx, season, country)
	})
}

func (p *api) cachedPhaseLeaderboard(ctx context.Context, q lbQuery, isPremium bool) ([]lbUser, error) {
	key := core.Key(providerName, "leaderboard-phase", leaderboardCacheID(q.Season, q.Country, q.Predicted))
	return core.Cached(ctx, p.cache, key, leaderboardTTL, negativeTTL, p.admit(isPremium), func(ctx context.Context) ([]lbUser, error) {
		return p.fetchPhaseLeaderboard(ctx, q)
	})
}

func (p *api) cachedRecordLeaderboard(ctx context.Context, season int, isPremium bool) ([]recordEntry, error) {
	key := core.Key(providerName, "leaderboard-record", strconv.Itoa(season))
	return core.Cached(ctx, p.cache, key, recordLeaderboardTTL, negativeTTL, p.admit(isPremium), func(ctx context.Context) ([]recordEntry, error) {
		return p.fetchRecordLeaderboard(ctx, season)
	})
}

func (p *api) fetchWeeklyRace(ctx context.Context) (weeklyRaceResponse, error) {
	var resp weeklyRaceResponse
	if err := p.http.GetJSON(ctx, "/weekly-race", nil, &resp); err != nil {
		return weeklyRaceResponse{}, err
	}
	return resp, nil
}

func (p *api) cachedWeeklyRace(ctx context.Context, isPremium bool) (weeklyRaceResponse, error) {
	key := core.Key(providerName, "weekly-race", "current")
	return core.Cached(ctx, p.cache, key, raceTTL, negativeTTL, p.admit(isPremium), func(ctx context.Context) (weeklyRaceResponse, error) {
		return p.fetchWeeklyRace(ctx)
	})
}

func (p *api) lastMatch(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	account := strings.TrimSpace(req.Account)
	if account == "" {
		return gossiprpc.McsrLastMatchReply{Error: "missing account"}
	}
	resp, err := p.cachedLastMatch(ctx, account, req.Season, req.IsPremium)
	if err != nil {
		msg := friendlyError(err)
		if msg == "" {
			log.Warn("mcsr last match fetch failed", zap.String("account", account), zap.Error(err))
			msg = "stats lookup failed"
		}
		return gossiprpc.McsrLastMatchReply{Player: account, Error: msg}
	}
	if len(resp.Data) == 0 {
		return gossiprpc.McsrLastMatchReply{Player: account, Empty: true}
	}
	return buildLastMatchReply(account, resp.Data[0])
}

func buildLastMatchReply(account string, m matchInfo) gossiprpc.McsrLastMatchReply {
	self, opponent, ok := matchSelf(account, m.Players)
	if !ok {
		return gossiprpc.McsrLastMatchReply{Player: account, Empty: true}
	}
	seed, structure := "", ""
	if m.SeedType != nil {
		seed = mcsrTitleCase(*m.SeedType)
	}
	if m.BastionType != nil {
		structure = mcsrTitleCase(*m.BastionType)
	}
	return gossiprpc.McsrLastMatchReply{
		Player:     self.Nickname,
		Opponent:   opponent.Nickname,
		Result:     matchResult(m, self.UUID),
		Time:       mcsrFormatTime(m.Result.Time),
		Seed:       seed,
		Structure:  structure,
		EloChange:  matchEloChange(m.Changes, self.UUID),
		AgoSeconds: int64(time.Since(time.Unix(m.Date, 0)).Seconds()),
		Forfeited:  m.Forfeited,
		Decayed:    m.Decayed,
	}
}

func (p *api) versus(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	a := strings.TrimSpace(req.Account)
	b := strings.TrimSpace(req.AccountB)
	if a == "" || b == "" {
		return gossiprpc.McsrRecordReply{Error: "missing account"}
	}
	resp, err := p.cachedVersus(ctx, versusQuery{A: a, B: b, Season: req.Season}, req.IsPremium)
	if err != nil {
		msg := friendlyError(err)
		if msg == "" {
			log.Warn("mcsr versus fetch failed", zap.String("player", a), zap.String("opponent", b), zap.Error(err))
			msg = "stats lookup failed"
		}
		return gossiprpc.McsrRecordReply{PlayerA: a, PlayerB: b, Error: msg}
	}
	return buildRecordReply(a, b, resp)
}

func matchVersusUUIDs(a string, players []matchPlayer) (uuidA, uuidB string) {
	if len(players) < 2 {
		return "", ""
	}
	if matchPlayerIs(a, players[1]) {
		return players[1].UUID, players[0].UUID
	}
	return players[0].UUID, players[1].UUID
}

func displayName(typed string, players []matchPlayer, uuid string) string {
	for _, pl := range players {
		if pl.UUID == uuid {
			return pl.Nickname
		}
	}
	return typed
}

func buildRecordReply(a, b string, resp versusResponse) gossiprpc.McsrRecordReply {
	d := resp.Data
	uuidA, uuidB := matchVersusUUIDs(a, d.Players)
	return gossiprpc.McsrRecordReply{
		PlayerA: displayName(a, d.Players, uuidA),
		PlayerB: displayName(b, d.Players, uuidB),
		WinsA:   int(d.Results.Ranked[uuidA] + d.Results.Casual[uuidA]),
		WinsB:   int(d.Results.Ranked[uuidB] + d.Results.Casual[uuidB]),
		Played:  int(d.Results.Ranked["total"] + d.Results.Casual["total"]),
	}
}

func (p *api) leaderboard(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	switch req.Board {
	case "phase":
		return p.phaseLeaderboardReply(ctx, log, req)
	case "record":
		return p.recordLeaderboardReply(ctx, log, req)
	default:
		return p.eloLeaderboardReply(ctx, log, req)
	}
}

func (p *api) eloLeaderboardReply(ctx context.Context, log *zap.Logger, req gossiprpc.Request) any {
	users, err := p.cachedEloLeaderboard(ctx, req.Season, req.Country, req.IsPremium)
	if err != nil {
		return leaderboardErrorReply(log, "elo", err)
	}
	return gossiprpc.McsrLeaderboardReply{Board: "elo", Entries: eloEntries(users), Empty: len(users) == 0}
}

func (p *api) phaseLeaderboardReply(ctx context.Context, log *zap.Logger, req gossiprpc.Request) any {
	users, err := p.cachedPhaseLeaderboard(ctx, lbQuery{Season: req.Season, Country: req.Country, Predicted: req.Predicted}, req.IsPremium)
	if err != nil {
		return leaderboardErrorReply(log, "phase", err)
	}
	return gossiprpc.McsrLeaderboardReply{Board: "phase", Entries: phaseEntries(users, req.Predicted), Empty: len(users) == 0}
}

func (p *api) recordLeaderboardReply(ctx context.Context, log *zap.Logger, req gossiprpc.Request) any {
	entries, err := p.cachedRecordLeaderboard(ctx, req.Season, req.IsPremium)
	if err != nil {
		return leaderboardErrorReply(log, "record", err)
	}
	return gossiprpc.McsrLeaderboardReply{Board: "record", Entries: recordEntries(entries), Empty: len(entries) == 0}
}

func leaderboardErrorReply(log *zap.Logger, board string, err error) gossiprpc.McsrLeaderboardReply {
	msg := friendlyError(err)
	if msg == "" {
		log.Warn("mcsr leaderboard fetch failed", zap.String("board", board), zap.Error(err))
		msg = "stats lookup failed"
	}
	return gossiprpc.McsrLeaderboardReply{Board: board, Error: msg}
}

func eloEntries(users []lbUser) []gossiprpc.McsrLeaderboardEntry {
	out := make([]gossiprpc.McsrLeaderboardEntry, 0, leaderboardLimit)
	for i, u := range users {
		if i >= leaderboardLimit {
			break
		}
		elo := 0
		if u.SeasonResult.EloRate != nil {
			elo = *u.SeasonResult.EloRate
		}
		out = append(out, gossiprpc.McsrLeaderboardEntry{Rank: i + 1, Name: u.Nickname, Value: strconv.Itoa(elo)})
	}
	return out
}

func phaseEntries(users []lbUser, predicted bool) []gossiprpc.McsrLeaderboardEntry {
	out := make([]gossiprpc.McsrLeaderboardEntry, 0, leaderboardLimit)
	for i, u := range users {
		if i >= leaderboardLimit {
			break
		}
		out = append(out, gossiprpc.McsrLeaderboardEntry{Rank: i + 1, Name: u.Nickname, Value: strconv.Itoa(phasePoint(u, predicted))})
	}
	return out
}

func phasePoint(u lbUser, predicted bool) int {
	if predicted && u.SeasonResult.PredPhasePoint != nil {
		return *u.SeasonResult.PredPhasePoint
	}
	if u.SeasonResult.PhasePoint != nil {
		return *u.SeasonResult.PhasePoint
	}
	return 0
}

func recordEntries(entries []recordEntry) []gossiprpc.McsrLeaderboardEntry {
	out := make([]gossiprpc.McsrLeaderboardEntry, 0, leaderboardLimit)
	for i, e := range entries {
		if i >= leaderboardLimit {
			break
		}
		out = append(out, gossiprpc.McsrLeaderboardEntry{Rank: e.Rank, Name: e.User.Nickname, Value: mcsrFormatTime(e.Time)})
	}
	return out
}

func (p *api) weeklyRace(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	account := strings.TrimSpace(req.Account)
	if account == "" {
		return gossiprpc.McsrWeeklyRaceReply{Error: "missing account"}
	}
	resp, err := p.cachedWeeklyRace(ctx, req.IsPremium)
	if err != nil {
		msg := friendlyError(err)
		if msg == "" {
			log.Warn("mcsr weekly race fetch failed", zap.Error(err))
			msg = "stats lookup failed"
		}
		return gossiprpc.McsrWeeklyRaceReply{Player: account, Error: msg}
	}
	return buildWeeklyRaceReply(account, resp.Data.Leaderboard)
}

func buildWeeklyRaceReply(account string, board []weeklyRaceEntry) gossiprpc.McsrWeeklyRaceReply {
	if len(board) == 0 {
		return gossiprpc.McsrWeeklyRaceReply{Player: account, Empty: true}
	}
	reply := gossiprpc.McsrWeeklyRaceReply{
		Player:     account,
		LeaderName: board[0].Player.Nickname,
		LeaderTime: mcsrFormatTime(board[0].Time),
	}
	name := core.LowerASCII(account)
	for _, e := range board {
		if core.LowerASCII(e.Player.Nickname) == name {
			reply.PlayerTime = mcsrFormatTime(e.Time)
			reply.PlayerRank = e.Rank
			reply.HasPlayer = true
			break
		}
	}
	return reply
}
