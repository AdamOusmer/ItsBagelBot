// Copyright (c) 2026 Adam Ousmer. All rights reserved.
package projection

import (
	"context"
	"strconv"
	"time"

	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"
)

func (v *Store) ClaimUnknownLive(ctx context.Context, id uint64) (bool, error) {
	return pkg_valkey.ClaimOnce(ctx, v.primary, "live:cold:"+strconv.FormatUint(id, 10), 30*time.Second)
}

var runtimeFields = [...]string{"status", "banned", "account_created_at", "lifecycle", "active", "locale", "commands_page_hidden", "leaderboard_page_hidden", "creator_code", "songqueue_page_hidden", "voice_plan", "alpha"}
var admissionFields = runtimeFields[:4]

func (v *Store) GetAdmission(ctx context.Context, id uint64) (User, bool, error) {
	return v.readRuntime(ctx, id, admissionFields)
}

func (v *Store) GetUserRuntime(ctx context.Context, id uint64) (User, bool, error) {
	return v.readRuntime(ctx, id, runtimeFields[:])
}

func (v *Store) readRuntime(ctx context.Context, id uint64, names []string) (User, bool, error) {
	// A replica could reopen execution after a restriction was written.
	cmd := pkg_valkey.HMGetCmd(v.primary, cache.UserKey(settingsKeyPrefix, id), names...)
	fields, err := pkg_valkey.Exec1(ctx, v.primary, cmd).AsStrSlice()
	if err != nil {
		return User{}, false, err
	}
	return parseRuntime(fields, len(names))
}

func userFromSettings(values map[string]string) (User, bool, error) {
	var fields [len(runtimeFields)]string
	for i, name := range runtimeFields {
		fields[i] = values[name]
	}
	return parseRuntime(fields[:], len(fields))
}

func parseRuntime(fields []string, required int) (User, bool, error) {
	if len(fields) < required || fields[0] == "" {
		return User{}, false, nil
	}
	u := User{Status: fields[0], Banned: fields[1] == "1"}
	u.AccountCreatedAt, _ = strconv.ParseInt(fields[2], 10, 64)
	if len(fields) == len(runtimeFields) {
		u.IsActive = fields[4] == "1"
		u.Locale = fields[5]
		u.CommandsPageHidden = fields[6] == "1"
		u.LeaderboardPageHidden = fields[7] == "1"
		u.CreatorCode = fields[8]
		u.SongQueuePageHidden = fields[9] == "1"
		u.VoicePlan = fields[10]
		u.Alpha = fields[11] == "1"
	}
	if fields[3] == "" || fields[3] == "null" {
		return u, true, nil
	}
	if err := codec.Unmarshal([]byte(fields[3]), &u.Lifecycle); err != nil {
		return User{}, false, err
	}
	return u, true, nil
}

// SetLifecycle makes an acknowledged owner transition visible before control
// processing returns. Full owner snapshots use the same revision fence.
type LifecycleProjection struct {
	State            lifecycle.State
	AccountCreatedAt int64
	StateRevision    int64
}

func (v *Store) SetLifecycle(ctx context.Context, id uint64, update LifecycleProjection) error {
	body, err := codec.Marshal(update.State)
	if err != nil {
		return err
	}
	keys := []string{cache.UserKey(settingsKeyPrefix, id), watchtime.AdmissionKey(id)}
	args := []string{strconv.FormatInt(update.AccountCreatedAt, 10), strconv.FormatInt(update.StateRevision, 10), string(body), utils.BoolField(update.State.AllowsRuntime()), utils.BoolField(update.State.AllowsBackground())}
	return pkg_valkey.RunHashRevisionGateRuntime(ctx, v.primary, keys, args).Error()
}
