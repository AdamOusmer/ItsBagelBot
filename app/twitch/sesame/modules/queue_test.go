// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/eligibility"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/playqueue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const queueMod = "moderator"

type queueCase struct {
	name   string
	text   string
	who    string
	badge  string
	config string
	queue  fakeQueue
	silent bool
	want   textWant
	line   []string
}

func (tc queueCase) run(t *testing.T) {
	q := tc.queue
	out := runChat(t, Queue(queueDeps(&q)), withConfig(chatCtx(tc.who, tc.who, tc.badge), tc.config), tc.text)
	if tc.silent {
		assert.Empty(t, out)
	} else {
		require.Len(t, out, 1)
		assertText(t, out[0].Text, tc.want)
		assert.NotContains(t, out[0].Text, "{")
	}
	assert.Equal(t, append([]string{}, tc.line...), queueNames(q.line))
}

func openLine(names ...string) fakeQueue { return fakeQueue{open: true, line: waiting(names...)} }

func says(parts ...string) textWant { return textWant{contains: parts} }

func TestQueueViewers(t *testing.T) {
	thirteen := make([]string, 13)
	for i := range thirteen {
		thirteen[i] = string(rune('a' + i))
	}
	playing := fakeQueue{open: true, playing: waiting("alice")}
	for _, tc := range []queueCase{
		{name: "joining an open queue takes the next spot", text: "!join", who: "alice", queue: openLine(), want: textWant{exact: "@alice you joined the queue at position #1."}, line: []string{"alice"}},
		{name: "joining a closed queue is refused", text: "!join", who: "alice", want: says("closed")},
		{name: "joining twice keeps the spot", text: "!join", who: "alice", queue: openLine("bob", "alice"), want: says("already", "#2"), line: []string{"bob", "alice"}},
		{name: "the queue subcommand joins too", text: "!queue join", who: "alice", queue: openLine(), want: says("#1"), line: []string{"alice"}},
		{name: "leaving frees the spot", text: "!leave", who: "alice", queue: openLine("alice", "bob"), want: says("alice"), line: []string{"bob"}},
		{name: "leaving without a spot says so", text: "!leave", who: "alice", queue: openLine("bob"), want: says("not in the queue"), line: []string{"bob"}},
		{name: "a viewer reads their spot", text: "!pos", who: "bob", queue: openLine("alice", "bob"), want: textWant{exact: "@bob you are #2 of 2 in the queue."}, line: []string{"alice", "bob"}},
		{name: "a player learns the game is on", text: "!position", who: "alice", queue: playing, want: says("current game")},
		{name: "an empty list says so", text: "!list", who: "alice", queue: openLine(), want: says("empty")},
		{name: "the list numbers the line", text: "!queue list", who: "alice", queue: openLine("a", "b", "c"), want: says("1. a", "2. b", "3. c"), line: []string{"a", "b", "c"}},
		{name: "the list truncates to ten with a remainder", text: "!list", who: "alice", queue: openLine(thirteen...),
			want: textWant{contains: []string{"10. j", "+3 more"}, excludes: []string{"11. k"}}, line: thirteen},
		{name: "a random draw has no numbers", text: "!list", who: "alice", config: `{"order":"random"}`, queue: openLine("a", "b"),
			want: textWant{exact: "Waiting for the draw: a, b"}, line: []string{"a", "b"}},
		{name: "a random draw promises no spot", text: "!join", who: "alice", config: `{"order":"random","gameMinutes":"10"}`, queue: openLine("a"),
			want: textWant{exact: "@alice you are in the draw with 2 waiting."}, line: []string{"a", "alice"}},
		{name: "the bare command reports the status", text: "!queue", who: "alice", queue: openLine("a", "b"), want: says("open", "2"), line: []string{"a", "b"}},
		{name: "the status names who can join", text: "!queue", who: "alice", config: `{"access":"vip"}`, queue: openLine(), want: says("Who can join: VIPs and mods.")},
		{name: "the join template fills the spot", text: "!join", who: "alice", config: `{"joinMessage":"welcome {user}! spot {pos} of {count}, {wait}","gameMinutes":"10"}`, queue: openLine("bob"),
			want: textWant{exact: "welcome alice! spot 2 of 2, 10m"}, line: []string{"bob", "alice"}},
		{name: "the wait follows the default line", text: "!join", who: "alice", config: `{"gameMinutes":"10","partySize":"2"}`, queue: openLine("a", "b", "c", "d"),
			want: says("#5. About 20m to go."), line: []string{"a", "b", "c", "d", "alice"}},
		{name: "the next group hears it is their turn", text: "!pos", who: "alice", config: `{"gameMinutes":"10","partySize":"2"}`, queue: openLine("a", "alice"),
			want: says("You are in the next game."), line: []string{"a", "alice"}},
		{name: "a viewer's mod command is ignored", text: "!queue remove bob", who: "alice", queue: openLine("alice", "bob"), silent: true, line: []string{"alice", "bob"}},
		{name: "an unknown subcommand shows the usage", text: "!queue dance", who: "alice", want: says("Usage")},
	} {
		t.Run(tc.name, tc.run)
	}
}

