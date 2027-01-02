// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func pinnedRoll(roll int64) func() (int64, error) {
	return func() (int64, error) { return roll, nil }
}

func loyaltyView(enabled bool, config string) []projection.ModuleView {
	return []projection.ModuleView{{Name: catalog.ModLoyalty, IsEnabled: enabled, Configs: []byte(config)}}
}

func gambleDeps(fake *fakeLoyalty, cd engine.CooldownStore, view []projection.ModuleView) engine.Deps {
	d := engine.Deps{Loyalty: fake, Cooldown: cd, Log: zap.NewNop()}
	if view != nil {
		d.Proj = &fakeProj{modules: view}
	}
	return d
}

func wagerOf(login string, amount int64, won bool) engine.PointWager {
	return engine.PointWager{BroadcasterID: 100, ViewerID: 42, Login: login, Amount: amount, Won: won}
}

type gambleCase struct {
	name     string
	roll     int64
	who      string
	config   string
	text     string
	fake     fakeLoyalty
	view     []projection.ModuleView
	silent   bool
	exact    string
	contains []string
	excludes []string
	wagers   []engine.PointWager
}

func TestGamble(t *testing.T) {
	const maxBet = `{"maxBet":9223372036854775807}`
	const crumbs = `{"loseMessage":"@{user} busted {amount} {points}, {balance} left","pointsName":"crumbs"}`
	cases := []gambleCase{
		{name: "a win credits the stake", roll: 23, who: "alice", text: "!gamble 300",
			contains: []string{"@alice gambled 300 and won 300", "1534"}, excludes: []string{"23"}, wagers: []engine.PointWager{wagerOf("alice", 300, true)}},
		{name: "a decimal suffix resolves before wagering", roll: 23, who: "alice", config: `{"maxBet":2000}`, text: "!gamble 1.2K",
			contains: []string{"won 1200"}, wagers: []engine.PointWager{wagerOf("alice", 1200, true)}},
		{name: "a legacy prefixed integer remains a bet", roll: 23, who: "alice", text: "!gamble @300",
			contains: []string{"won 300"}, wagers: []engine.PointWager{wagerOf("alice", 300, true)}},
		{name: "zero is not a bet", who: "alice", text: "!gamble 0", contains: []string{"try !gamble"}},
		{name: "a suffixed amount that rounds to zero is invalid", who: "alice", text: "!gamble 0.0004k", contains: []string{"try !gamble"}},
		{name: "a negative integer is not a bet", who: "alice", text: "!gamble -5", contains: []string{"try !gamble"}},
		{name: "an at-prefixed signed integer is not a bet", who: "alice", text: "!gamble @+300", contains: []string{"try !gamble"}},
		{name: "an overflowing integer is not a bet", who: "alice", text: "!gamble 9223372036854775808", contains: []string{"try !gamble"}},
		{name: "an overflowing suffixed amount is not a bet", who: "alice", text: "!gamble 9223372036854.775808m", contains: []string{"try !gamble"}},
		{name: "staking the whole balance and winning reads as all in", roll: 50, who: "bob", text: "!gamble all",
			fake: fakeLoyalty{getPoints: 500}, contains: []string{"@bob went all in and won 500"}, wagers: []engine.PointWager{wagerOf("bob", 500, true)}},
		{name: "staking the whole balance and losing loses everything", roll: 87, who: "bob", text: "!gamble 500",
			fake: fakeLoyalty{getPoints: 500}, contains: []string{"@bob went all in and lost everything"}, wagers: []engine.PointWager{wagerOf("bob", 500, false)}},
		{name: "TestGambleLossAppliesAtomicWager", roll: 87, who: "alice", text: "!gamble 300",
			contains: []string{"lost 300", "934"}, wagers: []engine.PointWager{wagerOf("alice", 300, false)}},
		{name: "all stakes the whole balance up to the cap", roll: 50, who: "bob", text: "!gamble all",
			contains: []string{"won 1000"}, wagers: []engine.PointWager{wagerOf("bob", 1000, true)}},
		{name: "a suffixed bet the balance cannot cover moves nothing", who: "bob", config: `{"maxBet":5000}`, text: "!gamble 2k",
			contains: []string{"you only have 1234"}},
		{name: "no amount prints usage", who: "alice", config: `{"minBet":10,"maxBet":500}`, text: "!gamble", contains: []string{"!gamble"}},
		{name: "a suffixed bet under the minimum is refused", who: "alice", config: `{"minBet":10,"maxBet":500}`, text: "!gamble .005k",
			contains: []string{"min bet is 10"}},
		{name: "all from a balance under the minimum says the chatter is short", who: "alice", config: `{"minBet":10,"maxBet":500}`, text: "!gamble all",
			fake: fakeLoyalty{getPoints: 5}, contains: []string{"you only have 5"}, excludes: []string{"min bet"}},
		{name: "a suffixed bet over the maximum is refused", who: "alice", config: `{"minBet":10,"maxBet":500}`, text: "!gamble .9k",
			contains: []string{"max bet is 500"}},
		{name: "bet limits saved as text by the dashboard are honored", who: "alice", config: `{"minBet":"10","maxBet":"500"}`, text: "!gamble 900",
			contains: []string{"max bet is 500"}},
		{name: "a win chance saved as text is honored", roll: 99, who: "alice", config: `{"winPercent":"100"}`, text: "!gamble 300",
			contains: []string{"won 300"}, wagers: []engine.PointWager{wagerOf("alice", 300, true)}},
		{name: "TestGambleUnknownViewer", roll: 50, who: "ghost", text: "!gamble 50",
			contains: []string{"haven't seen"}, wagers: []engine.PointWager{wagerOf("ghost", 50, true)}},
		{name: "custom templates fill the wager tokens", roll: 99, who: "erin", config: crumbs, text: "!gamble 50",
			exact: "@erin busted 50 crumbs, 1184 left", wagers: []engine.PointWager{wagerOf("erin", 50, false)}},
		{name: "loyalty's currency name wins over the leftover game blob", roll: 99, who: "erin", config: crumbs, text: "!gamble 50",
			view: loyaltyView(true, `{"pointsName":"bagels"}`), exact: "@erin busted 50 bagels, 1184 left", wagers: []engine.PointWager{wagerOf("erin", 50, false)}},
		{name: "stays silent while loyalty is off", who: "alice", text: "!gamble 300", view: loyaltyView(false, `{}`), silent: true},
		{name: "TestGambleRejectsBIGINTOverflowBeforeDebit doubled payout", who: "alice", config: maxBet, text: "!gamble 4611686018427387904",
			fake: fakeLoyalty{getPoints: math.MaxInt64/2 + 1}, contains: []string{"too big"}},
		{name: "TestGambleRejectsBIGINTOverflowBeforeDebit net winnings", who: "alice", config: maxBet, text: "!gamble 1",
			fake: fakeLoyalty{getPoints: math.MaxInt64}, contains: []string{"too big"}},
		{name: "TestGambleStaleCapacityRefusalDoesNotAnnounceWin", roll: 1, who: "alice", text: "!gamble 1",
			fake: fakeLoyalty{getPoints: math.MaxInt64 - 2, wagerLimit: true}, contains: []string{"too big"}, excludes: []string{"won"},
			wagers: []engine.PointWager{wagerOf("alice", 1, true)}},
		{name: "an unanswered wager is final and announces no result", roll: 1, who: "alice", text: "!gamble 300",
			fake: fakeLoyalty{wagerErr: context.DeadlineExceeded}, silent: true, wagers: []engine.PointWager{wagerOf("alice", 300, true)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := tc.fake
			cd := &fakeCooldown{}
			d := gambleDeps(&fake, cd, tc.view)
			d.GambleRoll = pinnedRoll(tc.roll)
			out := runChat(t, Gamble(d), withConfig(chatCtx("42", tc.who), tc.config), tc.text)
			if tc.silent {
				assert.Empty(t, out)
			} else {
				require.Len(t, out, 1)
				assertText(t, out[0].Text, textWant{tc.exact, tc.contains, tc.excludes})
			}
			assert.Equal(t, tc.wagers, fake.wagers)
			assert.Empty(t, fake.adjusts, "a wager is one atomic settlement, never the open-ended adjust")
		})
	}
}

