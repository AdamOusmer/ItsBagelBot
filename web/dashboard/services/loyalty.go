// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	giveawaysrpc "ItsBagelBot/internal/domain/rpc/giveaways"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/rpc"

	"go.uber.org/zap"
)

const (
	freezeSetTimeout = 30 * time.Second
	drawTimeout      = 10 * time.Second
	prizesTimeout    = 3 * time.Second
	topStandings     = 10
	dashboardSource  = "dashboard"
)

var int64Digits = regexp.MustCompile(`^-?\d{1,19}$`)

type FreezeView struct {
	AsOf      int64 `json:"asOf"`
	ExpiresAt int64 `json:"expiresAt"`
}

type FreezeStamp struct {
	ID        string `json:"id"`
	AsOf      int64  `json:"asOf"`
	ExpiresAt int64  `json:"expiresAt"`
}

type Standing struct {
	ViewerID     string `json:"viewerId"`
	ViewerLogin  string `json:"viewerLogin"`
	ViewerName   string `json:"viewerName"`
	Points       string `json:"points"`
	WatchSeconds uint64 `json:"watchSeconds"`
	Rank         int64  `json:"rank,omitempty"`
}

type StandingsPage struct {
	Rows   []Standing   `json:"rows"`
	Total  int64        `json:"total"`
	Freeze *FreezeStamp `json:"freeze"`
}

type DrawVerb string

type GiveawayActor struct {
	UserID  string
	ActorID string
}

type LiveGiveaways struct {
	Rounds   []drawrpc.GiveawayRound `json:"rounds"`
	Degraded bool                    `json:"degraded"`
}

type EligibleCount struct {
	Count int64 `json:"count"`
}

type DrawRefusal struct {
	Refusal *rpc.Error
	Reason  string
}

func (e *DrawRefusal) Error() string { return e.Refusal.Message }

type PrizeAward struct {
	ID             string     `json:"id"`
	PrizeMonths    int        `json:"prizeMonths"`
	State          string     `json:"state"`
	BillingState   string     `json:"billingState"`
	EmailState     string     `json:"emailState"`
	PlannedStart   *time.Time `json:"plannedStart,omitempty"`
	PlannedEnd     *time.Time `json:"plannedEnd,omitempty"`
	ConfirmedStart *time.Time `json:"confirmedStart,omitempty"`
	ConfirmedEnd   *time.Time `json:"confirmedEnd,omitempty"`
	SelectedAt     time.Time  `json:"selectedAt"`
	FailureReason  string     `json:"failureReason,omitempty"`
	RetryCount     uint64     `json:"retryCount"`
}

const loyaltyTimeout = 4 * time.Second

func callLoyalty[T any](ctx context.Context, s *Services, verb loyaltyrpc.Verb, call rpc.Call) (T, error) {
	if call.Timeout == 0 {
		call.Timeout = loyaltyTimeout
	}
	call.Subject = s.Config.Subjects.Loyalty + "." + string(verb)
	return rpc.Request[T](ctx, s.RPC, call)
}

func int64Text(raw string) (string, error) {
	digits := strings.TrimSpace(raw)
	if !int64Digits.MatchString(digits) {
		return "", errors.New("invalid point balance from loyalty")
	}
	value, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return "", errors.New("invalid point balance from loyalty")
	}
	return strconv.FormatInt(value, 10), nil
}

func exactPoints(b loyaltyrpc.Balance) (string, error) {
	if b.PointsExact != "" {
		return int64Text(b.PointsExact)
	}
	if !kit.IsSafeWhole(float64(b.Points)) {
		return "", errors.New("invalid point balance from loyalty")
	}
	return strconv.FormatInt(b.Points, 10), nil
}

func standing(b loyaltyrpc.Balance) (Standing, error) {
	points, err := exactPoints(b)
	if err != nil {
		return Standing{}, err
	}
	return Standing{
		ViewerID: b.ViewerID, ViewerLogin: b.ViewerLogin, ViewerName: b.ViewerName,
		Points: points, WatchSeconds: b.WatchSeconds, Rank: b.Rank,
	}, nil
}

