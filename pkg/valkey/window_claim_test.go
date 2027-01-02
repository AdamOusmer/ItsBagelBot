// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey_test

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"ItsBagelBot/internal/valkeytest"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

const testWindowDue = "test:due"

type windowQueue struct {
	client valkey.Client
	ctx    context.Context
}

func armWindows(t *testing.T, ids ...string) windowQueue {
	t.Helper()
	q := windowQueue{client: valkeytest.Spawn(t), ctx: t.Context()}
	require.NoError(t, pkgvalkey.NewKV(q.client).Set(q.ctx, pkgvalkey.Key{Name: "live"}, "1"))
	for _, id := range ids {
		keys := []string{"state:" + id, testWindowDue, "lease:" + id, "live"}
		args := []string{id, "1", "a", "1", "1000", "online"}
		require.NoError(t, pkgvalkey.ArmWindow.Exec(q.ctx, q.client, keys, args).Error())
	}
	return q
}

func (q windowQueue) claim(owner string, now int64) (uint64, error) {
	args := []string{owner, strconv.FormatInt(now, 10), "30000", "state:", "lease:", "4"}
	return pkgvalkey.ClaimDueWindow.Exec(q.ctx, q.client, []string{testWindowDue}, args).AsUint64()
}

func TestClaimDueWindowSplitsWorkAcrossReplicas(t *testing.T) {
	q := armWindows(t, "1", "2", "3", "4")
	type result struct {
		id  uint64
		err error
	}
	var got [8]result
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() {
			got[i].id, got[i].err = q.claim(strconv.Itoa(i), 1000)
		})
	}
	wg.Wait()
	var ids []uint64
	for _, r := range got {
		require.NoError(t, r.err)
		ids = append(ids, r.id)
	}
	require.ElementsMatch(t, []uint64{1, 2, 3, 4, 0, 0, 0, 0}, ids)
}

func TestClaimDueWindowMaintainsRolloutFences(t *testing.T) {
	q := armWindows(t, "1", "2")
	explicit := func(id string) int64 {
		t.Helper()
		keys := []string{"state:" + id, testWindowDue, "lease:" + id}
		result, err := pkgvalkey.ClaimWindow.Exec(q.ctx, q.client, keys, []string{id, "legacy", "1000", "30000"}).AsInt64()
		require.NoError(t, err)
		return result
	}
	require.EqualValues(t, 1, explicit("1"))
	id, err := q.claim("new", 1000)
	require.NoError(t, err)
	require.EqualValues(t, 2, id)
	require.Zero(t, explicit("2"))
}

func TestClaimDueWindowRecoversWithSameIdentity(t *testing.T) {
	q := armWindows(t, "42")
	claim := func(owner string, now int64) uint64 {
		t.Helper()
		id, err := q.claim(owner, now)
		require.NoError(t, err)
		return id
	}
	require.EqualValues(t, 42, claim("lost", 1000))
	require.NoError(t, pkgvalkey.DelKeys(q.ctx, q.client, "lease:42"))
	before, after := claim("early", 30999), claim("replacement", 31000)
	require.Zero(t, before)
	require.EqualValues(t, 42, after)

	save := func(owner string) int64 {
		t.Helper()
		args := []string{owner, "42:a:1:1000", "snapshot", "", "1"}
		saved, err := pkgvalkey.SaveWindowPage.Exec(q.ctx, q.client, []string{"state:42", "lease:42"}, args).AsInt64()
		require.NoError(t, err)
		return saved
	}
	require.Zero(t, save("lost"))
	require.EqualValues(t, 1, save("replacement"))
}

func TestClaimDueWindowSkipsUnclaimableMembers(t *testing.T) {
	q := armWindows(t, "10", "18446744073709551615")
	require.NoError(t, pkgvalkey.NewKV(q.client).Set(q.ctx, pkgvalkey.Key{Name: "lease:10"}, "held"))
	require.NoError(t, q.client.Do(q.ctx, q.client.B().Zadd().Key(testWindowDue).ScoreMember().
		ScoreMember(0, "18446744073709551616").ScoreMember(1, "1").Build()).Error())
	id, err := q.claim("ready", 1000)
	require.NoError(t, err)
	require.Equal(t, ^uint64(0), id)
}

func TestClaimDueWindowBusyFrontCannotStarveReadyTenant(t *testing.T) {
	q := armWindows(t, "1", "2", "3", "4", "5")
	kv := pkgvalkey.NewKV(q.client)
	for _, id := range []string{"1", "2", "3", "4"} {
		require.NoError(t, kv.Set(q.ctx, pkgvalkey.Key{Name: "lease:" + id}, "in-flight"))
	}
	blocked, err := q.claim("busy", 1000)
	require.NoError(t, err)
	require.Zero(t, blocked)
	ready, err := q.claim("ready", 1001)
	require.NoError(t, err)
	require.EqualValues(t, 5, ready)
}
