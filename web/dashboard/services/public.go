// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/consent"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/console/platform/resilience"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	liveTimeout     = 200 * time.Millisecond
	snapshotTimeout = 250 * time.Millisecond
	snapshotFloor   = 1
	standingsWait   = 4 * time.Second
	feedWait        = 4 * time.Second
	recentWait      = 2 * time.Second
	winnersShown    = 10
	counterDigits   = 19
)

var liveCountersBreaker = resilience.NewBreaker(3, 5*time.Second)

func (s *Services) PublicPageVisible(ctx context.Context, userID twitchID, page Page) (bool, error) {
	flags, err := s.PageToggles(ctx, userID)
	return flags.On(page), err
}

type PublicLoyalty struct {
	Enabled    bool
	PointsName string
}

func (s *Services) PublicLoyalty(ctx context.Context, userID twitchID) (PublicLoyalty, error) {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return PublicLoyalty{}, err
	}
	row := ModuleRow(rows, catalog.ModLoyalty)
	if row == nil {
		return PublicLoyalty{}, nil
	}
	return PublicLoyalty{Enabled: row.IsEnabled, PointsName: pointsName(row.Configs)}, nil
}

func pointsName(configs []byte) string {
	var raw struct {
		PointsName any `json:"pointsName"`
	}
	if json.Unmarshal(configs, &raw) != nil || raw.PointsName == nil {
		return ""
	}
	if name, ok := raw.PointsName.(string); ok {
		return name
	}
	return fmt.Sprint(raw.PointsName)
}

type PublicStanding = Standing

type PublicFreeze struct {
	ID        string
	AsOf      int64
	ExpiresAt int64
}

type PublicStandingsPage struct {
	Rows   []PublicStanding
	Total  int
	Freeze *PublicFreeze
}

type PublicStandingsRequest struct {
	Limit       int
	Offset      int
	ViewerID    string
	ViewerLogin string
	FreezeID    string
	Live        bool
}

func (s *Services) PublicStandings(ctx context.Context, userID string, req PublicStandingsRequest) (PublicStandingsPage, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbTopGet, rpc.Call{Body: loyaltyrpc.Request{
		UserID: userID, Limit: req.Limit, Offset: req.Offset, ViewerID: req.ViewerID, ViewerLogin: req.ViewerLogin,
		FreezeID: req.FreezeID, Live: req.Live,
	}, Timeout: standingsWait})
	if err != nil {
		return PublicStandingsPage{}, err
	}
	page := PublicStandingsPage{Rows: make([]PublicStanding, 0, len(reply.Top)), Total: int(reply.Total)}
	for _, balance := range reply.Top {
		row, rowErr := standing(balance)
		if rowErr != nil {
			return PublicStandingsPage{}, rowErr
		}
		page.Rows = append(page.Rows, row)
	}
	if reply.FreezeID != "" {
		page.Freeze = &PublicFreeze{ID: reply.FreezeID, AsOf: reply.FrozenAsOf, ExpiresAt: reply.ExpiresAt}
	}
	return page, nil
}

type PublicGiveawayWinner struct {
	RoundID string `json:"round_id"`
	Slot    int    `json:"slot"`
	Login   string `json:"login"`
	Prize   string `json:"prize"`
	WonAt   int64  `json:"won_at"`
}

type PublicGiveaways struct {
	Winners  []PublicGiveawayWinner
	Degraded bool
}

func (s *Services) PublicGiveawayWinners(ctx context.Context, userID string) PublicGiveaways {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return PublicGiveaways{Winners: []PublicGiveawayWinner{}, Degraded: true}
	}
	if row := ModuleRow(rows, catalog.ModGiveaway); row == nil || !row.IsEnabled {
		return PublicGiveaways{Winners: []PublicGiveawayWinner{}}
	}
	subject := s.Config.Subjects.Modules + modulesrpc.GiveawaySuffix + "." + modulesrpc.VerbGiveawayRecent
	reply, err := rpc.Request[modulesrpc.GiveawayReply](ctx, s.RPC, rpc.Call{Subject: subject, Body: modulesrpc.GiveawayRequest{UserID: userID, Limit: winnersShown}, Timeout: recentWait})
	if err != nil {
		return PublicGiveaways{Winners: []PublicGiveawayWinner{}, Degraded: true}
	}
	winners := make([]PublicGiveawayWinner, 0, len(reply.Winners))
	for _, w := range reply.Winners {
		winners = append(winners, PublicGiveawayWinner{RoundID: w.RoundID, Slot: w.Slot, Login: w.Login, Prize: w.Prize, WonAt: w.WonAt})
	}
	return PublicGiveaways{Winners: winners}
}

func ParseCounter(raw string) (string, bool) {
	digits := strings.TrimSpace(raw)
	if digits == "" || len(digits) > counterDigits {
		return "", false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return "", false
		}
	}
	value, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return "", false
	}
	return strconv.FormatInt(value, 10), true
}

