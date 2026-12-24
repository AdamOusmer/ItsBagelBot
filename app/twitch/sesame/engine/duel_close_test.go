// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/bus"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valkey-io/valkey-go"
)

type closeFaults struct {
	seats, records, closes, rearms int
	applyFirst                     bool
	afterApply                     func()
}

type closeFaultClient struct {
	valkey.Client
	faults *closeFaults
}

func (c closeFaultClient) Do(ctx context.Context, cmd valkey.Completed) valkey.ValkeyResult {
	if !recordsDuel(cmd) {
		return c.Client.Do(ctx, cmd)
	}
	return c.fail(ctx, &c.faults.records, []valkey.Completed{cmd})[0]
}

func (c closeFaultClient) DoMulti(ctx context.Context, cmds ...valkey.Completed) []valkey.ValkeyResult {
	switch {
	case slices.ContainsFunc(cmds, seatsStake):
		return c.fail(ctx, &c.faults.seats, cmds)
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

func namesDuelKey(cmd valkey.Completed, prefix string) bool {
	return slices.ContainsFunc(cmd.Commands(), func(arg string) bool { return strings.HasPrefix(arg, prefix) })
}

func recordsDuel(cmd valkey.Completed) bool {
	storesResult := func(arg string) bool { return strings.Contains(arg, `"result":`) }
	return strings.HasPrefix(cmd.Commands()[0], "EVAL") && slices.ContainsFunc(cmd.Commands(), storesResult)
}

func seatsStake(cmd valkey.Completed) bool { return cmd.Commands()[0] == "HSETNX" }

func closesDuel(cmd valkey.Completed) bool { return namesDuelKey(cmd, duelLastPrefix) }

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
	loadDuelRecordScript(t, healthy.client)
	store := NewValkeyDuelStore(closeFaultClient{Client: newHotPathTestClient(t), faults: faults}, healthy.cfg, nil)
	store.closeWindow = 250 * time.Millisecond
	return duelFault{store: store, healthy: healthy, wallet: wallet, id: id}
}

func loadDuelRecordScript(t *testing.T, client valkey.Client) {
	t.Helper()
	doc := pkg_valkey.CASDocument{Key: "duel:test:script", TTL: time.Second}
	require.NoError(t, doc.Update(context.Background(), client, func(string) (string, error) { return "loaded", nil }))
}

func (f duelFault) joinPot(t *testing.T, logins ...string) {
	t.Helper()
	for _, login := range logins {
		joined, err := f.healthy.Join(context.Background(), f.id, p(login), 50)
		require.NoError(t, err)
		require.True(t, joined.Joined)
	}
}

func (f duelFault) accept() (owed bool, err error) {
	res, err := f.store.Accept(context.Background(), f.id, p("bob"))
	return res.Unpaid, err
}

func (f duelFault) decline() (owed bool, err error) {
	res, err := f.store.Decline(context.Background(), f.id, p("bob"))
	return res.Busy, err
}

func (f duelFault) cancel() (owed bool, err error) {
	res, err := f.store.Cancel(context.Background(), f.id, p("alice"), false)
	return res.Busy, err
}

func (f duelFault) expire() (owed bool, err error) {
	f.healthy.releaseSlot(context.Background(), f.id)
	f.store.autoResolve(context.Background(), f.id)
	return f.announced() == 0, nil
}

func (f duelFault) announced() int {
	return len(f.store.cfg.Pub.(*fakePublisher).snapshot())
}

func (f duelFault) status(t *testing.T) DuelStatus {
	t.Helper()
	status, err := f.healthy.Status(context.Background(), f.id)
	require.NoError(t, err)
	return status
}

func (f duelFault) secondsLeft(t *testing.T) int64 {
	t.Helper()
	left, err := pkg_valkey.TTLSeconds(context.Background(), f.healthy.client, duelKey(duelDeadlinePrefix, f.id))
	require.NoError(t, err)
	return left
}

func (f duelFault) total() int64 {
	total := int64(0)
	for _, points := range f.wallet.snapshot() {
		total += points
	}
	return total
}

type duelEnding struct {
	name    string
	kind    DuelKind
	resolve func(duelFault) (owed bool, err error)
}

var duelAnswers = []duelEnding{
	{"accept", DuelChallenge, duelFault.accept},
	{"decline", DuelChallenge, duelFault.decline},
	{"cancel", DuelPot, duelFault.cancel},
}

var duelEndings = append([]duelEnding{
	{"pot draw", DuelPot, duelFault.expire},
	{"unanswered challenge", DuelChallenge, duelFault.expire},
}, duelAnswers...)

func TestValkeyDuelWithoutAStoredResultStaysOpenAndPaysNobody(t *testing.T) {
	bobHas := map[string]int64{"accept": 50, "decline": 100, "cancel": 100}
	for _, tc := range duelAnswers {
		t.Run(tc.name, func(t *testing.T) {
			faults := &closeFaults{records: math.MaxInt}
			f := openFaultyDuel(t, tc.kind, faults)

			_, err := tc.resolve(f)
			require.Error(t, err)
			assert.Equal(t, map[string]int64{"alice": 50, "bob": bobHas[tc.name], "carol": 100}, f.wallet.snapshot())
			assert.True(t, f.status(t).Open)

			faults.records = 0
			owed, err := tc.resolve(f)
			require.NoError(t, err)
			assert.False(t, owed)
			assert.Equal(t, int64(300), f.total())
		})
	}
}

func TestValkeyDuelLostRepliesStillPayOnce(t *testing.T) {
	lost := map[string]closeFaults{"stored result": {records: 1}, "close": {closes: 1}}
	for _, tc := range duelAnswers {
		for reply, faults := range lost {
			t.Run(tc.name+" loses the reply to the "+reply, func(t *testing.T) {
				faults.applyFirst, faults.afterApply = true, func() {}
				f := openFaultyDuel(t, tc.kind, &faults)

				owed, err := tc.resolve(f)
				require.NoError(t, err)

				assert.False(t, owed)
				assert.Equal(t, int64(300), f.total())
			})
		}
	}
}

func TestValkeyDuelRepeatedCloseSparesTheNextDuel(t *testing.T) {
	faults := &closeFaults{closes: 1, applyFirst: true}
	f := openFaultyDuel(t, DuelChallenge, faults)
	client := newHotPathTestClient(t)
	faults.afterApply = func() {
		require.NoError(t, client.Do(context.Background(), client.B().Del().Key(duelKey(duelDrawPrefix, f.id)).Build()).Error())
		opened, err := f.healthy.Open(context.Background(), f.id, DuelOpenSpec{Kind: DuelPot, Opener: p("carol"), Stake: 30})
		require.NoError(t, err)
		require.True(t, opened.Started)
	}

	_, err := f.decline()
	require.NoError(t, err)

	assert.Equal(t, map[string]int64{"alice": 100, "bob": 100, "carol": 70}, f.wallet.snapshot())
	assert.Equal(t, "carol", f.status(t).Opener)
}

type stoppedWallet struct{ *fakeWallet }

func (stoppedWallet) Credit(context.Context, PointCredit) (int64, error) {
	panic("the process stopped")
}

func (f duelFault) interrupt(resolve func(duelFault) (bool, error)) {
	defer func() { _ = recover() }()
	_, _ = resolve(f)
}

func TestValkeyDuelInterruptedSettlementIsFinishedByTheDeadline(t *testing.T) {
	interruptions := []struct {
		name   string
		faults closeFaults
		wallet func(*fakeWallet) DuelWallet
	}{
		{"valkey never confirms the close", closeFaults{closes: math.MaxInt, rearms: 3}, func(w *fakeWallet) DuelWallet { return w }},
		{"the process stops before it pays", closeFaults{}, func(w *fakeWallet) DuelWallet { return stoppedWallet{w} }},
	}
	for _, stop := range interruptions {
		for _, tc := range duelEndings {
			t.Run(stop.name+" on "+tc.name, func(t *testing.T) {
				faults := stop.faults
				f := openFaultyDuel(t, tc.kind, &faults)
				f.store.cfg.Wallet = stop.wallet(f.wallet)
				f.healthy.releaseSlot(context.Background(), f.id)

				f.interrupt(tc.resolve)
				assert.True(t, f.status(t).Settling)
				assert.Positive(t, f.secondsLeft(t), "a deadline must exist, or nothing settles this duel again")

				f.healthy.autoResolve(context.Background(), f.id)
				assert.Equal(t, int64(300), f.total())
				assert.False(t, f.status(t).Settling)
			})
		}
	}
}

type flakyWallet struct {
	*fakeWallet
	losesReply []bool
	asked      []PointCredit
}

func (w *flakyWallet) Credit(ctx context.Context, credit PointCredit) (int64, error) {
	w.asked = append(w.asked, credit)
	if len(w.losesReply) == 0 {
		return w.fakeWallet.Credit(ctx, credit)
	}
	applied := w.losesReply[0]
	w.losesReply = w.losesReply[1:]
	if applied {
		_, _ = w.fakeWallet.Credit(ctx, credit)
	}
	return 0, errors.New("loyalty did not answer")
}

func TestValkeyDuelStakesArePaidOnceAfterFailedPayments(t *testing.T) {
	refunded := []int64{100, 100, 100}
	cases := []struct {
		duelEnding
		joins     []string
		balances  []int64
		payments  int
		announced int
	}{
		{duelEnding{"accept", DuelChallenge, duelFault.accept}, nil, []int64{50, 100, 150}, 1, 0},
		{duelEnding{"decline", DuelChallenge, duelFault.decline}, nil, refunded, 1, 0},
		{duelEnding{"cancel", DuelPot, duelFault.cancel}, []string{"bob", "carol"}, refunded, 3, 0},
		{duelEnding{"pot draw", DuelPot, duelFault.expire}, []string{"bob", "carol"}, []int64{50, 50, 200}, 1, 1},
		{duelEnding{"unanswered challenge", DuelChallenge, duelFault.expire}, nil, refunded, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			f := openFaultyDuel(t, tc.kind, &closeFaults{})
			f.joinPot(t, tc.joins...)
			wallet := &flakyWallet{fakeWallet: f.wallet, losesReply: []bool{false, true}}
			f.store.cfg.Wallet = wallet

			owed, err := tc.resolve(f)
			require.NoError(t, err)
			assert.True(t, owed, "chat must not say the points arrived")
			assert.InDelta(t, 1, f.secondsLeft(t), 1, "the next attempt is seconds away")

			f.store.autoResolve(ctx, f.id)
			assert.True(t, f.status(t).Settling)
			assert.Zero(t, f.announced())

			f.store.autoResolve(ctx, f.id)
			assert.Equal(t, tc.balances, slices.Sorted(maps.Values(f.wallet.snapshot())))
			assert.Len(t, slices.Compact(wallet.asked), tc.payments, "a retry repeats the same payment to the same viewer")
			assert.Equal(t, tc.announced, f.announced())
		})
	}
}

