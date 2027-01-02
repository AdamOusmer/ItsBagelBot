// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"cmp"
	"context"
	"reflect"
	"slices"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/valkey-io/valkey-go"
)

const (
	rewardSnapshotTTL    = 30 * 24 * time.Hour
	rewardRestoreLockTTL = 2 * time.Minute
	rewardChangeLockWait = 2 * time.Second
	rewardChangeLockPoll = 25 * time.Millisecond
)

type rewardSnapshot struct {
	Enabled               *bool                   `json:"enabled,omitempty"`
	Cost                  *int                    `json:"cost,omitempty"`
	Paused                *bool                   `json:"paused,omitempty"`
	GlobalCooldownEnabled *bool                   `json:"global_cooldown_enabled,omitempty"`
	GlobalCooldownSeconds *int                    `json:"global_cooldown_seconds,omitempty"`
	Set                   *outgress.RewardUpdate  `json:"set,omitempty"`
	Tried                 []outgress.RewardUpdate `json:"tried,omitempty"`
}

func (s rewardSnapshot) recording(change outgress.RewardUpdate) rewardSnapshot {
	var set outgress.RewardUpdate
	if s.Set != nil {
		set = *s.Set
	}
	s.Set = &outgress.RewardUpdate{
		Enabled:               cmp.Or(change.Enabled, set.Enabled),
		Cost:                  cmp.Or(change.Cost, set.Cost),
		Paused:                cmp.Or(change.Paused, set.Paused),
		GlobalCooldownSeconds: cmp.Or(change.GlobalCooldownSeconds, set.GlobalCooldownSeconds),
	}
	unanswered := s.Tried[:max(len(s.Tried)-1, 0)]
	s.Tried = slices.DeleteFunc(unanswered, func(tried outgress.RewardUpdate) bool { return reflect.DeepEqual(tried, change) })
	return s
}

type RewardSnapshots struct {
	client valkey.Client
}

func NewRewardSnapshots(client valkey.Client) *RewardSnapshots {
	return &RewardSnapshots{client: pkg_valkey.Primary(client)}
}

type rewardRef struct {
	broadcasterID string
	rewardID      string
}

func (r rewardRef) field() pkg_valkey.HashField {
	return pkg_valkey.HashField{Key: outgress.RewardSnapshotKey(r.broadcasterID), Field: r.rewardID}
}

func (s *RewardSnapshots) stage(ctx context.Context, reward rewardRef, snapshot rewardSnapshot, change outgress.RewardUpdate) error {
	snapshot.Set, snapshot.Tried = cmp.Or(snapshot.Set, &outgress.RewardUpdate{}), append(snapshot.Tried, change)
	return s.save(ctx, reward, snapshot)
}

func (s *RewardSnapshots) commit(ctx context.Context, reward rewardRef, change outgress.RewardUpdate) error {
	snapshot, recordable, err := s.recordable(ctx, reward)
	if err != nil || !recordable {
		return err
	}
	return s.save(ctx, reward, snapshot.recording(change))
}

func (s *RewardSnapshots) save(ctx context.Context, reward rewardRef, snapshot rewardSnapshot) error {
	body, err := codec.Marshal(snapshot)
	if err != nil {
		return err
	}
	return reward.field().Write(ctx, s.client, pkg_valkey.HashWrite{Value: string(body), Replace: true, TTL: rewardSnapshotTTL})
}

func (s *RewardSnapshots) recordable(ctx context.Context, reward rewardRef) (rewardSnapshot, bool, error) {
	saved, err := s.all(ctx, reward.broadcasterID)
	if err != nil {
		return rewardSnapshot{}, false, err
	}
	committed, found := saved[reward.rewardID]
	return committed, !found || committed.Set != nil, nil
}

func (s *RewardSnapshots) all(ctx context.Context, broadcasterID string) (map[string]rewardSnapshot, error) {
	raw, err := pkg_valkey.HashAll(ctx, s.client, outgress.RewardSnapshotKey(broadcasterID))
	if err != nil {
		return nil, err
	}
	saved := make(map[string]rewardSnapshot, len(raw))
	for rewardID, body := range raw {
		var snapshot rewardSnapshot
		if codec.Unmarshal([]byte(body), &snapshot) == nil {
			saved[rewardID] = snapshot
		}
	}
	return saved, nil
}

func (s *RewardSnapshots) clear(ctx context.Context, reward rewardRef) error {
	return reward.field().Delete(ctx, s.client)
}

// A success overwrites and a failure only fills an empty field, so a redelivery can never turn a success into a failure.
func (s *RewardSnapshots) recordResult(ctx context.Context, payload *outgress.Message, result string) error {
	field := pkg_valkey.HashField{Key: outgress.RewardResultKey(payload.BroadcasterID, payload.RunID), Field: payload.ActionSlot}
	return field.Write(ctx, s.client, pkg_valkey.HashWrite{Value: result, Replace: result == outgress.RewardResultOK, TTL: outgress.RewardResultTTL})
}

func (s *RewardSnapshots) changeLock(broadcasterID, owner string) pkg_valkey.OwnerLock {
	return pkg_valkey.NewOwnerLock(s.client, "outgress:rewards:change:"+broadcasterID, owner)
}

func (s *RewardSnapshots) restoreLock(broadcasterID, owner string) pkg_valkey.OwnerLock {
	return pkg_valkey.NewOwnerLock(s.client, "outgress:rewards:restore:"+broadcasterID, owner)
}