func TestQueueJoinRules(t *testing.T) {
	refused := func(outcome playqueue.JoinOutcome) fakeQueue {
		return fakeQueue{open: true, refuse: playqueue.JoinResult{Outcome: outcome, Total: 9, RestLeft: 90 * time.Second}}
	}
	restricted := openLine()
	restricted.access = playqueue.AccessSubs
	expired := openLine()
	expired.closesAt = time.Now().Add(-time.Second)
	for _, tc := range []queueCase{
		{name: "a viewer waits outside a sub queue", text: "!join", who: "alice", config: `{"access":"sub"}`, queue: openLine(), want: says("@alice", "Who can join: subscribers, VIPs and mods.")},
		{name: "a founder joins a sub queue", text: "!join", who: "alice", badge: "founder", config: `{"access":"sub"}`, queue: openLine(), want: says("#1"), line: []string{"alice"}},
		{name: "the session choice wins over the setting", text: "!join", who: "alice", config: `{"access":"everyone"}`, queue: restricted, want: says("cannot join")},
		{name: "a finished countdown closes joins", text: "!join", who: "alice", queue: expired, want: says("closed")},
		{name: "a blocked viewer is refused", text: "!join", who: "alice", config: `{"blocked":[{"id":"alice","n":"Alice"}]}`, queue: openLine(), want: says("cannot join this queue")},
		{name: "a full queue says how many wait", text: "!join", who: "alice", queue: refused(playqueue.QueueFull), want: says("full with 9 waiting")},
		{name: "a spent game limit is named", text: "!join", who: "alice", config: `{"maxGames":"2"}`, queue: refused(playqueue.GamesUsed), want: says("limit of games per stream (2)")},
		{name: "a resting player hears the time left", text: "!join", who: "alice", queue: refused(playqueue.Resting), want: says("join again in 1m 30s")},
		{name: "a player already in the game stays there", text: "!join", who: "alice", queue: refused(playqueue.AlreadyPlaying), want: says("current game")},
		{name: "a required detail is asked for", text: "!join", who: "alice", config: `{"notes":"required","notePrompt":"your rank"}`, queue: openLine(), want: says("your rank", "!join <your rank>")},
		{name: "updating a detail keeps the spot", text: "!join Gold 1", who: "alice", config: `{"notes":"optional"}`, queue: openLine("alice"), want: says("details are updated", "#1"), line: []string{"alice"}},
	} {
		t.Run(tc.name, tc.run)
	}
}