func freezeView(times loyaltyrpc.FreezeTimes) *FreezeView {
	if times.FrozenAsOf == 0 || times.ExpiresAt == 0 {
		return nil
	}
	return &FreezeView{AsOf: times.FrozenAsOf, ExpiresAt: times.ExpiresAt}
}

func freezeStamp(stamp loyaltyrpc.FreezeStamp) *FreezeStamp {
	if stamp.FreezeID == "" {
		return nil
	}
	return &FreezeStamp{ID: stamp.FreezeID, AsOf: stamp.FrozenAsOf, ExpiresAt: stamp.ExpiresAt}
}

func (s *Services) ResetPoints(ctx context.Context, userID string) (int64, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbBalanceReset, rpc.Call{Body: loyaltyrpc.Request{UserID: userID}})
	return reply.Total, err
}

func (s *Services) ReadFreeze(ctx context.Context, userID string) (*FreezeView, error) {
	reply, err := callLoyalty[loyaltyrpc.FreezeView](ctx, s, loyaltyrpc.VerbFreezeGet, rpc.Call{Body: loyaltyrpc.FreezeGetRequest{UserID: userID}})
	if err != nil || !reply.Active {
		return nil, err
	}
	return freezeView(reply.FreezeTimes), nil
}

type freezeSet struct {
	loyaltyrpc.FreezeSetRequest
	ActorID string `json:"actor_id"`
}

type freezeRelease struct {
	loyaltyrpc.FreezeReleaseRequest
	ActorID string `json:"actor_id"`
}

func (s *Services) FreezeStandings(ctx context.Context, actor GiveawayActor, minutes int) error {
	req := freezeSet{FreezeSetRequest: loyaltyrpc.FreezeSetRequest{UserID: actor.UserID, Minutes: minutes}, ActorID: actor.ActorID}
	reply, err := callLoyalty[loyaltyrpc.FreezeTimes](ctx, s, loyaltyrpc.VerbFreezeSet, rpc.Call{Body: req, Timeout: freezeSetTimeout})
	if err != nil {
		return err
	}
	if freezeView(reply) == nil {
		return errors.New("empty leaderboard pause reply")
	}
	return nil
}

func (s *Services) UnfreezeStandings(ctx context.Context, actor GiveawayActor) error {
	req := freezeRelease{FreezeReleaseRequest: loyaltyrpc.FreezeReleaseRequest{UserID: actor.UserID}, ActorID: actor.ActorID}
	_, err := callLoyalty[loyaltyrpc.FreezeReleased](ctx, s, loyaltyrpc.VerbFreezeRelease, rpc.Call{Body: req})
	return err
}

func (s *Services) TopStandings(ctx context.Context, userID string) (StandingsPage, error) {
	reply, err := callLoyalty[loyaltyrpc.Reply](ctx, s, loyaltyrpc.VerbTopGet, rpc.Call{Body: loyaltyrpc.Request{UserID: userID, Limit: topStandings}})
	if err != nil {
		return StandingsPage{}, err
	}
	rows := make([]Standing, 0, len(reply.Top))
	for _, b := range reply.Top {
		row, err := standing(b)
		if err != nil {
			return StandingsPage{}, err
		}
		rows = append(rows, row)
	}
	return StandingsPage{Rows: rows, Total: reply.Total, Freeze: freezeStamp(reply.FreezeStamp)}, nil
}

func (s *Services) RaffleStatus(ctx context.Context, userID string) (drawrpc.RaffleStatus, error) {
	req := drawrpc.RaffleStatusRequest{UserID: userID, Source: dashboardSource}
	return rpc.Request[drawrpc.RaffleStatus](ctx, s.RPC, rpc.Call{Subject: drawrpc.RaffleStatusSubject, Body: req, Timeout: loyaltyTimeout})
}

func drawSubject(verb string) string { return drawrpc.GiveawayPrefix + "." + verb }