func TestGambleRefusedWagersNeverClaimCooldown(t *testing.T) {
	cd := &fakeCooldown{}
	m := Gamble(gambleDeps(&fakeLoyalty{}, cd, nil))
	c := chatCtx("42", "alice")
	c.Config = []byte(`{"minBet":10,"maxBet":500}`)
	for _, text := range []string{"!gamble", "!gamble 5", "!gamble 900"} {
		runChat(t, m, c, text)
	}
	assert.Empty(t, cd.keys, "no refusal may burn the chatter's cooldown")
}

func TestGamblePerUserCooldown(t *testing.T) {
	cd := &fakeCooldown{allow: []bool{true, false}, left: 7200 * time.Millisecond}
	d := gambleDeps(&fakeLoyalty{}, cd, nil)
	d.GambleRoll = pinnedRoll(1)
	m := Gamble(d)
	config := `{"cooldownSeconds":30}`

	carol := withConfig(chatCtx("42", "carol"), config)
	require.Len(t, runChat(t, m, carol, "!gamble 10"), 1)

	renamed := withConfig(chatCtx("42", "dave"), config)
	assert.Contains(t, runChat(t, m, renamed, "!gamble 10")[0].Text, "try again in 8s")

	reusedLogin := withConfig(chatCtx("43", "carol"), config)
	assert.Contains(t, runChat(t, m, reusedLogin, "!gamble 10")[0].Text, "won 10")
	assert.Equal(t, []string{"games:gamble:100:42", "games:gamble:100:42", "games:gamble:100:43"}, cd.keys)
}

func TestGambleRollFailureDoesNotMovePoints(t *testing.T) {
	fake := &fakeLoyalty{}
	d := gambleDeps(fake, nil, nil)
	d.GambleRoll = func() (int64, error) { return 0, errors.New("dice unavailable") }
	_, err := runChatErr(t, Gamble(d), chatCtx("42", "alice"), "!gamble 100")
	require.Error(t, err)
	require.Empty(t, fake.wagers)
}
