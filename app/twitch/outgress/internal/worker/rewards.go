// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	rewardResultWriteTimeout = 2 * time.Second

	errRewardsBusy expectedNackError = "another reward change for this channel is in progress"
)

var errRewardSnapshotsUnavailable = errors.New("outgress reward snapshot store unavailable")

func (w *Worker) processRewardUpdate(ctx context.Context, payload *outgress.Message) error {
	var change outgress.RewardUpdate
	if err := codec.Unmarshal(payload.Payload, &change); err != nil || payload.RewardID == "" {
		w.log.Error("dropping reward update: bad message",
			zap.String("broadcaster_id", payload.BroadcasterID),
			zap.String("reward_id", payload.RewardID))
		return nil
	}
	payload.As = outgress.AsBroadcaster
	return w.rewardUpdateResult(ctx, payload, w.applyRewardUpdate(ctx, payload, change))
}

func (w *Worker) applyRewardUpdate(ctx context.Context, payload *outgress.Message, change outgress.RewardUpdate) error {
	if w.rewardSnapshots == nil {
		return w.changeReward(ctx, payload, change)
	}
	return w.holdingRewardChanges(ctx, payload.BroadcasterID, func() error {
		return w.changeReward(ctx, payload, change)
	})
}

func (w *Worker) changeReward(ctx context.Context, payload *outgress.Message, change outgress.RewardUpdate) error {
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	if change.ResetOnStreamEnd {
		if err := w.stageSnapshot(ctx, payload, change); err != nil {
			return err
		}
	}
	patch := rewardUpdatePatch(change)
	err := w.patchReward(ctx, rewardRef{payload.BroadcasterID, payload.RewardID}, patch)
	if !change.ResetOnStreamEnd {
		return err
	}
	return w.settleSnapshot(ctx, payload, change, err)
}

func (w *Worker) readReward(ctx context.Context, reward rewardRef) (twitch.CustomReward, error) {
	var current twitch.CustomReward
	err := w.guardedCall(ctx, twitch.IdentityBroadcaster, reward.broadcasterID, func(ctx context.Context) (err error) {
		current, err = w.twitch.GetManageableReward(ctx, reward.broadcasterID, reward.rewardID)
		return err
	})
	return current, err
}

func (w *Worker) patchReward(ctx context.Context, reward rewardRef, patch twitch.RewardPatch) error {
	return w.guardedCall(ctx, twitch.IdentityBroadcaster, reward.broadcasterID, func(ctx context.Context) error {
		return w.twitch.PatchCustomReward(ctx, reward.broadcasterID, reward.rewardID, patch)
	})
}

func rewardUpdatePatch(change outgress.RewardUpdate) twitch.RewardPatch {
	patch := twitch.RewardPatch{IsEnabled: change.Enabled, Cost: change.Cost, IsPaused: change.Paused}
	if change.GlobalCooldownSeconds == nil {
		return patch
	}
	enabled := *change.GlobalCooldownSeconds > 0
	patch.IsGlobalCooldownEnabled = &enabled
	if enabled {
		patch.GlobalCooldownSeconds = change.GlobalCooldownSeconds
	}
	return patch
}