func TestQueueMods(t *testing.T) {
	guests := fakeQueue{open: true, line: []playqueue.Entry{playqueue.GuestEntry("Sam From Work"), waiting("bob")[0]}}
	noted := openLine("alice", "bob")
	noted.line[0].Note = "Diamond 2"
	playing := openLine("alice")
	playing.playing = waiting("zoe")
	for _, tc := range []queueCase{
		{name: "next calls the first viewer", text: "!queue next", queue: openLine("alice", "bob"), want: says("@alice", "1 still waiting"), line: []string{"bob"}},
		{name: "next fills a whole party", text: "!queue next", config: `{"partySize":"2"}`, queue: openLine("alice", "bob", "carl"), want: says("@alice, @bob you", "1 still waiting"), line: []string{"carl"}},
		{name: "next takes a one-off size", text: "!queue next 3", queue: openLine("alice", "bob", "carl"), want: says("@alice, @bob, @carl")},
		{name: "a guest is never pinged", text: "!queue next 2", queue: guests, want: textWant{contains: []string{"Sam From Work, @bob"}, excludes: []string{"@Sam"}}},
		{name: "next on an empty queue says so", text: "!queue next", queue: openLine(), want: says("empty")},
		{name: "the next template fills the target and count", text: "!queue next", config: `{"nextMessage":"{target} is up, {count} left"}`,
			queue: openLine("alice", "bob"), want: textWant{exact: "alice is up, 1 left"}, line: []string{"bob"}},
		{name: "pick calls someone out of turn", text: "!queue pick @bob", queue: openLine("alice", "bob"), want: says("@bob you are up next"), line: []string{"alice"}},
		{name: "remove by name", text: "!queue remove @alice", queue: openLine("alice", "bob"), want: says("@alice"), line: []string{"bob"}},
		{name: "remove by position", text: "!queue remove 2", queue: openLine("alice", "bob"), want: says("@bob"), line: []string{"alice"}},
		{name: "removing an absent viewer says so", text: "!queue remove alice", queue: openLine("bob"), want: says("not in the queue"), line: []string{"bob"}},
		{name: "remove needs a name", text: "!queue remove", queue: openLine("bob"), want: says("Usage"), line: []string{"bob"}},
		{name: "move to a spot", text: "!queue move carl 1", queue: openLine("alice", "bob", "carl"), want: says("@carl", "#1"), line: []string{"carl", "alice", "bob"}},
		{name: "move a guest to the back", text: "!queue move Sam From Work last", queue: guests, want: says("Sam From Work is now at position #2"), line: []string{"bob", "Sam From Work"}},
		{name: "moving someone who is playing says so", text: "!queue move zoe 1", queue: playing, want: says("@zoe is not waiting"), line: []string{"alice"}},
		{name: "picking someone who is playing says so", text: "!queue pick zoe", queue: playing, want: says("@zoe is not waiting"), line: []string{"alice"}},
		{name: "move needs a spot", text: "!queue move alice", queue: openLine("alice"), want: says("Usage"), line: []string{"alice"}},
		{name: "add a guest by name", text: "!queue add Sam From Work", queue: openLine(), want: textWant{exact: "Sam From Work is in the queue at position #1."}, line: []string{"Sam From Work"}},
		{name: "add a viewer from chat", text: "!queue add @zoe", queue: openLine(), want: says("@zoe is in the queue"), line: []string{"zoe"}},
		{name: "add needs a name", text: "!queue add", queue: openLine(), want: says("Usage")},
		{name: "shuffle", text: "!queue shuffle", queue: openLine("alice", "bob"), want: says("shuffled"), line: []string{"bob", "alice"}},
		{name: "notes show what the next player typed", text: "!queue notes", queue: noted, want: textWant{exact: "Player details: alice: Diamond 2"}, line: []string{"alice", "bob"}},
		{name: "notes without any detail", text: "!queue notes", queue: openLine("alice"), want: says("Nobody"), line: []string{"alice"}},
		{name: "clear", text: "!queue clear", queue: openLine("a", "b"), want: says("clear")},
	} {
		tc.who, tc.badge = "mod", queueMod
		t.Run(tc.name, tc.run)
	}
}

func TestQueueOpenAndClose(t *testing.T) {
	for _, tc := range []struct {
		text   string
		config string
		start  fakeQueue
		want   string
		open   bool
		access playqueue.Access
	}{
		{text: "!queue open", want: "The queue is now open! Type !join to get in line.", open: true},
		{text: "!queue open subs", want: "The queue is now open! Type !join to get in line. Who can join: subscribers, VIPs and mods.", open: true, access: playqueue.AccessSubs},
		{text: "!queue open Everyone", config: `{"access":"mod"}`, want: "The queue is now open! Type !join to get in line.", open: true, access: playqueue.AccessEveryone},
		{text: "!queue open subs", config: `{"openedMessage":"go go"}`, want: "go go", open: true, access: playqueue.AccessSubs},
		{text: "!queue open friends", want: "Usage: !queue open [everyone|followers|subs|vips|mods]"},
		{text: "!queue close", start: openLine(), want: "The queue is now closed to new joins."},
		{text: "!queue close 90", start: openLine(), want: "The queue closes in 1m 30s.", open: true},
		{text: "!queue close 2m", start: openLine(), want: "The queue closes in 2m.", open: true},
		{text: "!queue close 60", want: "The queue is now closed to new joins."},
		{text: "!queue close soon", start: openLine(), want: "Usage: !queue close [seconds], for example !queue close 60", open: true},
		{text: "!queue close -5", start: openLine(), want: "Usage: !queue close [seconds], for example !queue close 60", open: true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			q := tc.start
			out := runChat(t, Queue(queueDeps(&q)), withConfig(chatCtx("9", "mod", queueMod), tc.config), tc.text)
			require.Equal(t, []string{tc.want}, texts(out))
			assert.Equal(t, tc.open, q.open)
			assert.Equal(t, tc.access, q.access)
		})
	}
}