func TestValkeyDuelOwedPointsKeepTheTableBusy(t *testing.T) {
	ctx := context.Background()
	f := openFaultyDuel(t, DuelChallenge, &closeFaults{})
	f.store.cfg.Wallet = &flakyWallet{fakeWallet: f.wallet, losesReply: []bool{false}}
	_, err := f.decline()
	require.NoError(t, err)
	attempts := map[string]func() (bool, error){
		"open": func() (bool, error) {
			res, err := f.store.Open(ctx, f.id, DuelOpenSpec{Kind: DuelPot, Opener: p("carol"), Stake: 10})
			return res.Busy, err
		},
		"join": func() (bool, error) {
			res, err := f.store.Join(ctx, f.id, p("carol"), 10)
			return res.Busy, err
		},
		"accept": func() (bool, error) {
			res, err := f.store.Accept(ctx, f.id, p("bob"))
			return res.Busy, err
		},
		"decline": f.decline,
		"cancel":  f.cancel,
	}

	for name, attempt := range attempts {
		busy, err := attempt()
		require.NoError(t, err, name)
		assert.True(t, busy, name)
	}

	assert.Equal(t, DuelStatus{Settling: true, SecondsLeft: -1}, f.status(t))
	assert.Equal(t, map[string]int64{"alice": 50, "bob": 100, "carol": 100}, f.wallet.snapshot())
}

