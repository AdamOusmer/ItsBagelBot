// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

// closeFaults says how many closes and rearms fail before Valkey answers again. An applied first close loses only its reply.
type closeFaults struct {
	closes, rearms int
	applyFirst     bool
	afterApply     func()
}

type closeFaultClient struct {
	valkey.Client
	faults *closeFaults
}

func (c closeFaultClient) DoMulti(ctx context.Context, cmds ...valkey.Completed) []valkey.ValkeyResult {
	switch {
	case slices.ContainsFunc(cmds, closesDuel):
		return c.fail(ctx, &c.faults.closes, cmds)
	case slices.ContainsFunc(cmds, rearmsDuel):
		return c.fail(ctx, &c.faults.rearms, cmds)
	}
	return c.Client.DoMulti(ctx, cmds...)
}

func (c closeFaultClient) fail(ctx context.Context, left *int, cmds []valkey.Completed) []valkey.ValkeyResult {
	if *left == 0 {
		return c.Client.DoMulti(ctx, cmds...)
	}
	*left--
	if c.faults.applyFirst {
		c.faults.applyFirst = false
		for i, cmd := range cmds {
			cmds[i] = cmd.Pin()
		}
		c.Client.DoMulti(ctx, cmds...)
		c.faults.afterApply()
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	return c.Client.DoMulti(canceled, cmds...)
}

func closesDuel(cmd valkey.Completed) bool {
	return slices.ContainsFunc(cmd.Commands(), func(arg string) bool { return strings.HasPrefix(arg, duelLastPrefix) })
}

func rearmsDuel(cmd valkey.Completed) bool { return slices.Contains(cmd.Commands(), "retry") }

type duelFault struct {
	store, healthy *ValkeyDuelStore
	wallet         *fakeWallet
	id             uint64
}

func openFaultyDuel(t *testing.T, kind DuelKind, faults *closeFaults) duelFault {
	t.Helper()
	healthy, wallet, id := duelStoreFor(t, map[string]int64{"alice": 100, "bob": 100, "carol": 100})
	_, err := healthy.Open(context.Background(), id, DuelOpenSpec{Kind: kind, Opener: p("alice"), Challenged: p("bob"), Stake: 50})
	require.NoError(t, err)
	healthy.cfg.AnnouncementConfig = AnnouncementConfig{Proj: fakeReader{}, Pub: &fakePublisher{}}
	store := NewValkeyDuelStore(closeFaultClient{Client: newHotPathTestClient(t), faults: faults}, healthy.cfg, nil)
	store.closeWindow = 250 * time.Millisecond
	return duelFault{store: store, healthy: healthy, wallet: wallet, id: id}
}

func (f duelFault) accept() error {
	_, err := f.store.Accept(context.Background(), f.id, p("bob"))
	return err
}

func (f duelFault) decline() error {
	_, err := f.store.Decline(context.Background(), f.id, p("bob"))
	return err
}

func (f duelFault) cancel() error {
	_, err := f.store.Cancel(context.Background(), f.id, p("alice"), false)
	return err
}

func (f duelFault) status(t *testing.T) DuelStatus {
	t.Helper()
	status, err := f.healthy.Status(context.Background(), f.id)
	require.NoError(t, err)
	return status
}

func (f duelFault) total() int64 {
	total := int64(0)
	for _, points := range f.wallet.snapshot() {
		total += points
	}
	return total
}

var duelCloses = []struct {
	name    string
	kind    DuelKind
	resolve func(duelFault) error
}{
	{"accept", DuelChallenge, duelFault.accept},
	{"decline", DuelChallenge, duelFault.decline},
	{"cancel", DuelPot, duelFault.cancel},
}

func TestValkeyDuelFailedCloseKeepsTheDuelOpenAndPaysNobody(t *testing.T) {
	for _, tc := range duelCloses {
		t.Run(tc.name, func(t *testing.T) {
			f := openFaultyDuel(t, tc.kind, &closeFaults{closes: math.MaxInt})

			assert.Error(t, tc.resolve(f))

			assert.Equal(t, map[string]int64{"alice": 50, "bob": 100, "carol": 100}, f.wallet.snapshot())
			assert.True(t, f.status(t).Open)
		})
	}
}

func TestValkeyDuelLostCloseRepliesStillPayOnce(t *testing.T) {
	for _, tc := range duelCloses {
		t.Run(tc.name, func(t *testing.T) {
			f := openFaultyDuel(t, tc.kind, &closeFaults{closes: math.MaxInt, applyFirst: true, afterApply: func() {}})

			require.NoError(t, tc.resolve(f))

			assert.Equal(t, int64(300), f.total())
		})
	}
}

func TestValkeyDuelRepeatedCloseSparesTheNextDuel(t *testing.T) {
	faults := &closeFaults{closes: 1, applyFirst: true}
	f := openFaultyDuel(t, DuelChallenge, faults)
	faults.afterApply = func() {
		opened, err := f.healthy.Open(context.Background(), f.id, DuelOpenSpec{Kind: DuelPot, Opener: p("carol"), Stake: 30})
		require.NoError(t, err)
		require.True(t, opened.Started)
	}

	require.NoError(t, f.decline())

	assert.Equal(t, map[string]int64{"alice": 100, "bob": 100, "carol": 70}, f.wallet.snapshot())
	assert.Equal(t, "carol", f.status(t).Opener)
}

func TestValkeyDuelExpiryRetriesUntilValkeyAnswers(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []DuelKind{DuelChallenge, DuelPot} {
		t.Run(string(kind), func(t *testing.T) {
			f := openFaultyDuel(t, kind, &closeFaults{closes: math.MaxInt, rearms: 3})
			f.healthy.releaseSlot(ctx, f.id)

			f.store.autoResolve(ctx, f.id)
			assert.True(t, f.status(t).Open, "the retry marker must exist, or nothing resolves this duel again")
			assert.Equal(t, int64(50), f.wallet.snapshot()["alice"])

			f.healthy.autoResolve(ctx, f.id)
			assert.Equal(t, int64(100), f.wallet.snapshot()["alice"])
		})
	}
}

type debitHookWallet struct {
	*fakeWallet
	beforeDebit func()
}

func (w debitHookWallet) Debit(ctx context.Context, broadcasterID uint64, entry DuelStake) (found, spent bool, err error) {
	w.beforeDebit()
	return w.fakeWallet.Debit(ctx, broadcasterID, entry)
}

func TestValkeyDuelReleaseKeepsAnotherResolversLock(t *testing.T) {
	ctx := context.Background()
	f := openFaultyDuel(t, DuelChallenge, &closeFaults{})
	client := newHotPathTestClient(t)
	section := duelKey(duelDrawPrefix, f.id)
	f.store.cfg.Wallet = debitHookWallet{f.wallet, func() {
		require.NoError(t, client.Do(ctx, client.B().Set().Key(section).Value("another resolver").Build()).Error())
	}}

	require.NoError(t, f.accept())

	holder, err := client.Do(ctx, client.B().Get().Key(section).Build()).ToString()
	require.NoError(t, err)
	assert.Equal(t, "another resolver", holder)
}