func TestQueueStaysSilentWithoutAStore(t *testing.T) {
	assert.Empty(t, runChat(t, Queue(queueDeps(nil)), chatCtx("42", "alice"), "!join"))
}

func TestQueueReportsStoreFailures(t *testing.T) {
	broken := errors.New("valkey down")
	for _, text := range []string{"!join", "!leave", "!pos", "!list", "!queue", "!queue open", "!queue close", "!queue pick a", "!queue add b", "!queue clear", "!queue shuffle", "!queue notes"} {
		out, err := runChatErr(t, Queue(queueDeps(&fakeQueue{open: true, line: waiting("a"), err: broken})), chatCtx("1", "mod", queueMod), text)
		require.ErrorIs(t, err, broken, text)
		assert.Empty(t, out, text)
	}
}

func TestUnansweredQueueCommandChangesTheLineOnceAndSaysSo(t *testing.T) {
	for text, line := range map[string][]string{
		"!queue next":     {"bob", "carl", "dave"},
		"!queue rotate":   {"bob", "carl", "dave"},
		"!queue pick 1":   {"bob", "carl", "dave"},
		"!queue remove 1": {"bob", "carl", "dave"},
		"!queue move 2 1": {"bob", "alice", "carl", "dave"},
	} {
		t.Run(text, func(t *testing.T) {
			q, claims := openLine("alice", "bob", "carl", "dave"), loyaltyClaims{}
			c := chatCtx("9", "mod", queueMod)
			c.Env.MsgID = "chat-one"
			var replies []string
			for range 2 {
				d := queueDeps(unansweredQueue{&q})
				d.Dedup = engine.NewEventDedup(claims, "", time.Hour, nil)
				replies = append(replies, texts(runChat(t, Queue(d), c, text))...)
			}
			assert.Equal(t, []string{"@mod that didn't work, please try again."}, replies)
			assert.Equal(t, line, queueNames(q.line))
		})
	}
}

func TestQueueJoinCarriesTheRules(t *testing.T) {
	q := openLine()
	c := withConfig(chatCtx("42", "alice", "subscriber"), `{"order":"fair","priority":"ranked","maxSize":"30","maxGames":"2","restMinutes":"15","notes":"optional"}`)
	runChat(t, Queue(queueDeps(&q)), c, "!join  Diamond   2 ")
	require.Len(t, q.joins, 1)
	request := q.joins[0]
	assert.Equal(t, playqueue.Entry{ID: "42", Login: "alice", Name: "alice", Note: "Diamond 2", Standing: playqueue.Subscriber}, request.Entry)
	assert.Equal(t, playqueue.Seat{Tier: 2, Fair: true}, request.Seat)
	assert.Equal(t, playqueue.Limits{Size: 30, Games: 2, Rest: 15 * time.Minute}, request.Limits)
	assert.False(t, request.Force)
}

type queueFollows struct {
	followed time.Time
	created  time.Time
	err      error
	lookups  int
}

func (f *queueFollows) FollowedAt(context.Context, uint64, uint64) (time.Time, bool, error) {
	f.lookups++
	return f.followed, !f.followed.IsZero(), f.err
}

func (f *queueFollows) CreatedAt(context.Context, uint64) (time.Time, bool, error) {
	f.lookups++
	return f.created, !f.created.IsZero(), f.err
}

