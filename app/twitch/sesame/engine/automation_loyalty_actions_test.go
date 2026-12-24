// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	loyaltyent "ItsBagelBot/app/db/loyalty/ent"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/domain/rpc"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type sqliteDebitStore struct {
	LoyaltyStore
	repo        *loyaltyrepo.Loyalty
	channel     uint64
	lostReplies int
	mu          sync.Mutex
	keys        map[string]int
}

func (s *sqliteDebitStore) BalanceDebit(ctx context.Context, debit PointDebit) (DebitOutcome, error) {
	lost := s.replyLost(debit.Key)
	result, err := s.repo.BalanceDebit(ctx, loyaltyrepo.BalanceDebit{
		UserID: debit.BroadcasterID, ViewerID: debit.ViewerID, ViewerLogin: debit.ViewerLogin,
		Value: debit.Value, Key: debit.Key, AccountCreatedAt: debit.AccountCreatedAt,
	})
	if lost {
		return DebitOutcome{}, context.DeadlineExceeded
	}
	outcome := DebitOutcome{Spent: result.Spent, Replayed: result.Replayed}
	if result.Balance != nil {
		outcome.Balance = *result.Balance
	}
	return outcome, err
}

func newSQLiteDebitStore(t *testing.T, balance int64) *sqliteDebitStore {
	t.Helper()
	driver := entsql.OpenDB("sqlite3", completionSQL(t, "sqlite3", "spend"))
	client := loyaltyent.NewClient(loyaltyent.Driver(driver))
	require.NoError(t, loyaltyrepo.MigrateSchema(t.Context(), client, "sqlite3"))
	repo := loyaltyrepo.NewLoyalty(client, driver, nil, zap.NewNop())
	channel := freshChannel()
	require.NoError(t, repo.RestoreUser(t.Context(), channel, 101))
	require.NoError(t, client.Balance.Create().SetUserID(channel).SetViewerID(999).SetViewerLogin("alice").SetPoints(balance).Exec(t.Context()))
	return &sqliteDebitStore{repo: repo, channel: channel, keys: map[string]int{}}
}

func (s *sqliteDebitStore) replyLost(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[key]++
	return s.keys[key] <= s.lostReplies
}

func (s *sqliteDebitStore) points(t *testing.T) int64 {
	t.Helper()
	row, _, err := s.repo.BalanceGet(t.Context(), s.channel, 999)
	require.NoError(t, err)
	return row.Points
}

type refusingDebitStore struct{ LoyaltyStore }

func (refusingDebitStore) BalanceDebit(context.Context, PointDebit) (DebitOutcome, error) {
	return DebitOutcome{}, bus.RPCReplyError{Code: rpc.CodeForbidden}
}

type spendCase struct {
	name        string
	balance     int64
	lostReplies int
	deliveries  [][]string
	retried     int
	left        int64
	lines       []string
	keys        map[string]int
}

func TestProcessPointsSpendUsesAtomicBalanceAndMatchingBranch(t *testing.T) {
	for _, tc := range []spendCase{
		{name: "enough", balance: 100, deliveries: [][]string{{"first"}}, left: 40, lines: []string{"spent 40"}},
		{name: "insufficient", balance: 50, deliveries: [][]string{{"first"}}, left: 50, lines: []string{"refused 50"}},
		{name: "parallel", balance: 100, deliveries: [][]string{{"first", "second"}}, left: 40, lines: []string{"spent 40", "refused 40"}},
		{name: "retry", balance: 160, deliveries: [][]string{{"retry"}, {"retry"}}, left: 100, lines: []string{"spent 100", "spent 100"},
			keys: map[string]int{"recipe:retry>id-!spend:auto:id-!spend:0": 2}},
		{name: "insufficient retry", balance: 50, deliveries: [][]string{{"retry"}, {"retry"}}, left: 50, lines: []string{"refused 50", "refused 50"}},
		{name: "one lost reply", balance: 160, lostReplies: 1, deliveries: [][]string{{"retry"}}, left: 100, lines: []string{"spent 100"},
			keys: map[string]int{"recipe:retry>id-!spend:auto:id-!spend:0": 2}},
		{name: "replies lost until the next delivery", balance: 160, lostReplies: 2, deliveries: [][]string{{"retry"}, {"retry"}}, retried: 1,
			left: 100, lines: []string{"spent 100"}, keys: map[string]int{"recipe:retry>id-!spend:auto:id-!spend:0": 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newSQLiteDebitStore(t, tc.balance)
			lines := processSpends(t, store, tc)
			assert.Equal(t, tc.left, store.points(t))
			assert.ElementsMatch(t, tc.lines, lines)
			checkDebitKeys(t, tc.keys, store.keys)
		})
	}
}

