// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"slices"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/playqueue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	modOnlyRecipe = `{"version":1,"trigger":{"type":"reward","params":{"reward_id":"rw-1"}},"conditions":[{"type":"perm","params":{"level":"mod"}}],"actions":[]}`
	queuedRecipe  = `{"version":1,"trigger":{"type":"reward","params":{"reward_id":"rw-1"}},"queue":"line","actions":[]}`

	prizeActions  = `"actions":[{"type":"announce","params":{"text":"Prize time"}}]}`
	fulfillRecipe = `{"version":1,"trigger":{"type":"reward","params":{"reward_id":"rw-1","on_redeem":"fulfill"}},` + prizeActions
	leaveRecipe   = `{"version":1,"trigger":{"type":"reward","params":{"reward_id":"rw-1","on_redeem":"leave"}},` + prizeActions
	eventRecipe   = `{"version":1,"trigger":{"type":"event","params":{"kind":"` + eventsub.RewardRedemption + `"}},` + prizeActions
)

type waitingRunQueue struct{}

func (waitingRunQueue) Enter(context.Context, engine.RunQueueSeat) (int64, error) { return 1, nil }

func (waitingRunQueue) Touch(context.Context, engine.RunQueueSeat) (int64, error) { return 1, nil }

func (waitingRunQueue) Leave(context.Context, engine.RunQueueSeat) error { return nil }

type sharedRewardCase struct {
	name   string
	pages  []projection.ModuleView
	recipe string
	live   liveState
	want   []string
}

func TestRewardSharedByAPageAndARecipeIsSettledOnce(t *testing.T) {
	const (
		inert   = `{"id":"rw-1","action":"none","onRedeem":"leave"}`
		points  = `{"id":"rw-1","action":"none","onRedeem":"leave","points":50}`
		speech  = `{"id":"rw-1","action":"speak","onRedeem":"leave"}`
		cancels = `{"id":"rw-1","action":"none","onRedeem":"cancel"}`
	)
	page := func(binding string) []projection.ModuleView {
		return []projection.ModuleView{enabledVariables(catalog.ModChannelpoints, rewardConfig(binding))}
	}
	lights := func(extra string) []projection.ModuleView {
		return []projection.ModuleView{enabledVariables(catalog.ModGovee, `{"rewardId":"rw-1","device":"AB:CD:EF","sku":"H6159","onRedeem":"leave"`+extra+`}`)}
	}
	song := []projection.ModuleView{enabledVariables(catalog.ModSongqueue, songRedeemConfig("rw-1", ""))}
	playQueue := func(extra string) []projection.ModuleView {
		return []projection.ModuleView{enabledVariables(catalog.ModQueue, `{"rewardId":"rw-1"`+extra+`}`)}
	}
	canceled, fulfilled := []string{outgress.RedemptionCanceled}, []string{outgress.RedemptionFulfilled}
	prize, canceledWithPrize := []string{outgress.TypeAnnounce}, []string{outgress.RedemptionCanceled, outgress.TypeAnnounce}
	cases := []sharedRewardCase{
		{"the page pays points", page(points), modOnlyRecipe, liveOnline, nil},
		{"the page bumps a counter", page(`{"id":"rw-1","action":"none","onRedeem":"leave","counter":"hugs"}`), modOnlyRecipe, liveOnline, nil},
		{"the page speaks", page(speech), modOnlyRecipe, liveOnline, nil},
		{"the song is queued", song, modOnlyRecipe, liveOnline, nil},
		{"the lights change", lights(""), modOnlyRecipe, liveOnline, nil},
		{"the page pays points and the queued recipe never runs", page(points), queuedRecipe, liveOnline, nil},
		{"the page pays points beside an open recipe", page(points), leaveRecipe, liveOnline, prize},
		{"the page does nothing", page(inert), modOnlyRecipe, liveOnline, canceled},
		{"the page only chats", page(`{"id":"rw-1","action":"chat","onRedeem":"leave"}`), modOnlyRecipe, liveOnline, canceled},
		{"the page only pays while live", page(`{"id":"rw-1","action":"none","onRedeem":"leave","points":50,"liveOnly":true}`), modOnlyRecipe, liveOffline, canceled},
		{"the page does nothing and the queued recipe never runs", page(inert), queuedRecipe, liveOnline, canceled},
		{"the page fulfills", page(`{"id":"rw-1","action":"none","onRedeem":"fulfill"}`), modOnlyRecipe, liveOnline, fulfilled},
		{"the page chats and fulfills", page(`{"id":"rw-1","action":"chat","onRedeem":"fulfill"}`), modOnlyRecipe, liveOnline, fulfilled},
		{"the page fulfills but only pays while live", page(`{"id":"rw-1","action":"none","onRedeem":"fulfill","points":50,"liveOnly":true}`), modOnlyRecipe, liveOffline, fulfilled},
		{"the page cancels", page(cancels), modOnlyRecipe, liveOnline, canceled},
		{"the page chats and cancels", page(`{"id":"rw-1","action":"chat","onRedeem":"cancel"}`), modOnlyRecipe, liveOnline, canceled},
		{"the page cancels beside an open recipe", page(cancels), leaveRecipe, liveOnline, canceledWithPrize},
		{"the speech is refused", page(speech), modOnlyRecipe, liveOffline, canceled},
		{"the lights are refused", lights(""), modOnlyRecipe, liveOffline, canceled},
		{"the song is refused", song, modOnlyRecipe, liveOffline, canceled},
		{"the speech is refused beside an open recipe", page(speech), fulfillRecipe, liveOffline, canceled},
		{"the lights are refused beside an open recipe", lights(""), fulfillRecipe, liveOffline, canceled},
		{"the song is refused beside an open recipe", song, fulfillRecipe, liveOffline, canceled},
		{"the speech is refused while the lights change", slices.Concat(page(speech), lights(`,"allowOffline":true`)), fulfillRecipe, liveOffline, canceled},
		{"the speech is refused beside a recipe for any redemption", page(speech), eventRecipe, liveOffline, canceledWithPrize},
		{"the play queue moves the viewer up", playQueue(""), modOnlyRecipe, liveOnline, fulfilled},
		{"the play queue refuses beside an open recipe", playQueue(`,"blocked":[{"id":"9","n":"coolviewer"}]`), fulfillRecipe, liveOnline, canceled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assert.Equal(t, tc.want, tc.settlementsAndPrizes(t)) })
	}
}

