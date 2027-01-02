// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/channelevents"
	"ItsBagelBot/internal/domain/outgress"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/twitchauth"
	pkg_valkey "ItsBagelBot/pkg/valkey"
)

func (v *Store) DeleteChannelRecords(ctx context.Context, userID uint64) error {
	defer segment(ctx, "UNLINK")()

	id := strconv.FormatUint(userID, 10)
	if err := pkg_valkey.UnlinkAll(ctx, v.primary, []string{
		automation.RunLogKey(userID),
		outgress.RewardSnapshotKey(id),
		gossiprpc.SessionSnapshotKey(gossiprpc.ProviderFortnite, id),
		gossiprpc.SessionSnapshotKey(gossiprpc.ProviderMCSR, id),
	}); err != nil {
		return err
	}
	ranked := pkg_valkey.WatchedDue{DueIndex: pkg_valkey.DueIndex{Key: gossiprpc.RankedWatchDue}}
	if err := ranked.Stream(ctx, v.primary, pkg_valkey.DueEntry{Member: id}); err != nil {
		return err
	}
	families := []string{
		outgress.RewardResultKey(id, ""),
		channelevents.Follow.AlertClaimKey(id, ""),
		twitchauth.ScopeNoticeKey(id, ""),
		gossiprpc.RankedFrameKey(pkg_valkey.PageLease{Channel: id}.Preview()),
	}
	return pkg_valkey.ScanUnlink{Match: "*" + id + "*", Count: 500, Filter: func(key string) bool {
		return slices.ContainsFunc(families, func(prefix string) bool { return strings.HasPrefix(key, prefix) })
	}}.Run(ctx, v.primary)
}