func (s *Services) PublicLiveTotals(ctx context.Context, userID string, names []string) map[string]string {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil
	}
	counters := make([]projection.CounterName, len(names))
	for i, name := range names {
		counters[i] = projection.CounterName(name)
	}
	totals, err := resilience.Do(ctx, liveCountersBreaker, liveTimeout, func(ctx context.Context) (liveTotals, error) {
		values, seeded, err := s.Projection.GetLiveCounters(ctx, id, counters)
		return liveTotals{values: values, seeded: seeded}, err
	})
	if err != nil || !totals.seeded {
		return nil
	}
	out := make(map[string]string, len(names))
	for _, name := range names {
		out[name] = strconv.FormatInt(totals.values[projection.CounterName(name)], 10)
	}
	return out
}

type liveTotals struct {
	values map[projection.CounterName]int64
	seeded bool
}

type liveBoard struct {
	members []string
	seeded  bool
}

type PublicRanked struct {
	ID    string
	Count string
}

func (s *Services) PublicLiveBoard(ctx context.Context, name string, limit int64) (ranked []PublicRanked, ok bool) {
	board, err := resilience.Do(ctx, liveCountersBreaker, liveTimeout, func(ctx context.Context) (liveBoard, error) {
		members, seeded, err := s.Projection.BoardTop(ctx, projection.CounterName(name), limit)
		return liveBoard{members: members, seeded: seeded}, err
	})
	if err != nil || !board.seeded {
		return nil, false
	}
	ranked = make([]PublicRanked, 0, len(board.members))
	for _, member := range board.members {
		entry, valid := rankedMember(member)
		if !valid {
			return nil, false
		}
		ranked = append(ranked, entry)
	}
	return ranked, true
}

func validRankedShape(count, id string) bool {
	if len(count) != counterDigits || id == "" {
		return false
	}
	return id[0] != '0'
}

func rankedMember(member string) (PublicRanked, bool) {
	count, id, split := strings.Cut(member, ":")
	if !split || !validRankedShape(count, id) {
		return PublicRanked{}, false
	}
	value, valid := ParseCounter(count)
	if _, numeric := ParseCounter(id); !valid || !numeric {
		return PublicRanked{}, false
	}
	return PublicRanked{ID: id, Count: value}, true
}

func (s *Services) PublicFeedBoard(ctx context.Context, limit int) (modulesrpc.FeedBoardReply, error) {
	return rpc.Request[modulesrpc.FeedBoardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Modules + ".personality.feed.board", Body: modulesrpc.FeedBoardRequest{Limit: limit}, Timeout: feedWait})
}

type SnapshotOptions[T any] struct {
	Key     string
	TTL     time.Duration
	Load    func(context.Context) (T, error)
	Publish func(T) bool
}

func SharedSnapshot[T any](ctx context.Context, s *Services, opts SnapshotOptions[T]) (T, error) {
	kv := pkgvalkey.NewKV(s.Valkey)
	var value T
	getCtx, cancelGet := context.WithTimeout(ctx, snapshotTimeout)
	hit, found := kv.GetString(getCtx, opts.Key)
	cancelGet()
	if found && json.Unmarshal([]byte(hit), &value) == nil {
		return value, nil
	}
	fresh, err := opts.Load(ctx)
	if err != nil || !opts.Publish(fresh) {
		return fresh, err
	}
	body, err := json.Marshal(fresh)
	if err != nil {
		return fresh, nil
	}
	setCtx, cancelSet := context.WithTimeout(ctx, snapshotTimeout)
	defer cancelSet()
	_ = kv.SetMillis(setCtx, opts.Key, string(body), max(opts.TTL, snapshotFloor*time.Millisecond))
	return fresh, nil
}

type MarketingLink struct {
	Status      consent.MarketingStatus
	MaskedEmail string
	Locale      string
}

func (s *Services) MarketingLink(ctx context.Context, token string) (MarketingLink, error) {
	reply, err := rpc.Request[usersrpc.MarketingTokenGetReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbMarketingTokenGet), Body: usersrpc.MarketingTokenGetRequest{Token: token}, Timeout: rpc.ReadTimeout})
	return MarketingLink{Status: reply.Status, MaskedEmail: reply.MaskedEmail, Locale: reply.Locale}, err
}

func (s *Services) WithdrawMarketing(ctx context.Context, token string, source consent.Source) error {
	request := usersrpc.MarketingTokenSetRequest{Token: token, Status: consent.Withdrawn, Source: source}
	reply, err := rpc.Request[usersrpc.MarketingTokenSetReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbMarketingTokenSet), Body: request, Timeout: rpc.WriteTimeout})
	return refusedUnlessOK(reply.OK, err)
}

func refusedUnlessOK(ok bool, err error) error {
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("Marketing write refused")
	}
	return nil
}
