// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type speechSink struct {
	enabled bool
	blocked []string
	mu      sync.Mutex
	jobs    []voiceplan.AlertJob
}

func (s *speechSink) BlockedViewers(context.Context, string) ([]string, error) { return s.blocked, nil }

func (s *speechSink) Enabled(context.Context, string) (bool, error) { return s.enabled, nil }

func (s *speechSink) TTSConnected(context.Context, string) (bool, error) { return true, nil }

func (s *speechSink) Publish(_ context.Context, job voiceplan.AlertJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = append(s.jobs, job)
	return nil
}

func (s *speechSink) eventIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, len(s.jobs))
	for i, job := range s.jobs {
		ids[i] = job.EventID
	}
	return ids
}

type speakCase struct {
	name      string
	premium   bool
	noMinutes bool
	chatter   string
	blocked   []string
	text      string
	want      speakOutcome
}

type speakOutcome struct {
	status string
	detail string
	text   string
}

func TestRecipeSpeakFollowsPremiumAndBlockedViewers(t *testing.T) {
	cases := []speakCase{
		{name: "premium channel speaks the expanded text", premium: true, text: "hello {user} <3", want: speakOutcome{automationrpc.StatusOK, "", "hello alice 3"}},
		{name: "free channel is limited", text: "hello", want: speakOutcome{automationrpc.StatusLimited, "premium_required", ""}},
		{name: "no minutes is limited", premium: true, noMinutes: true, text: "hello", want: speakOutcome{automationrpc.StatusLimited, "voice_unavailable", ""}},
		{name: "floor text is skipped", premium: true, text: "please kys", want: speakOutcome{automationrpc.StatusSkipped, "speech_blocked", ""}},
		{name: "banter and game violence pass", premium: true, text: "headshot, gg ez", want: speakOutcome{automationrpc.StatusOK, "", "headshot, gg ez"}},
		{name: "nothing to say is skipped", premium: true, text: "<> !!", want: speakOutcome{automationrpc.StatusSkipped, "speech_blocked", ""}},
		{name: "blocked viewer is skipped", premium: true, blocked: []string{"999"}, text: "hello", want: speakOutcome{automationrpc.StatusSkipped, "speech_blocked", ""}},
		{name: "viewer off the list speaks", premium: true, blocked: []string{"998"}, text: "hello", want: speakOutcome{automationrpc.StatusOK, "", "hello"}},
		{name: "owner speaks as the channel", premium: true, chatter: "123", blocked: []string{"123"}, text: "hello", want: speakOutcome{automationrpc.StatusOK, "", "hello"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc speakCase) run(t *testing.T) {
	reader := &premiumReader{fakeReader: fakeReader{modules: map[string]projection.ModuleView{catalog.ModAutomations: on()}}}
	reader.premium.Store(tc.premium)
	sink := &speechSink{enabled: !tc.noMinutes, blocked: tc.blocked}
	runs := &autoRunLog{}
	recipe := withActions(command("!say", map[string]any{}), []automation.Action{act("speak", obj{"text": tc.text, "style": "calm", "voice": "Puck"})})
	hook := &AutomationHook{}
	d := Deps{
		Proj: reader, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), AlertVoice: sink,
		Automations: AutomationDeps{Source: &autoSource{list: []automation.Automation{recipe}}, Runs: runs},
	}
	p := NewPipeline(d, NewRegistry(zap.NewNop(), autoModule(hook)), Config{OutgressStandard: standardSubj})
	hook.Wire(p)
	env := chatEnv("!say", "")
	env.ChatterUserID = cmp.Or(tc.chatter, env.ChatterUserID)
	process(t, p, env)

	records := runs.records()
	require.Len(t, records, 1)
	require.Len(t, records[0].Actions, 1)
	got := speakOutcome{status: records[0].Actions[0].Status, detail: records[0].Actions[0].Detail}
	if len(sink.jobs) == 1 {
		got.text = sink.jobs[0].Text
		assert.Equal(t, [3]any{voiceplan.SpeechRecipe, "Puck", "calm, gentle, relaxed"}, [3]any{sink.jobs[0].Kind, sink.jobs[0].Voice, sink.jobs[0].Style})
	}
	assert.Equal(t, tc.want, got)
	assert.LessOrEqual(t, len(sink.jobs), 1)
}

func cheerRecipe(steps ...automation.Action) automation.Automation {
	return withActions(testAutomation("cheer", "event", obj{"kind": eventsub.ChannelCheer}), steps)
}

func cheerMessage(broadcasterID uint64, traceID string) *bus.Message {
	env := eventEnv(eventsub.ChannelCheer, `{"user_id":"7","user_login":"bob","user_name":"Bob","bits":150,"message":"hello"}`)
	env.BroadcasterUserID = strconv.FormatUint(broadcasterID, 10)
	msg := bus.NewMessage("uuid-cheer", rawJSON(env))
	msg.Metadata.Set("Traceparent", "00-"+traceID+"-00f067aa0ba902b7-01")
	return msg
}

func recipeSpeechIDs(identities ...string) []string {
	ids := make([]string, len(identities))
	for i, identity := range identities {
		digest := sha256.Sum256([]byte("recipe::" + identity))
		ids[i] = hex.EncodeToString(digest[:16])
	}
	return ids
}

func TestRecipeSpeakIDFollowsTheEventAndTheStep(t *testing.T) {
	line, sink := act("speak", obj{"text": "thanks"}), &speechSink{enabled: true}
	p, _, _, _ := continuationRig(cheerRecipe(line, line, loopOf("2", line), runChild("child")), manual("child", line))
	t.Cleanup(p.Close)
	p.speech = SpeechQueue{Voice: sink, Proj: fakeReader{user: projection.User{IsActive: true, Status: "paid"}}}

	deliveries := []string{"", "5292b5d5721e379066e91a8897b7901a", "4bf92f3577b34da6a3ce929d0e0e4736"}
	for _, traceID := range deliveries {
		require.NoError(t, p.Process(cheerMessage(123, traceID)))
	}

	want := recipeSpeechIDs(
		"ev-1>id-cheer:auto:id-cheer:0",
		"ev-1>id-cheer:auto:id-cheer:1",
		"ev-1>id-cheer:auto:id-cheer:2.body.0@1",
		"ev-1>id-cheer:auto:id-cheer:2.body.0@2",
		"ev-1>child:auto:child:0~auto:id-cheer:3",
	)
	assert.Equal(t, slices.Repeat(want, len(deliveries)), sink.eventIDs())
}

func TestDurableRepeatedSegmentKeepsTheSpokenLineID(t *testing.T) {
	voice := &speechSink{enabled: true}
	loyalty := &blockingLoyalty{autoLoyalty: &autoLoyalty{}, entered: make(chan struct{}), release: make(chan struct{})}
	reader := fakeReader{user: projection.User{IsActive: true, Status: "paid"}, modules: map[string]projection.ModuleView{catalog.ModAutomations: on()}}
	rig := newDurableRig(t, queueRigOptions{proj: reader, loyalty: loyalty, voice: voice},
		cheerRecipe(delayMS(20), act("speak", obj{"text": "thanks"}), counterSet("slow")))
	defer close(loyalty.release)
	require.NoError(t, rig.replicas[0].Process(cheerMessage(rig.bid, "5292b5d5721e379066e91a8897b7901a")))
	<-loyalty.entered
	rig.kill(0)

	require.Eventually(t, func() bool { return len(voice.eventIDs()) == 2 }, durableTestSettle, time.Millisecond)
	checkSentTwiceWithOneID(t, voice.eventIDs())
}