func TestQueueFollowerRules(t *testing.T) {
	now := time.Now()
	longAgo, today := now.AddDate(-1, 0, 0), now.Add(-time.Hour)
	for _, tc := range []struct {
		name    string
		config  string
		badge   string
		data    queueFollows
		want    string
		tier    int
		lookups int
	}{
		{name: "no rule asks Twitch nothing", config: `{}`, want: "#1", tier: 4},
		{name: "a follower joins", config: `{"access":"follower"}`, data: queueFollows{followed: today}, want: "#1", tier: 4, lookups: 1},
		{name: "a stranger is refused", config: `{"access":"follower"}`, want: "follow could not be verified", lookups: 1},
		{name: "a new follower waits", config: `{"followDays":"7"}`, data: queueFollows{followed: today}, want: "at least 7 days", lookups: 1},
		{name: "a new account waits", config: `{"accountDays":"30"}`, data: queueFollows{created: today}, want: "at least 30 days", lookups: 1},
		{name: "an old account passes", config: `{"accountDays":"30"}`, data: queueFollows{created: longAgo}, want: "#1", tier: 4, lookups: 1},
		{name: "a subscriber skips the lookups", config: `{"access":"follower","followDays":"7","accountDays":"30"}`, badge: "subscriber", want: "#1", tier: 4},
		{name: "followers go ahead of strangers", config: `{"priority":"followers"}`, data: queueFollows{followed: today}, want: "#1", tier: 3, lookups: 1},
		{name: "a stranger still joins behind them", config: `{"priority":"followers"}`, want: "#1", tier: 4, lookups: 1},
		{name: "a failed lookup keeps priority optional", config: `{"priority":"followers"}`, data: queueFollows{err: errors.New("twitch down")}, want: "#1", tier: 4, lookups: 1},
		{name: "a failed lookup refuses a gated join", config: `{"access":"follower"}`, data: queueFollows{err: errors.New("twitch down")}, want: "could not be checked", lookups: 1},
		{name: "a sub queue refuses without a lookup", config: `{"access":"sub","followDays":"7"}`, want: "Who can join"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, data := openLine(), tc.data
			d := queueDeps(&q)
			d.Eligibility = eligibility.NewChecker(eligibility.Ports{Follows: &data, Accounts: &data})
			t.Cleanup(d.Eligibility.Close)
			out := runChat(t, Queue(d), withConfig(chatCtx("42", "alice", tc.badge), tc.config), "!join")
			require.Len(t, out, 1)
			assert.Contains(t, out[0].Text, tc.want)
			assert.Equal(t, tc.lookups, data.lookups)
			if tc.tier > 0 {
				require.Len(t, q.joins, 1)
				assert.Equal(t, tc.tier, q.joins[0].Seat.Tier)
			}
		})
	}
}

func TestQueueRewardUsesTheConfiguredOrder(t *testing.T) {
	q := openLine("alice", "bob")
	config := `{"rewardId":"rw-1","order":"random"}`
	runEvent(t, Queue(queueDeps(&q)), eventCtx(eventInput{eventsub.RewardRedemption, queueRedemption("rw-1"), config}))
	require.Len(t, q.boosts, 1)
	assert.Equal(t, playqueue.OrderRandom, q.boosts[0].Order)
}

func TestQueueCallsUseTheConfiguredOrder(t *testing.T) {
	q := openLine("a", "b", "c")
	m := Queue(queueDeps(&q))
	mod := func() (out []string) {
		return texts(runChat(t, m, withConfig(chatCtx("9", "mod", queueMod), `{"order":"random","partySize":"2"}`), "!queue rotate"))
	}
	require.Len(t, mod(), 1)
	require.Len(t, q.calls, 1)
	call := q.calls[0]
	assert.Equal(t, playqueue.Call{Count: 2, Order: playqueue.OrderRandom, Rotate: true, Now: call.Now}, call)
}

func TestQueueCallsABigPartyInReadableLines(t *testing.T) {
	names := make([]string, 40)
	for i := range names {
		names[i] = "viewer" + string(rune('a'+i%26))
	}
	q := openLine(names...)
	out := runChat(t, Queue(queueDeps(&q)), chatCtx("9", "mod", queueMod), "!queue next 40")
	require.Len(t, out, 3)
	for _, line := range out {
		assert.Less(t, len(line.Text), 500)
	}
}

func TestQueueSubcommandsShareCooldowns(t *testing.T) {
	for text, key := range map[string]string{
		"!queue list": engine.CommandCooldownKey(100, "list"),
		"!queue full": engine.CommandCooldownKey(100, "queue_full"),
		"!queue pos":  engine.ViewerCooldownKey(chatCtx("42", "alice"), "pos"),
	} {
		cd := &fakeCooldown{allow: []bool{true, false}}
		q := openLine("alice")
		d := queueDeps(&q)
		d.Cooldown = cd
		m := Queue(d)
		require.Len(t, runChat(t, m, chatCtx("42", "alice"), text), 1)
		require.Equal(t, []string{key}, cd.keys)
		assert.Empty(t, runChat(t, m, chatCtx("43", "bob"), text))
	}
}