func TestProcessPointsSpendRepeatsThePaidBranchOnRetry(t *testing.T) {
	prizes := act("random_pick", obj{"branches": []obj{
		{"weight": 1, "actions": []automation.Action{chat("first prize")}},
		{"weight": 1, "actions": []automation.Action{chat("second prize")}},
	}})
	color := act("text", obj{"op": "split_pick", "input": "red,green,blue", "arg1": ",", "arg2": "random", "save_as": "color"})
	number := act("math", obj{"expression": "random(1, 1000)", "save_as": "number"})
	fetch := act("http_get", obj{"url": "https://example.com/x"})
	addTime := act("countdown_add", obj{"name": "subathon", "seconds": 30})
	auto := spendRecipe(
		act("lights", lightsParams()), addTime, act("speak", obj{"text": "thanks {user}"}), prizes, coinFlip(), color, number,
		chat("{local:color} {local:number} {random:1-1000000} {math:{random:1-1000000}+1}"), chat("spent {points}"),
	)
	auto.Definition.Actions = actions(parallelOf(append(actions(fetch), auto.Definition.Actions...), actions(fetch)))
	for _, tc := range []struct {
		name          string
		first, second time.Duration
	}{
		{name: "neither delivery pauses"},
		{name: "first delivery pauses", first: time.Millisecond},
		{name: "second delivery pauses", second: time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newSQLiteDebitStore(t, 160)
			rig := newSpendRig(t, store, store.channel, auto)
			gossip := &autoGossip{status: gossiprpc.FetchOK, slow: 3 * time.Millisecond, controlError: "unreachable"}
			rig.gossip = gossip
			countdowns, voice := &fakeCountdown{result: CountdownResult{Found: true}}, &speechSink{enabled: true}
			rig.automations.Countdowns = countdowns
			rig.speech = SpeechQueue{Voice: voice, Proj: fakeReader{user: projection.User{IsActive: true, Status: "paid"}}}
			rig.automations.intN, rig.autoSegment = lowestRoll, tc.first
			awaitCompletion(t, rig.deliver(t, "retry")[0], false)
			gossip.controlError = ""
			rig.automations.intN, rig.autoSegment = highestRoll, tc.second
			awaitCompletion(t, rig.deliver(t, "retry")[0], true)

			lines := spendLines(t, rig.pub)
			require.Len(t, lines, 8)
			assert.Equal(t, lines[:4], lines[4:])
			assert.Equal(t, []any{"spent 100", 2, int64(100), 1}, []any{lines[3], len(gossip.lightsCalls()), store.points(t), len(store.keys)})
			checkSentTwiceWithOneID(t, countdowns.operations)
			checkSentTwiceWithOneID(t, voice.eventIDs())
		})
	}
}

func TestProcessPointsSpendRepeatsBehindAChanceConditionOnRetry(t *testing.T) {
	store := newSQLiteDebitStore(t, 1000)
	auto := spendRecipe(chat("spent {points}"))
	auto.Definition.Conditions = []automation.Condition{cond("chance", obj{"percent": 90})}
	rig := newSpendRig(t, store, store.channel, auto)
	for _, intN := range []func(int) int{lowestRoll, highestRoll} {
		rig.automations.intN = intN
		for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
			awaitCompletion(t, rig.deliver(t, id)[0], true)
		}
	}

	lines := spendLines(t, rig.pub)
	require.NotEmpty(t, lines)
	assert.Equal(t, lines[:len(lines)/2], lines[len(lines)/2:])
}

func TestProcessRecipeRollsAreIndependent(t *testing.T) {
	auto := command("!roll", obj{})
	auto.Definition.Actions = []automation.Action{
		coinFlip(), coinFlip(),
		act("math", obj{"expression": "random(1, 1000000) - random(1, 1000000)", "save_as": "gap"}), chat("{local:gap}"),
	}
	pub := &fakePublisher{}
	dedup := NewEventDedup(newRecordingStore(), "roll:", time.Minute, nil)
	p, _ := autoRig{automations: []automation.Automation{auto}, pub: pub, dedup: dedup}.pipeline()
	t.Cleanup(p.Close)
	for i := range 20 {
		env := chatEnv("!roll", "")
		env.MsgID = "roll-" + strconv.Itoa(i)
		msg := bus.NewMessage(env.MsgID, rawJSON(env))
		require.NoError(t, p.Process(msg))
		awaitCompletion(t, msg, true)
	}

	lines := spendLines(t, pub)
	require.Len(t, lines, 60)
	flips := map[bool]int{}
	for run := range slices.Chunk(lines, 3) {
		flips[run[0] == run[1]]++
		assert.NotEqual(t, "0", run[2])
	}
	assert.Len(t, flips, 2)
}

func lowestRoll(int) int { return 0 }

func highestRoll(n int) int { return n - 1 }

func coinFlip() automation.Action {
	return act("if", obj{
		"condition": obj{"type": "chance", "params": obj{"percent": 50}},
		"then":      []automation.Action{chat("heads")},
		"else":      []automation.Action{chat("tails")},
	})
}

