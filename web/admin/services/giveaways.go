// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"ItsBagelBot/internal/domain/rpc/giveaways"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	giveawayListLimit    = 100
	giveawayDrawModel    = "crypto-rand-partial-fisher-yates-v1"
	selectionRandomDraw  = "random_draw"
	exclusionBanned      = "banned"
	errNoGiveawayMessage = "Giveaway service returned no campaign."
)

var persistedStatuses = []giveaways.Status{giveaways.StatusFrozen, giveaways.StatusDrawn, giveaways.StatusCancelled, "complete"}

type GiveawayCapabilities struct {
	NewAwardsEnabled         bool   `json:"newAwardsEnabled"`
	SchedulingEnabled        bool   `json:"schedulingEnabled"`
	ProviderMutationsEnabled bool   `json:"providerMutationsEnabled"`
	IntervalRuleVerified     bool   `json:"intervalRuleVerified"`
	Reason                   string `json:"reason,omitempty"`
}

type GiveawayEligibility struct {
	Eligible    int `json:"eligible"`
	Free        int `json:"free"`
	Premium     int `json:"premium"`
	Subscribers int `json:"subscribers"`
	Excluded    int `json:"excluded"`
}

type GiveawaySummary struct {
	Winners     int `json:"winners"`
	Months      int `json:"months"`
	TotalMonths any `json:"totalMonths"`
}

type GiveawayWire struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Reason      string           `json:"reason"`
	Status      giveaways.Status `json:"status"`
	WinnerCount int              `json:"winnerCount"`
	PrizeMonths int              `json:"prizeMonths"`
	CreatedAt   time.Time        `json:"createdAt"`
	DrawnAt     *time.Time       `json:"drawnAt,omitempty"`
	Version     uint64           `json:"version"`
}

type GiveawayWinnerWire struct {
	ID            string                 `json:"id"`
	UserID        string                 `json:"userId"`
	Login         string                 `json:"login"`
	SelectedAt    time.Time              `json:"selectedAt"`
	PrizeMonths   int                    `json:"prizeMonths"`
	AwardState    giveaways.AwardState   `json:"awardState"`
	BillingState  giveaways.BillingState `json:"billingState"`
	StartAt       *time.Time             `json:"startAt,omitempty"`
	EndAt         *time.Time             `json:"endAt,omitempty"`
	EmailState    giveaways.EmailState   `json:"emailState"`
	FailureReason string                 `json:"failureReason,omitempty"`
	RetryCount    uint64                 `json:"retryCount"`
}

type GiveawayAlertWire struct {
	ID               string     `json:"id"`
	AwardID          string     `json:"awardId"`
	Reason           string     `json:"reason"`
	PendingSince     time.Time  `json:"pendingSince"`
	UpcomingChargeAt *time.Time `json:"upcomingChargeAt,omitempty"`
}

type GiveawayExcludedWire struct {
	UserID     string `json:"userId"`
	Login      string `json:"login"`
	Reason     string `json:"reason"`
	Included   bool   `json:"included"`
	Includable bool   `json:"includable"`
}

type GiveawayDetailWire struct {
	GiveawayWire
	Winners          []GiveawayWinnerWire   `json:"winners"`
	Excluded         []GiveawayExcludedWire `json:"excluded"`
	PoolDigest       string                 `json:"poolDigest,omitempty"`
	AlgorithmVersion string                 `json:"algorithmVersion,omitempty"`
	SelectionMethod  string                 `json:"selectionMethod,omitempty"`
	EligibleCount    *int                   `json:"eligibleCount,omitempty"`
	Capabilities     *GiveawayCapabilities  `json:"capabilities,omitempty"`
}

type GiveawayPreviewWire struct {
	Eligible     GiveawayEligibility           `json:"eligible"`
	Exclusions   giveaways.PoolExclusionCounts `json:"exclusions"`
	Summary      GiveawaySummary               `json:"summary"`
	PoolDigest   string                        `json:"poolDigest,omitempty"`
	Capabilities *GiveawayCapabilities         `json:"capabilities,omitempty"`
	Excluded     []GiveawayExcludedWire        `json:"excluded"`
	Included     int                           `json:"included"`
}

type GiveawayRef struct {
	ActorID    string
	CampaignID string
}

