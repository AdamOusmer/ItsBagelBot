// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"time"

	"ItsBagelBot/internal/analytics"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/trial"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	valkey "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	trialPromotionEvery = 30 * time.Second
	trialClaimTimeout   = 2 * time.Minute
	trialPromotedDone   = "done"
)

type TrialPromoter interface {
	PromoteTrial(ctx context.Context, broadcasterID uint64) error
}

type TrialPromotion struct {
	analytics *analytics.Recorder
	store     valkey.Client
	promoter  TrialPromoter
	log       *zap.Logger
}

func NewTrialPromotion(store valkey.Client, promoter TrialPromoter, log *zap.Logger) *TrialPromotion {
	return &TrialPromotion{store: store, promoter: promoter, log: log}
}

func (t *TrialPromotion) Run(ctx context.Context) {
	sweepEvery(ctx, trialPromotionEvery, t.Sweep)
}

func (t *TrialPromotion) Sweep(ctx context.Context) {
	ids, err := pkg_valkey.ZRangeAll(ctx, t.store, trial.HistoryKey)
	if err != nil {
		t.log.Debug("trial promotion sweep unavailable", zap.Error(err))
		return
	}
	for _, id := range ids {
		if err := t.promote(ctx, id); err != nil {
			t.log.Warn("trial counter promotion failed", zap.String("broadcaster_id", id), zap.Error(err))
		}
	}
}

func (t *TrialPromotion) promote(ctx context.Context, id string) error {
	claim := pkg_valkey.AgedClaim{
		Key:       trial.BroadcasterID(id).ChannelKey(),
		Guard:     "state",
		Want:      string(trial.StatePromoted),
		Field:     "counters_promoted",
		DoneValue: trialPromotedDone,
		MaxAge:    trialClaimTimeout,
	}
	claimed, err := claim.Claim(ctx, t.store, time.Now())
	if err != nil || !claimed {
		return err
	}
	userID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return err
	}
	if err := t.promoter.PromoteTrial(ctx, userID); err != nil {
		return err
	}
	if err := claim.Done(ctx, t.store); err != nil {
		return err
	}
	t.analytics.Count(catalog.Lifecycle, "trial_promoted")
	return nil
}