func TestProcessPointsSpendRefusedForGoodIsNotRetried(t *testing.T) {
	rig := newSpendRig(t, refusingDebitStore{}, freshChannel(), spendRecipe(chat("spent {points}")))
	awaitCompletion(t, rig.deliver(t, "refused")[0], true)
	require.Len(t, rig.runs.recs, 1)
	assert.Equal(t, []string{"0:points_spend:failed:store_error"}, statuses(rig.runs.recs[0]))
}

func checkDebitKeys(t *testing.T, want, got map[string]int) {
	t.Helper()
	if want != nil {
		assert.Equal(t, want, got)
	}
}

func processSpends(t *testing.T, store *sqliteDebitStore, tc spendCase) []string {
	t.Helper()
	store.lostReplies = tc.lostReplies
	rig := newSpendRig(t, store, store.channel, spendRecipe(chat("spent {points}")))
	for i, ids := range tc.deliveries {
		for _, msg := range rig.deliver(t, ids...) {
			awaitCompletion(t, msg, i >= tc.retried)
		}
	}
	return spendLines(t, rig.pub)
}

type spendRig struct {
	*Pipeline
	channel uint64
	pub     *fakePublisher
	runs    *recordingRunLog
}

func spendRecipe(onOK ...automation.Action) automation.Automation {
	auto := command("!spend", obj{})
	auto.Definition.Actions = []automation.Action{act("points_spend", automation.PointsSpendAction{
		Amount: 60, OnOK: onOK, OnFailure: []automation.Action{chat("refused {points}")},
	})}
	return auto
}

func newSpendRig(t *testing.T, loyalty LoyaltyStore, channel uint64, auto automation.Automation) spendRig {
	t.Helper()
	state := lifecycleTestState(lifecycle.Active, 1)
	state.LastEngagedAt = time.Now()
	runtime := bindLifecycleRuntime(t, projection.NewStore(newHotPathTestClient(t)), channel, state)
	pub := &fakePublisher{}
	dedup := NewEventDedup(newRecordingStore(), "spend:", time.Minute, nil)
	p, runs := autoRig{automations: []automation.Automation{auto}, loyalty: loyalty, pub: pub, dedup: dedup}.pipeline()
	t.Cleanup(p.Close)
	p.runtime = runtime
	return spendRig{Pipeline: p, channel: channel, pub: pub, runs: runs}
}

func (r spendRig) deliver(t *testing.T, ids ...string) []*bus.Message {
	t.Helper()
	msgs := make([]*bus.Message, len(ids))
	var runs sync.WaitGroup
	for i, id := range ids {
		env := chatEnv("!spend", "")
		env.BroadcasterUserID, env.MsgID = strconv.FormatUint(r.channel, 10), id
		msgs[i] = bus.NewMessage("spend-"+id, rawJSON(env))
		runs.Go(func() { assert.NoError(t, r.Process(msgs[i])) })
	}
	runs.Wait()
	return msgs
}

func spendLines(t *testing.T, pub *fakePublisher) []string {
	t.Helper()
	var lines []string
	for _, published := range pub.snapshot() {
		for _, msg := range flattenMessage(t, published.msg) {
			lines = append(lines, outputOf(msg).Text)
		}
	}
	return lines
}

func TestPointsSpendWithoutViewer(t *testing.T) {
	fx := newAutoFixture(manual("spend", act("points_spend", obj{"amount": 60})))
	rec := fx.run(t, "spend", "viewerless", nil)
	assert.Equal(t, []string{"0:points_spend:failed:no_viewer"}, statuses(rec))
}

func TestNamedTimerActionsThroughPipeline(t *testing.T) {
	for _, tc := range []struct {
		action string
		status string
		found  bool
	}{
		{action: "countdown_stop", status: "ok:clock2", found: true},
		{action: "countdown_stop", status: "failed:not_running"},
		{action: "cooldown_reset", status: "ok:clock2"},
	} {
		t.Run(fmt.Sprintf("%s/%s", tc.action, tc.status), func(t *testing.T) {
			auto := command("!change", obj{}, cond("perm", obj{"level": "mod"}))
			auto.Definition.Actions = []automation.Action{act(tc.action, obj{"name": "Clock2"})}
			countdowns := &fakeCountdown{result: CountdownResult{Found: tc.found}}
			long := &fakeLongCooldowns{}
			p, runs := (autoRig{automations: []automation.Automation{auto}, long: long}).pipeline()
			p.automations.Countdowns = countdowns
			process(t, p, chatEnv("!change", "moderator"))
			require.Len(t, runs.recs, 1)
			assert.Equal(t, []string{"0:" + tc.action + ":" + tc.status}, statuses(runs.recs[0]))
			assert.Equal(t, "clock2", countdowns.name+long.reset.Name)
		})
	}
}