type GiveawayDraftInput struct {
	ActorID     string
	WinnerCount int
	PrizeMonths int
}

type GiveawayCreateInput struct {
	GiveawayDraftInput
	Title  string
	Reason string
}

type GiveawayInclusionInput struct {
	GiveawayRef
	UserID  uint64
	Include bool
}

type GiveawayOperation struct {
	GiveawayRef
	PoolDigest      string
	IdempotencyKey  string
	ExpectedVersion uint64
}

type GiveawayRetryInput struct {
	ActorID string
	AwardID string
}

func giveawayMutation(actorID string) giveaways.Mutation {
	return giveaways.Mutation{ActorID: actorID, IdempotencyKey: uuid.NewString()}
}

func giveawayOperationMutation(op GiveawayOperation) giveaways.Mutation {
	return giveaways.Mutation{ActorID: op.ActorID, IdempotencyKey: op.IdempotencyKey, ExpectedVersion: op.ExpectedVersion}
}

func giveawayAsk[T any](ctx context.Context, s *Services, verb string, body any) (T, error) {
	return rpc.Request[T](ctx, s.RPC, rpc.Call{Subject: giveaways.AdminPrefix + "." + verb, Body: body, Timeout: rpc.WriteTimeout})
}

func giveawayCapabilities(raw giveaways.Capabilities) *GiveawayCapabilities {
	return &GiveawayCapabilities{
		NewAwardsEnabled:         raw.NewAwardsEnabled,
		SchedulingEnabled:        raw.SchedulingEnabled,
		ProviderMutationsEnabled: raw.ProviderMutations,
		IntervalRuleVerified:     raw.IntervalRuleVerified,
		Reason:                   raw.Reason,
	}
}

func giveawayCampaign(raw giveaways.Campaign) GiveawayWire {
	return GiveawayWire{
		ID: raw.ID, Title: raw.Title, Reason: raw.Reason, Status: raw.Status, WinnerCount: raw.WinnerCount,
		PrizeMonths: raw.PrizeMonths, CreatedAt: raw.CreatedAt, DrawnAt: raw.DrawnAt, Version: raw.Version,
	}
}

func giveawayEligibility(summary giveaways.PoolSummary) GiveawayEligibility {
	return GiveawayEligibility{
		Eligible: summary.Eligible, Free: summary.Free, Premium: summary.Premium,
		Subscribers: summary.Subscribers, Excluded: summary.Excluded,
	}
}

func giveawayTotalMonths(total string) any {
	number, err := strconv.ParseFloat(strings.TrimSpace(total), 64)
	if err != nil || !kit.IsSafeWhole(number) {
		return total
	}
	return int64(number)
}

func giveawaySummary(raw giveaways.PoolSummary) GiveawaySummary {
	return GiveawaySummary{Winners: raw.RequestedWinners, Months: raw.PrizeMonths, TotalMonths: giveawayTotalMonths(raw.TotalPrizeMonths)}
}

func giveawayAward(raw giveaways.Award, login string) GiveawayWinnerWire {
	return GiveawayWinnerWire{
		ID: raw.ID, UserID: strconv.FormatUint(raw.UserID, 10), Login: login, SelectedAt: raw.SelectedAt,
		PrizeMonths: raw.PrizeMonths, AwardState: raw.State, BillingState: raw.BillingState,
		StartAt: cmp.Or(raw.ConfirmedStart, raw.PlannedStart), EndAt: cmp.Or(raw.ConfirmedEnd, raw.PlannedEnd),
		EmailState: raw.EmailState, FailureReason: raw.FailureReason, RetryCount: raw.RetryCount,
	}
}

func giveawayAwards(raw []giveaways.Award) []GiveawayWinnerWire {
	out := make([]GiveawayWinnerWire, 0, len(raw))
	for _, award := range raw {
		out = append(out, giveawayAward(award, strconv.FormatUint(award.UserID, 10)))
	}
	return out
}

func giveawayExcluded(candidates []giveaways.Candidate) []GiveawayExcludedWire {
	out := []GiveawayExcludedWire{}
	for _, candidate := range candidates {
		if candidate.ExclusionReason == "" {
			continue
		}
		id := strconv.FormatUint(candidate.UserID, 10)
		out = append(out, GiveawayExcludedWire{
			UserID: id, Login: cmp.Or(candidate.Username, id), Reason: candidate.ExclusionReason,
			Included: candidate.IncludedBy != nil, Includable: candidate.ExclusionReason != exclusionBanned,
		})
	}
	return out
}