func TestValkeyDuelOpenWaitsForTheStakesOfAnEarlierRound(t *testing.T) {
	ctx := context.Background()
	earlier := DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100}
	next := DuelOpenSpec{Kind: DuelPot, Opener: p("carol"), Stake: 1}
	store, wallet, id := duelRoundWithout(t, earlier, duelStatePrefix, duelDeadlinePrefix)
	store.cfg.Wallet = &flakyWallet{fakeWallet: wallet, losesReply: []bool{false}}

	_, err := store.Open(ctx, id, next)
	require.Error(t, err)
	assert.Equal(t, map[string]int64{"alice": 400, "bob": 80, "carol": 50}, wallet.snapshot(), "no new stake is taken")

	store.autoResolve(ctx, id)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 100, "carol": 50}, wallet.snapshot())

	opened, err := store.Open(ctx, id, next)
	require.NoError(t, err)
	assert.True(t, opened.Started)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 100, "carol": 49}, wallet.snapshot())
}

type refusingWallet struct {
	*fakeWallet
	refused uint64
}

func (w refusingWallet) Credit(ctx context.Context, credit PointCredit) (int64, error) {
	if credit.ViewerID == w.refused {
		return 0, bus.RPCReplyError{Code: rpc.CodeForbidden}
	}
	return w.fakeWallet.Credit(ctx, credit)
}