func TestQueueFullLink(t *testing.T) {
	for base, want := range map[string]string{"": "https://queue.itsbagelbot.com/streamer", "https://staging.example.com/": "https://staging.example.com/streamer"} {
		d := queueDeps(&fakeQueue{})
		d.QueueBaseURL = base
		out := runChat(t, Queue(d), chatCtx("42", "alice"), "!queue full")
		require.Len(t, out, 1)
		assert.Contains(t, out[0].Text, want)
	}
}

const queueRewardConfig = `{"rewardId":"rw-1"}`

func queueRedemption(reward string) string {
	return `{"id":"rd-1","broadcaster_user_id":"100","user_id":"42","user_login":"alice","user_name":"Alice","reward":{"id":"` + reward + `"}}`
}

func TestQueueSkipReward(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reward string
		queue  fakeQueue
		want   string
		status string
	}{
		{"moves a waiting viewer up", "rw-1", fakeQueue{boosted: playqueue.BoostResult{Outcome: playqueue.BoostMoved, Position: 1}}, "@alice moved up to #1!", outgress.RedemptionFulfilled},
		{"refunds a viewer who is not waiting", "rw-1", fakeQueue{boosted: playqueue.BoostResult{Outcome: playqueue.BoostAbsent}}, "Your channel points are back", outgress.RedemptionCanceled},
		{"refunds a viewer who is already first", "rw-1", fakeQueue{boosted: playqueue.BoostResult{Outcome: playqueue.BoostFirst}}, "already first", outgress.RedemptionCanceled},
		{"refunds when the line cannot be reached", "rw-1", fakeQueue{err: errors.New("valkey down")}, "did not work", outgress.RedemptionCanceled},
		{"ignores other rewards", "rw-2", fakeQueue{}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &tc.queue
			c := eventCtx(eventInput{eventsub.RewardRedemption, queueRedemption(tc.reward), queueRewardConfig})
			out := runEvent(t, Queue(queueDeps(q)), c)
			if tc.want == "" {
				assert.Empty(t, out)
				return
			}
			require.Len(t, out, 2)
			assert.Contains(t, out[0].Text, tc.want)
			assert.Equal(t, tc.status, out[1].Status)
			assert.Equal(t, playqueue.BoostRequest{Viewer: "42", Now: q.boosts[0].Now}, q.boosts[0])
			assert.Empty(t, c.Env.ChatterUserID, "other handlers must see the event unchanged")
		})
	}
}

func TestABlockedViewerGetsTheirPointsBack(t *testing.T) {
	q := openLine("alice")
	config := `{"rewardId":"rw-1","blocked":[{"id":"42","n":"alice"}]}`
	out := runEvent(t, Queue(queueDeps(&q)), eventCtx(eventInput{eventsub.RewardRedemption, queueRedemption("rw-1"), config}))
	require.Len(t, out, 2)
	assert.Equal(t, outgress.RedemptionCanceled, out[1].Status)
	assert.Empty(t, q.boosts)
}

func TestQueueRewardUsesTheStreamersReply(t *testing.T) {
	q := fakeQueue{line: waiting("alice"), boosted: playqueue.BoostResult{Outcome: playqueue.BoostMoved, Position: 2}}
	config := `{"rewardId":"rw-1","boostMessage":"{user} zooms to {pos}"}`
	out := runEvent(t, Queue(queueDeps(&q)), eventCtx(eventInput{eventsub.RewardRedemption, queueRedemption("rw-1"), config}))
	require.Len(t, out, 2)
	assert.Contains(t, out[0].Text, "alice zooms to 2")
}

func TestQueueFindsAMentionByItsID(t *testing.T) {
	q := openLine()
	c := chatCtx("9", "mod", queueMod)
	c.Env.Mentions = []lane.Mention{{UserID: "77", UserLogin: "panda_jp", UserName: "パンダ"}}
	require.Len(t, runChat(t, Queue(queueDeps(&q)), c, "!queue add @パンダ"), 1)
	assert.Equal(t, playqueue.ViewerID("77"), q.line[0].ID)
}
