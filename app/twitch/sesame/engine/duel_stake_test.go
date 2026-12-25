// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"testing"

	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/bus"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func duelMessage(login string) DuelParty {
	who := p(login)
	who.Message = uuid.NewString()
	return who
}

type stakeCommand struct {
	name   string
	viewer string
	before []DuelOpenSpec
	run    func(*ValkeyDuelStore, uint64, DuelParty) error
	pot    int64
}

var stakeCommands = []stakeCommand{
	{"opening a pot", "alice", nil, stakeOnPot, 50},
	{"opening a challenge", "alice", nil, challengeBob, 50},
	{"joining a pot", "bob", []DuelOpenSpec{{Kind: DuelPot, Opener: p("alice"), Stake: 50}}, stakeOnPot, 100},
	{"accepting a challenge", "bob", []DuelOpenSpec{{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50}}, acceptDuel, 100},
}

func stakeOnPot(store *ValkeyDuelStore, id uint64, who DuelParty) error {
	joined, err := store.Join(context.Background(), id, who, 50)
	if err != nil || joined.Open {
		return err
	}
	_, err = store.Open(context.Background(), id, DuelOpenSpec{Kind: DuelPot, Opener: who, Stake: 50})
	return err
}

func challengeBob(store *ValkeyDuelStore, id uint64, who DuelParty) error {
	_, err := store.Open(context.Background(), id, DuelOpenSpec{Kind: DuelChallenge, Opener: who, Challenged: p("bob"), Stake: 50})
	return err
}

func acceptDuel(store *ValkeyDuelStore, id uint64, who DuelParty) error {
	_, err := store.Accept(context.Background(), id, who)
	return err
}

type debitInterruption struct {
	name    string
	applied bool
	stop    func() error
}

var debitInterruptions = []debitInterruption{
	{"loyalty never gets the debit", false, noAnswer},
	{"the answer to the debit is lost", true, noAnswer},
	{"the process stops before the debit", false, processStops},
	{"the process stops after the debit", true, processStops},
}

func noAnswer() error { return errors.New("loyalty did not answer") }

func processStops() error { panic("the process stopped") }

type interruptedWallet struct {
	*fakeWallet
	debitInterruption
}

func (w interruptedWallet) Debit(ctx context.Context, debit PointDebit) (found, spent bool, err error) {
	if w.applied {
		_, _, _ = w.fakeWallet.Debit(ctx, debit)
	}
	return false, false, w.stop()
}

type stakeTable struct {
	stakeCommand
	store  *ValkeyDuelStore
	wallet *fakeWallet
	id     uint64
	who    DuelParty
}

func newStakeTable(t *testing.T, command stakeCommand) stakeTable {
	t.Helper()
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 100, "bob": 100, "carol": 100})
	table := stakeTable{stakeCommand: command, store: store, wallet: wallet, id: id, who: duelMessage(command.viewer)}
	table.set(t)
	return table
}

func (table stakeTable) set(t *testing.T) {
	t.Helper()
	for _, round := range table.before {
		opened, err := table.store.Open(context.Background(), table.id, round)
		require.NoError(t, err)
		require.True(t, opened.Started)
	}
}

func (table stakeTable) send() error { return table.run(table.store, table.id, table.who) }

func (table stakeTable) interrupt(stop debitInterruption) {
	table.store.cfg.Wallet = interruptedWallet{table.wallet, stop}
	defer func() {
		_ = recover()
		table.store.cfg.Wallet = table.wallet
	}()
	_ = table.send()
}

func (table stakeTable) expire(t *testing.T) {
	t.Helper()
	require.NoError(t, table.store.releaseSlot(context.Background(), table.id))
	table.store.autoResolve(context.Background(), table.id)
}

func (table stakeTable) requireOneStake(t *testing.T) {
	t.Helper()
	total := duelFault{wallet: table.wallet}.total()
	require.Equal(t, [2]int64{1, 300}, [2]int64{table.wallet.stakesTaken(table.who.ID), total})
}

func eachInterruptedStake(t *testing.T, check func(*testing.T, stakeTable)) {
	t.Helper()
	for _, command := range stakeCommands {
		for _, stop := range debitInterruptions {
			t.Run(command.name+" when "+stop.name, func(t *testing.T) {
				table := newStakeTable(t, command)
				table.interrupt(stop)
				check(t, table)
			})
		}
	}
}

func TestValkeyDuelInterruptedStakeIsTakenAndPlayedOnce(t *testing.T) {
	nextStep := map[string]func(stakeTable) error{
		"the deadline comes":     func(stakeTable) error { return nil },
		"the message comes back": stakeTable.send,
	}
	for name, step := range nextStep {
		t.Run(name, func(t *testing.T) {
			eachInterruptedStake(t, func(t *testing.T, table stakeTable) {
				require.NoError(t, step(table))
				table.expire(t)

				played, _, err := pkg_valkey.ReadJSON[DuelReceipt](context.Background(), table.store.client, duelKey(duelLastPrefix, table.id))
				require.NoError(t, err)
				assert.Equal(t, table.pot, played.Pot)
				table.requireOneStake(t)
			})
		})
	}
}