func (s *Services) LiveGiveaways(ctx context.Context, userID string) LiveGiveaways {
	req := drawrpc.GiveawayRequest{UserID: userID, Source: dashboardSource}
	reply, err := rpc.Request[drawrpc.GiveawayReply](ctx, s.RPC, rpc.Call{Subject: drawSubject(drawrpc.VerbGiveawayLive), Body: req, Timeout: drawTimeout})
	if err != nil {
		s.Log.Warn("giveaways live unavailable", zap.Error(err))
		return LiveGiveaways{Rounds: []drawrpc.GiveawayRound{}, Degraded: true}
	}
	rounds := []drawrpc.GiveawayRound{}
	if reply.Rounds != nil {
		rounds = *reply.Rounds
	}
	return LiveGiveaways{Rounds: rounds, Degraded: false}
}

func (s *Services) EligibleCount(ctx context.Context, userID, preset string) (*EligibleCount, error) {
	req := drawrpc.GiveawayRequest{UserID: userID, Source: dashboardSource, Preset: preset}
	reply, err := rpc.Request[drawrpc.GiveawayReply](ctx, s.RPC, rpc.Call{Subject: drawSubject(drawrpc.VerbGiveawayEligibleCount), Body: req, Timeout: drawTimeout})
	if err != nil || reply.Count == nil {
		return nil, err
	}
	return &EligibleCount{Count: *reply.Count}, nil
}

func (s *Services) MutateGiveaway(ctx context.Context, verb DrawVerb, actor GiveawayActor, input drawrpc.GiveawayRequest) error {
	input.UserID, input.Source, input.ActorID = actor.UserID, dashboardSource, actor.ActorID
	reply, err := rpc.Reply[drawrpc.GiveawayReply](ctx, s.RPC, rpc.Call{Subject: drawSubject(string(verb)), Body: input, Timeout: drawTimeout})
	if err != nil {
		return err
	}
	return settleDraw(reply.Refusal, reply.Reason, reply.Done)
}

func settleDraw(refused domainrpc.Refusal, reason string, done bool) error {
	if refused.Error != "" {
		return &DrawRefusal{Refusal: rpc.Refusal(refused.Error, rpc.Code(refused.Code)), Reason: reason}
	}
	if !done {
		return errors.New("draw mutation returned no completion")
	}
	return nil
}

func (s *Services) PastWinners(ctx context.Context, userID string, limit, offset int) ([]modulesrpc.GiveawayWinner, error) {
	subject := s.Config.Subjects.Modules + modulesrpc.GiveawaySuffix + "." + modulesrpc.VerbGiveawayRecent
	req := modulesrpc.GiveawayRequest{UserID: userID, Limit: limit, Offset: offset}
	reply, err := rpc.Request[modulesrpc.GiveawayReply](ctx, s.RPC, rpc.Call{Subject: subject, Body: req, Timeout: rpc.ReadTimeout})
	if err != nil {
		return nil, err
	}
	if reply.Winners == nil {
		return []modulesrpc.GiveawayWinner{}, nil
	}
	return reply.Winners, nil
}

func (s *Services) GiveawayPrizes(ctx context.Context, userID string) ([]PrizeAward, error) {
	reply, err := rpc.Request[giveawaysrpc.MineReply](ctx, s.RPC, rpc.Call{Subject: giveawaysrpc.MineSubject, Body: giveawaysrpc.MineRequest{UserID: userID}, Timeout: prizesTimeout})
	if err != nil {
		return nil, err
	}
	awards := make([]PrizeAward, 0, len(reply.Awards))
	for _, a := range reply.Awards {
		awards = append(awards, PrizeAward{
			ID: a.ID, PrizeMonths: a.PrizeMonths, State: string(a.State), BillingState: string(a.BillingState),
			EmailState: string(a.EmailState), PlannedStart: a.PlannedStart, PlannedEnd: a.PlannedEnd,
			ConfirmedStart: a.ConfirmedStart, ConfirmedEnd: a.ConfirmedEnd, SelectedAt: a.SelectedAt,
			FailureReason: a.FailureReason, RetryCount: a.RetryCount,
		})
	}
	return awards, nil
}