func giveawayPreviewWire(reply giveaways.PreviewReply) GiveawayPreviewWire {
	return GiveawayPreviewWire{
		Eligible: giveawayEligibility(reply.Summary), Exclusions: reply.Summary.Exclusions, Summary: giveawaySummary(reply.Summary),
		PoolDigest: reply.PoolDigest, Capabilities: giveawayCapabilities(reply.Capabilities),
		Excluded: giveawayExcluded(reply.Excluded), Included: reply.Summary.Included,
	}
}

func giveawayAlert(raw giveaways.Alert) GiveawayAlertWire {
	return GiveawayAlertWire{ID: raw.ID, AwardID: raw.AwardID, Reason: raw.Message, PendingSince: raw.FirstSeenAt, UpcomingChargeAt: raw.AffectedBoundary}
}

func persistedEligibleCount(status giveaways.Status, candidates []giveaways.Candidate) *int {
	if !slices.Contains(persistedStatuses, status) || len(candidates) == 0 {
		return nil
	}
	count := 0
	for _, candidate := range candidates {
		if candidate.Eligible {
			count++
		}
	}
	return &count
}

func applyDrawMetadata(detail *GiveawayDetailWire, draw *giveaways.Draw) {
	if draw == nil {
		return
	}
	detail.PoolDigest = draw.PoolDigest
	detail.AlgorithmVersion = draw.AlgorithmVersion
	if draw.AlgorithmVersion == giveawayDrawModel {
		detail.SelectionMethod = selectionRandomDraw
	}
}

func candidateLogins(candidates []giveaways.Candidate) map[uint64]string {
	logins := make(map[uint64]string, len(candidates))
	for _, candidate := range candidates {
		logins[candidate.UserID] = cmp.Or(candidate.Username, strconv.FormatUint(candidate.UserID, 10))
	}
	return logins
}

func (s *Services) GiveawaysList(ctx context.Context, actorID string) ([]GiveawayWire, error) {
	reply, err := giveawayAsk[giveaways.ListReply](ctx, s, giveaways.VerbList, giveaways.ListRequest{Mutation: giveawayMutation(actorID), Limit: giveawayListLimit})
	if err != nil {
		return nil, err
	}
	out := make([]GiveawayWire, 0, len(reply.Campaigns))
	for _, campaign := range reply.Campaigns {
		out = append(out, giveawayCampaign(campaign))
	}
	return out, nil
}

func (s *Services) GiveawayGet(ctx context.Context, ref GiveawayRef) (*GiveawayDetailWire, error) {
	reply, err := giveawayAsk[giveaways.GetReply](ctx, s, giveaways.VerbGet, giveaways.GetRequest{Mutation: giveawayMutation(ref.ActorID), CampaignID: ref.CampaignID})
	if err != nil {
		return nil, err
	}
	if reply.Campaign == nil {
		return nil, errors.New(errNoGiveawayMessage)
	}
	logins := candidateLogins(reply.Candidates)
	detail := &GiveawayDetailWire{
		GiveawayWire:  giveawayCampaign(*reply.Campaign),
		Winners:       make([]GiveawayWinnerWire, 0, len(reply.Awards)),
		Excluded:      giveawayExcluded(reply.Candidates),
		EligibleCount: persistedEligibleCount(reply.Campaign.Status, reply.Candidates),
		Capabilities:  giveawayCapabilities(reply.Capabilities),
	}
	for _, award := range reply.Awards {
		login := cmp.Or(logins[award.UserID], strconv.FormatUint(award.UserID, 10))
		detail.Winners = append(detail.Winners, giveawayAward(award, login))
	}
	applyDrawMetadata(detail, reply.Draw)
	return detail, nil
}

func (s *Services) giveawayPreview(ctx context.Context, request giveaways.PreviewRequest) (GiveawayPreviewWire, error) {
	reply, err := giveawayAsk[giveaways.PreviewReply](ctx, s, giveaways.VerbPreview, request)
	if err != nil {
		return GiveawayPreviewWire{}, err
	}
	return giveawayPreviewWire(reply), nil
}