// Saved before the patch: a change that applied without an answer would otherwise be read back as the value to restore.
func (w *Worker) stageSnapshot(ctx context.Context, payload *outgress.Message, change outgress.RewardUpdate) error {
	if w.rewardSnapshots == nil {
		return errRewardSnapshotsUnavailable
	}
	reward := rewardRef{payload.BroadcasterID, payload.RewardID}
	saved, recordable, err := w.rewardSnapshots.recordable(ctx, reward)
	if err != nil || !recordable {
		return err
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	current, err := w.readReward(ctx, reward)
	if err != nil {
		return err
	}
	return w.rewardSnapshots.stage(ctx, reward, saved.refreshed(current), change)
}

func (w *Worker) settleSnapshot(ctx context.Context, payload *outgress.Message, change outgress.RewardUpdate, patchErr error) error {
	reward := rewardRef{payload.BroadcasterID, payload.RewardID}
	switch {
	case patchErr == nil:
		return w.rewardSnapshots.commit(ctx, reward, change)
	case rewardUnchanged(patchErr):
		if err := w.rewardSnapshots.commit(ctx, reward, outgress.RewardUpdate{}); err != nil {
			w.log.Warn("failed to clear a refused change from the reward snapshot", zap.String("reward_id", payload.RewardID), zap.Error(err))
		}
	}
	return patchErr
}

func (w *Worker) holdingRewardChanges(ctx context.Context, broadcasterID string, do func() error) error {
	lock := w.rewardSnapshots.changeLock(broadcasterID, uuid.NewString())
	if err := awaitRewardLock(ctx, lock); err != nil {
		return err
	}
	defer w.releaseRewardLock(broadcasterID, lock)
	return do()
}

func awaitRewardLock(ctx context.Context, lock pkg_valkey.OwnerLock) error {
	deadline := time.Now().Add(rewardChangeLockWait)
	for {
		won, err := lock.Acquire(ctx, rewardRestoreLockTTL)
		if err != nil || won {
			return err
		}
		if time.Now().After(deadline) {
			return errRewardsBusy
		}
		if err := utils.Sleep(ctx, rewardChangeLockPoll); err != nil {
			return err
		}
	}
}

func (w *Worker) releaseRewardLock(broadcasterID string, lock pkg_valkey.OwnerLock) {
	releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := lock.Release(releaseCtx); err != nil {
		w.log.Warn("failed to release reward lock", zap.String("broadcaster_id", broadcasterID), zap.Error(err))
	}
}

func (w *Worker) rewardUpdateResult(ctx context.Context, payload *outgress.Message, err error) error {
	fields := []zap.Field{
		zap.String("broadcaster_id", payload.BroadcasterID),
		zap.String("reward_id", payload.RewardID),
		zap.Error(err),
	}
	switch {
	case err == nil:
		w.recordRewardResult(ctx, payload, outgress.RewardResultOK)
		return nil
	case rewardRefused(err):
		w.log.Warn("dropping reward update: "+outgress.RewardResultNotManageable, fields...)
		w.recordRewardResult(ctx, payload, rewardRefusalResult(err))
	case redemptionPermanent(err):
		w.log.Warn("dropping reward update: permanent rejection", fields...)
		w.recordRewardResult(ctx, payload, outgress.RewardResultRejected)
	default:
		w.log.Warn("reward update failed, will retry", fields...)
		return err
	}
	noticeError(ctx, err)
	return nil
}

func rewardRefused(err error) bool {
	return errors.Is(err, twitch.ErrRewardNotManageable) || errors.Is(err, twitch.ErrRewardNotFound)
}

func rewardUnchanged(err error) bool {
	if rewardRefused(err) || admissionDenied(err) {
		return true
	}
	return twitch.Classify(err) != twitch.Retryable
}

func admissionDenied(err error) bool {
	return errors.Is(err, errAdmissionUnread) || errors.Is(err, errLifecycleStopped)
}

func rewardRefusalResult(err error) string {
	if errors.Is(err, twitch.ErrRewardNotFound) {
		return outgress.RewardResultNotFound
	}
	return outgress.RewardResultNotManageable
}

func namesARunStep(payload *outgress.Message) bool {
	return payload.RunID != "" && payload.ActionSlot != ""
}

func (w *Worker) recordRewardResult(ctx context.Context, payload *outgress.Message, result string) {
	if w.rewardSnapshots == nil || !namesARunStep(payload) {
		return
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rewardResultWriteTimeout)
	defer cancel()
	if err := w.rewardSnapshots.recordResult(writeCtx, payload, result); err != nil {
		w.log.Warn("failed to record reward result", zap.String("run_id", payload.RunID), zap.Error(err))
	}
}

// Covers every way a delivery can run out: Twitch errors, a held lock, a pause, and batch items never reached.
func (w *Worker) recordExhaustedRewards(ctx context.Context, payload *outgress.Message) {
	if payload.Type != outgress.TypeBatch {
		w.recordExhaustedReward(ctx, payload, payload.BroadcasterID)
		return
	}
	var batch outgress.Batch
	if decodeBatch(payload.Payload, &batch) != nil {
		return
	}
	for i := range batch.Items {
		w.recordExhaustedReward(ctx, &batch.Items[i], payload.BroadcasterID)
	}
}

func (w *Worker) recordExhaustedReward(ctx context.Context, item *outgress.Message, broadcasterID string) {
	if item.Type != outgress.TypeRewardUpdate {
		return
	}
	if item.BroadcasterID == "" {
		item.BroadcasterID = broadcasterID
	}
	w.recordRewardResult(ctx, item, outgress.RewardResultUnconfirmed)
}

func (w *Worker) processRewardRestore(ctx context.Context, payload *outgress.Message) error {
	if w.rewardSnapshots == nil {
		return errRewardSnapshotsUnavailable
	}
	payload.As = outgress.AsBroadcaster
	lock := w.rewardSnapshots.restoreLock(payload.BroadcasterID, uuid.NewString())
	won, err := lock.Acquire(ctx, rewardRestoreLockTTL)
	if err != nil || !won {
		return err
	}
	defer w.releaseRewardLock(payload.BroadcasterID, lock)
	return w.holdingRewardChanges(ctx, payload.BroadcasterID, func() error {
		return w.restoreRewards(ctx, payload)
	})
}

func (w *Worker) restoreRewards(ctx context.Context, payload *outgress.Message) error {
	saved, err := w.rewardSnapshots.all(ctx, payload.BroadcasterID)
	if err != nil {
		return err
	}
	for rewardID, snapshot := range saved {
		if err := w.restoreReward(ctx, payload, rewardID, snapshot); err != nil {
			return err
		}
	}
	return nil
}

// Only limiter and store errors return here, for redelivery; a Twitch refusal keeps its snapshot for the next stream end without blocking the other rewards.
func (w *Worker) restoreReward(ctx context.Context, payload *outgress.Message, rewardID string, snapshot rewardSnapshot) error {
	reward := rewardRef{payload.BroadcasterID, rewardID}
	if snapshot.Set == nil {
		return w.putRewardBack(ctx, payload, reward, snapshot)
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	current, err := w.readReward(ctx, reward)
	if err != nil {
		return w.finishRestore(ctx, reward, err)
	}
	return w.putRewardBack(ctx, payload, reward, snapshot.stillSet(current))
}

func (s rewardSnapshot) refreshed(current twitch.CustomReward) rewardSnapshot {
	owed := s.stillSet(current)
	owed.Enabled = cmp.Or(owed.Enabled, &current.IsEnabled)
	owed.Cost = cmp.Or(owed.Cost, &current.Cost)
	owed.Paused = cmp.Or(owed.Paused, &current.IsPaused)
	if owed.GlobalCooldownEnabled != nil {
		return owed
	}
	owed.GlobalCooldownEnabled = &current.GlobalCooldownEnabled
	if current.GlobalCooldownSeconds > 0 {
		owed.GlobalCooldownSeconds = &current.GlobalCooldownSeconds
	}
	return owed
}

func (s rewardSnapshot) stillSet(current twitch.CustomReward) rewardSnapshot {
	if s.Set == nil {
		return s
	}
	set := *s.Set
	sent := append([]outgress.RewardUpdate{set}, s.Tried...)
	if !held(sent, func(u outgress.RewardUpdate) *bool { return u.Enabled }, s.Enabled, current.IsEnabled) {
		s.Enabled, set.Enabled = nil, nil
	}
	if !held(sent, func(u outgress.RewardUpdate) *int { return u.Cost }, s.Cost, current.Cost) {
		s.Cost, set.Cost = nil, nil
	}
	if !held(sent, func(u outgress.RewardUpdate) *bool { return u.Paused }, s.Paused, current.IsPaused) {
		s.Paused, set.Paused = nil, nil
	}
	if !held(sent, func(u outgress.RewardUpdate) *int { return u.GlobalCooldownSeconds }, s.savedCooldownSeconds(), activeCooldownSeconds(current)) {
		s.GlobalCooldownEnabled, s.GlobalCooldownSeconds, set.GlobalCooldownSeconds = nil, nil, nil
	}
	s.Set = &set
	return s
}

func (s rewardSnapshot) savedCooldownSeconds() *int {
	if holds(s.GlobalCooldownEnabled, true) {
		return s.GlobalCooldownSeconds
	}
	return new(0)
}

func held[T comparable](sent []outgress.RewardUpdate, field func(outgress.RewardUpdate) *T, saved *T, current T) bool {
	return slices.ContainsFunc(sent, func(update outgress.RewardUpdate) bool {
		if field(update) == nil {
			return false
		}
		return holds(field(update), current) || holds(saved, current)
	})
}

func holds[T comparable](set *T, current T) bool {
	return set != nil && *set == current
}

func activeCooldownSeconds(reward twitch.CustomReward) int {
	if !reward.GlobalCooldownEnabled {
		return 0
	}
	return reward.GlobalCooldownSeconds
}

func (w *Worker) putRewardBack(ctx context.Context, payload *outgress.Message, reward rewardRef, owed rewardSnapshot) error {
	patch := twitch.RewardPatch{
		IsEnabled:               owed.Enabled,
		Cost:                    owed.Cost,
		IsPaused:                owed.Paused,
		IsGlobalCooldownEnabled: owed.GlobalCooldownEnabled,
		GlobalCooldownSeconds:   owed.GlobalCooldownSeconds,
	}
	if patch == (twitch.RewardPatch{}) {
		return w.rewardSnapshots.clear(ctx, reward)
	}
	if err := w.takeGeneralHelix(ctx, payload); err != nil {
		return err
	}
	return w.finishRestore(ctx, reward, w.patchReward(ctx, reward, patch))
}

func (w *Worker) finishRestore(ctx context.Context, reward rewardRef, err error) error {
	if err == nil || errors.Is(err, twitch.ErrRewardNotFound) {
		return w.rewardSnapshots.clear(ctx, reward)
	}
	if errors.Is(err, errAdmissionUnread) {
		return err
	}
	w.log.Warn("reward restore failed, keeping snapshot for the next stream end",
		zap.String("broadcaster_id", reward.broadcasterID),
		zap.String("reward_id", reward.rewardID),
		zap.Error(err))
	noticeError(ctx, err)
	return nil
}