func TestValkeyDuelCancelCountsOnlyTheRefundsLoyaltyAccepted(t *testing.T) {
	f := openFaultyDuel(t, DuelPot, &closeFaults{})
	f.joinPot(t, "bob", "carol")
	f.store.cfg.Wallet = refusingWallet{f.wallet, duelViewerIDs["bob"]}

	cancelled, err := f.store.Cancel(context.Background(), f.id, p("mod"), true)
	require.NoError(t, err)

	assert.Equal(t, DuelCancelResult{Found: true, Cancelled: true, Refunded: 2, Total: 100}, cancelled)
	assert.Equal(t, DuelStatus{SecondsLeft: -1}, f.status(t), "a payment refused for good does not hold the table")
}

type debitHookWallet struct {
	*fakeWallet
	beforeDebit func()
}

func (w debitHookWallet) Debit(ctx context.Context, debit PointDebit) (found, spent bool, err error) {
	w.beforeDebit()
	return w.fakeWallet.Debit(ctx, debit)
}

func TestValkeyDuelReleaseKeepsAnotherResolversLock(t *testing.T) {
	ctx := context.Background()
	f := openFaultyDuel(t, DuelChallenge, &closeFaults{})
	client := newHotPathTestClient(t)
	section := duelKey(duelDrawPrefix, f.id)
	f.store.cfg.Wallet = debitHookWallet{f.wallet, func() {
		require.NoError(t, client.Do(ctx, client.B().Set().Key(section).Value("another resolver").Build()).Error())
	}}

	_, err := f.accept()
	require.NoError(t, err)

	holder, err := client.Do(ctx, client.B().Get().Key(section).Build()).ToString()
	require.NoError(t, err)
	assert.Equal(t, "another resolver", holder)
}

func TestValkeyDuelAcceptIsPlayedOnceWhenTheDeadlineComesFirst(t *testing.T) {
	ctx := context.Background()
	f := openFaultyDuel(t, DuelChallenge, &closeFaults{})
	f.store.cfg.Wallet = debitHookWallet{f.wallet, func() {
		require.NoError(t, pkg_valkey.DelKeys(ctx, f.healthy.client, duelKey(duelDrawPrefix, f.id)))
		f.healthy.autoResolve(ctx, f.id)
	}}

	_, err := f.accept()

	require.Error(t, err)
	assert.Equal(t, []int64{50, 100, 150}, slices.Sorted(maps.Values(f.wallet.snapshot())))
}