func TestValkeyDuelMessageStakesInOneRoundOnly(t *testing.T) {
	for _, command := range stakeCommands {
		t.Run(command.name, func(t *testing.T) {
			table := newStakeTable(t, command)
			require.NoError(t, table.send())
			table.expire(t)
			table.set(t)
			balances := table.wallet.snapshot()
			next, err := table.store.Status(context.Background(), table.id)
			require.NoError(t, err)

			require.NoError(t, table.send())

			after, err := table.store.Status(context.Background(), table.id)
			require.NoError(t, err)
			assert.Equal(t, balances, table.wallet.snapshot())
			assert.Equal(t, [2]int64{next.Pot, next.Entrants}, [2]int64{after.Pot, after.Entrants})
		})
	}
}

func TestValkeyDuelStakeKeepsItsSeatAfterAFailedWrite(t *testing.T) {
	for name, applied := range map[string]bool{"the seat was not written": false, "the reply was lost": true} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			f := openFaultyDuel(t, DuelPot, &closeFaults{seats: 1, applyFirst: applied, afterApply: func() {}})
			bob := duelMessage("bob")

			_, err := f.store.Join(ctx, f.id, bob, 50)
			require.Error(t, err)
			repeated, err := f.store.Join(ctx, f.id, bob, 50)
			require.NoError(t, err)

			assert.Equal(t, DuelJoinResult{Open: true, Already: true, Pot: 100, Entrants: 2}, repeated)
			assert.Equal(t, map[string]int64{"alice": 50, "bob": 50, "carol": 100}, f.wallet.snapshot())
		})
	}
}

func TestValkeyDuelRefusedStakeLeavesTheTableAsItWas(t *testing.T) {
	ctx := context.Background()
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 60, "bob": 40})

	refused, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 61})
	require.NoError(t, err)
	opened, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 60})
	require.NoError(t, err)
	short, err := store.Join(ctx, id, duelMessage("bob"), 41)
	require.NoError(t, err)
	joined, err := store.Join(ctx, id, duelMessage("bob"), 40)
	require.NoError(t, err)

	assert.Equal(t, []DuelOpenResult{{Short: true}, {Started: true}}, []DuelOpenResult{refused, opened})
	assert.Equal(t, []DuelJoinResult{
		{Open: true, Short: true, Pot: 60, Entrants: 1}, {Open: true, Joined: true, Pot: 100, Entrants: 2},
	}, []DuelJoinResult{short, joined})
	assert.Equal(t, map[string]int64{"alice": 0, "bob": 0}, wallet.snapshot())
}

func TestValkeyDuelStakeLoyaltyRefusesForGoodIsDropped(t *testing.T) {
	refusal := debitInterruption{stop: func() error { return bus.RPCReplyError{Code: rpc.CodeForbidden} }}
	for _, command := range stakeCommands {
		t.Run(command.name, func(t *testing.T) {
			table := newStakeTable(t, command)
			table.store.cfg.Wallet = interruptedWallet{table.wallet, refusal}
			require.NoError(t, table.send())
			table.store.cfg.Wallet = table.wallet
			assert.Zero(t, table.wallet.stakesTaken(table.who.ID))

			table.who = duelMessage(command.viewer)
			require.NoError(t, table.send())
			table.expire(t)

			table.requireOneStake(t)
		})
	}
}

func TestValkeyDuelAcceptedChallengeCannotBeTakenBack(t *testing.T) {
	ctx := context.Background()
	table := newStakeTable(t, stakeCommands[3])
	table.interrupt(debitInterruptions[1])

	declined, err := table.store.Decline(ctx, table.id, p("bob"))
	require.NoError(t, err)
	cancelled, err := table.store.Cancel(ctx, table.id, p("mod"), true)
	require.NoError(t, err)
	accepted, err := table.store.Accept(ctx, table.id, duelMessage("bob"))
	require.NoError(t, err)

	assert.Equal(t, [3]bool{true, true, true}, [3]bool{declined.Busy, cancelled.Busy, accepted.Accepted})
	table.requireOneStake(t)
}

func TestValkeyDuelStakesNameTheMessageAndTheAccount(t *testing.T) {
	store, _, id := duelStoreFor(t, nil)
	loyalty := &recordingLoyalty{}
	store.cfg.Wallet = NewLoyaltyWallet(loyalty)
	alice, bob := duelMessage("alice"), duelMessage("bob")

	require.NoError(t, stakeOnPot(store, id, alice))
	require.NoError(t, stakeOnPot(store, id, bob))

	assert.Equal(t, []PointDebit{
		{BroadcasterID: id, ViewerID: 1, ViewerLogin: "alice", Value: 50, Key: "duel:stake:" + alice.Message, AccountCreatedAt: duelAccountInstance},
		{BroadcasterID: id, ViewerID: 2, ViewerLogin: "bob", Value: 50, Key: "duel:stake:" + bob.Message, AccountCreatedAt: duelAccountInstance},
	}, loyalty.debits)
}