func (s *Services) GiveawayPreviewDraft(ctx context.Context, in GiveawayDraftInput) (GiveawayPreviewWire, error) {
	return s.giveawayPreview(ctx, giveaways.PreviewRequest{Mutation: giveawayMutation(in.ActorID), WinnerCount: in.WinnerCount, PrizeMonths: in.PrizeMonths})
}

func (s *Services) GiveawayPreviewCampaign(ctx context.Context, ref GiveawayRef) (GiveawayPreviewWire, error) {
	return s.giveawayPreview(ctx, giveaways.PreviewRequest{Mutation: giveawayMutation(ref.ActorID), CampaignID: ref.CampaignID})
}

func (s *Services) GiveawayInclusion(ctx context.Context, in GiveawayInclusionInput) (GiveawayPreviewWire, error) {
	verb := giveaways.VerbExclude
	if in.Include {
		verb = giveaways.VerbInclude
	}
	reply, err := giveawayAsk[giveaways.PreviewReply](ctx, s, verb, giveaways.InclusionRequest{
		Mutation: giveawayMutation(in.ActorID), CampaignID: in.CampaignID, UserID: in.UserID,
	})
	if err != nil {
		return GiveawayPreviewWire{}, err
	}
	return giveawayPreviewWire(reply), nil
}

func (s *Services) GiveawayFreeze(ctx context.Context, op GiveawayOperation) error {
	_, err := giveawayAsk[giveaways.FreezeReply](ctx, s, giveaways.VerbFreeze, giveaways.FreezeRequest{
		Mutation: giveawayOperationMutation(op), CampaignID: op.CampaignID, PoolDigest: op.PoolDigest,
	})
	return err
}

func (s *Services) GiveawayDraw(ctx context.Context, op GiveawayOperation) error {
	_, err := giveawayAsk[giveaways.DrawReply](ctx, s, giveaways.VerbDraw, giveaways.DrawRequest{
		Mutation: giveawayOperationMutation(op), CampaignID: op.CampaignID,
	})
	return err
}

func (s *Services) GiveawayCreate(ctx context.Context, in GiveawayCreateInput) (GiveawayWire, error) {
	reply, err := giveawayAsk[giveaways.CreateReply](ctx, s, giveaways.VerbCreate, giveaways.CreateRequest{
		Mutation: giveawayMutation(in.ActorID), Title: in.Title, Reason: in.Reason, WinnerCount: in.WinnerCount, PrizeMonths: in.PrizeMonths,
	})
	if err != nil {
		return GiveawayWire{}, err
	}
	if reply.Campaign == nil {
		return GiveawayWire{}, errors.New(errNoGiveawayMessage)
	}
	return giveawayCampaign(*reply.Campaign), nil
}

func (s *Services) GiveawayRetry(ctx context.Context, in GiveawayRetryInput) error {
	_, err := giveawayAsk[giveaways.AwardRetryReply](ctx, s, giveaways.VerbRetry, giveaways.AwardRetryRequest{
		Mutation: giveawayMutation(in.ActorID), AwardID: in.AwardID,
	})
	return err
}

func (s *Services) GiveawayAlerts(ctx context.Context, actorID string) ([]GiveawayAlertWire, error) {
	reply, err := giveawayAsk[giveaways.ListAlertsReply](ctx, s, giveaways.VerbAlerts, giveaways.ListAlertsRequest{
		Mutation: giveawayMutation(actorID), UnresolvedOnly: true, Limit: giveawayListLimit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]GiveawayAlertWire, 0, len(reply.Alerts))
	for _, alert := range reply.Alerts {
		out = append(out, giveawayAlert(alert))
	}
	return out, nil
}

func (s *Services) GiveawayHistory(ctx context.Context, actorID, userID string) ([]GiveawayWinnerWire, error) {
	reply, err := giveawayAsk[giveaways.HistoryReply](ctx, s, giveaways.VerbHistory, giveaways.HistoryRequest{
		Mutation: giveawayMutation(actorID), UserID: userID,
	})
	if err != nil {
		return nil, err
	}
	return giveawayAwards(reply.Awards), nil
}