func (tc sharedRewardCase) settlementsAndPrizes(t *testing.T) []string {
	t.Helper()
	pub := &variablePublisher{}
	d := tc.deps(t)
	d.Pub = pub
	p := engine.NewPipeline(d, engine.NewRegistry(d.Log, All(d)...), engine.Config{OutgressPremium: "out"})
	d.AutomationHook.Wire(p)
	processAlertEnvelope(t, p, lane.Envelope{
		Type: eventsub.RewardRedemption, Lane: lane.Premium, MsgID: "redeem-1", EventID: "redeem-1", BroadcasterUserID: "2",
		Event: []byte(redemptionPayload("9", "blue")),
	})
	p.Close()

	var got []string
	for _, m := range pub.messages {
		switch m.Type {
		case outgress.TypeRedemptionUpdate:
			got = append(got, m.Status)
		case outgress.TypeAnnounce:
			got = append(got, m.Type)
		}
	}
	return got
}

func (tc sharedRewardCase) deps(t *testing.T) engine.Deps {
	t.Helper()
	var definition automation.Definition
	require.NoError(t, codec.UnmarshalFromString(tc.recipe, &definition))
	recipe := automation.Automation{ID: "r", Name: "r", Enabled: true, Definition: definition}
	gossip := srSearchGossip(srTrack("t1", "Blue", "Eiffel 65"))
	gossip.replies["govee.control"] = gossiprpc.GoveeControlReply{OK: true}

	d := songDeps(&fakeSongQueue{}, gossip)
	d.Live, d.Loyalty, d.Cooldown = tc.live.store(), &fakeLoyalty{}, engine.NoopCooldown{}
	d.Queue = &fakeQueue{boosted: playqueue.BoostResult{Outcome: playqueue.BoostMoved, Position: 1}}
	d.AlertVoice = &capturedVoice{enabled: true}
	d.AutomationHook = &engine.AutomationHook{}
	d.Automations = engine.AutomationDeps{Source: leftCommandSource{recipes: []automation.Automation{recipe}}, Queue: waitingRunQueue{}}
	recipes := []projection.ModuleView{{Name: catalog.ModAutomations, IsEnabled: true}}
	d.Proj = &fakeProj{user: projection.User{IsActive: true, Status: "paid"}, modules: slices.Concat(tc.pages, recipes)}
	return d
}
