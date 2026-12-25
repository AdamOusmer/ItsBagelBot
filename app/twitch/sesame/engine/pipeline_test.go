// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func envelopeMsg(t *testing.T, id string, fields map[string]any) *bus.Message {
	t.Helper()
	body := map[string]any{"type": eventsub.ChatMessage, "lane": "standard", "broadcaster_user_id": "123"}
	maps.Copy(body, fields)
	encoded, err := codec.Marshal(body)
	require.NoError(t, err)
	return bus.NewMessage(id, encoded)
}

func chatMsg(t *testing.T, laneName, text string) *bus.Message {
	t.Helper()
	return envelopeMsg(t, "uuid-1", map[string]any{"lane": laneName, "chatter_user_id": "999", "text": text})
}

func commandMsg(t *testing.T, msgID, text string) *bus.Message {
	t.Helper()
	return envelopeMsg(t, "uuid-"+msgID, map[string]any{"msg_id": msgID, "chatter_user_id": "999", "text": text})
}

func eventMsg(t *testing.T, eventType string) *bus.Message {
	t.Helper()
	return envelopeMsg(t, "uuid-event", map[string]any{"type": eventType})
}

func cohortMsg(t *testing.T, size int, text string, extra map[string]any) *bus.Message {
	t.Helper()
	senders := make([]map[string]any, size)
	for i := range senders {
		senders[i] = map[string]any{"chatter_user_id": strconv.Itoa(i + 1)}
	}
	fields := map[string]any{"text": text, "senders": senders}
	maps.Copy(fields, extra)
	return envelopeMsg(t, "cohort", fields)
}

func chatEnv(text, badgeRole string) lane.Envelope {
	env := lane.Envelope{
		Type:              eventsub.ChatMessage,
		Lane:              "standard",
		Text:              text,
		BroadcasterUserID: "123",
		ChatterUserID:     "999",
		ChatterUserLogin:  "alice",
	}
	if badgeRole != "" {
		env.Badges = []lane.Badge{{SetID: badgeRole}}
	}
	return env
}

func outputOf(m outgress.Message) module.Output {
	if m.Type != outgress.TypeBatch {
		var inner struct {
			Message string `json:"message"`
		}
		_ = codec.Unmarshal(m.Payload, &inner)
		return module.Output{Type: m.Type, Color: m.Color, Text: inner.Message}
	}
	var batch outgress.Batch
	_ = codec.Unmarshal(m.Payload, &batch)
	out := module.Output{Type: m.Type, BatchID: batch.ID}
	for _, item := range batch.Items {
		out.Items = append(out.Items, outputOf(item))
	}
	return out
}

func runChat(t *testing.T, p *Pipeline, env lane.Envelope) ([]module.Output, error) {
	t.Helper()
	pub := p.pub.(*fakePublisher)
	before := len(pub.snapshot())
	body, err := codec.Marshal(env)
	require.NoError(t, err)

	processErr := p.Process(bus.NewMessage("uuid-chat", body))

	var got []module.Output
	for _, c := range pub.snapshot()[before:] {
		got = append(got, outputOf(c.msg))
	}
	return got, processErr
}

func replies(t *testing.T, p *Pipeline, env lane.Envelope) []module.Output {
	t.Helper()
	got, err := runChat(t, p, env)
	require.NoError(t, err)
	return got
}

func chatMessageText(t *testing.T, m outgress.Message) string {
	t.Helper()
	var inner struct {
		Message string `json:"message"`
	}
	require.NoError(t, codec.Unmarshal(m.Payload, &inner))
	return inner.Message
}

func emitLocaleModule(eventType string) module.Module {
	b := module.NewModule("", module.KindCore)
	b.On(eventType, func(_ context.Context, c *module.Context, emit module.Emit) error {
		emit(&module.Output{
			Type:          outgress.TypeChat,
			BroadcasterID: c.Env.BroadcasterUserID,
			Text:          c.Locale,
		})
		return nil
	})
	return b.Build()
}

func errCore() module.Module {
	b := module.NewModule("", module.KindCore)
	b.On(eventsub.ChatMessage, func(context.Context, *module.Context, module.Emit) error {
		return errors.New("boom")
	})
	return b.Build()
}

func configEcho(prefix, name string, kind module.Kind) module.Module {
	b := module.NewModule(name, kind)
	b.On(eventsub.ChatMessage, func(_ context.Context, c *module.Context, emit module.Emit) error {
		emit(&module.Output{Type: outgress.TypeChat, BroadcasterID: c.Env.BroadcasterUserID, Text: prefix + ":" + string(c.Config)})
		return nil
	})
	return b.Build()
}

func outputModule(o module.Output) module.Module {
	b := module.NewModule("", module.KindCore)
	b.On(eventsub.ChatMessage, func(_ context.Context, c *module.Context, emit module.Emit) error {
		o.BroadcasterID = c.Env.BroadcasterUserID
		emit(&o)
		return nil
	})
	return b.Build()
}

type published struct {
	Subject string
	Type    string
	Color   string
	Text    string
}

func publishedMessages(pub *fakePublisher) []published {
	var out []published
	for _, c := range pub.snapshot() {
		var inner struct {
			Message string `json:"message"`
		}
		_ = codec.Unmarshal(c.msg.Payload, &inner)
		out = append(out, published{Subject: c.subject, Type: c.msg.Type, Color: c.msg.Color, Text: inner.Message})
	}
	return out
}

type processCase struct {
	name    string
	lane    string
	text    string
	raw     []byte
	cohort  int
	reader  fakeReader
	modules []module.Module
	pubErr  error
	wantErr bool
	want    []published
}

func (tc processCase) message(t *testing.T) *bus.Message {
	t.Helper()
	switch {
	case tc.raw != nil:
		return bus.NewMessage("uuid-bad", tc.raw)
	case tc.cohort > 0:
		return cohortMsg(t, tc.cohort, tc.text, nil)
	}
	return chatMsg(t, tc.lane, tc.text)
}

func processRoutingCases() []processCase {
	pong := emitModule("", module.KindCore, "pong")

	return []processCase{
		{name: "a malformed envelope is quarantined", raw: []byte("{not json"), modules: []module.Module{pong}, wantErr: true},
		{name: "a chat line with no module acks and emits nothing", lane: "premium", text: "hi"},
		{
			name: "chat is emitted to the standard lane", lane: "standard", text: "hi", modules: []module.Module{pong},
			want: []published{{standardSubj, outgress.TypeChat, "", "pong"}},
		},
		{
			name: "chat is emitted to the premium lane", lane: "premium", text: "hi", modules: []module.Module{pong},
			want: []published{{premiumSubj, outgress.TypeChat, "", "pong"}},
		},
		{
			name: "a failing required module nacks", lane: "standard", text: "hi", wantErr: true,
			modules: []module.Module{errCore(), emitModule("", module.KindCore, "still here")},
			want:    []published{{standardSubj, outgress.TypeChat, "", "still here"}},
		},
		{
			name: "a publish error nacks", lane: "standard", text: "hi", modules: []module.Module{pong},
			pubErr: errors.New("broker down"), wantErr: true,
		},
	}
}

func processEmissionCases() []processCase {
	slur := moderation.EmbeddedLexicon().Terms(moderation.CatHate)[0]

	return []processCase{
		{
			name: "TestEmitTranslatesSlashVerbOnModulePath", lane: "standard", text: "hi",
			modules: []module.Module{emitModule("", module.KindCore, "/announcegreen big news")},
			want:    []published{{standardSubj, outgress.TypeAnnounce, "green", "big news"}},
		},
		{
			name: "TestEmitDropsEmptySlashAction", lane: "standard", text: "hi",
			modules: []module.Module{emitModule("", module.KindCore, "/shoutout")},
		},
		{
			name: "an emitted empty pin is dropped", lane: "standard", text: "hi",
			modules: []module.Module{emitModule("", module.KindCore, "/pin")},
		},
		{
			name: "an emitted empty chat line is dropped", lane: "standard", text: "hi",
			modules: []module.Module{emitModule("", module.KindCore, "")},
		},
		{
			name: "TestEmitLeavesMePassthrough", lane: "standard", text: "hi",
			modules: []module.Module{emitModule("", module.KindCore, "/me waves")},
			want:    []published{{standardSubj, outgress.TypeChat, "", "/me waves"}},
		},
		{
			name: "an emission carrying floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{emitModule("", module.KindCore, "so true "+slur+" moment")},
		},
		{
			name: "an emission carrying floor content beside punctuation is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{emitModule("", module.KindCore, "alice hugs "+slur+"!")},
		},
		{
			name: "an announcement whose cut text carries floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{emitModule("", module.KindCore, "/announce "+strings.Repeat("a", 499-len(slur))+" "+slur+"x")},
		},
		{
			name: "milder language still goes out", lane: "standard", text: "hello",
			modules: []module.Module{emitModule("", module.KindCore, "hell of a play, that was bullshit ref")},
			want:    []published{{standardSubj, outgress.TypeChat, "", "hell of a play, that was bullshit ref"}},
		},
	}
}

func processConfirmedActionCases() []processCase {
	slur := moderation.EmbeddedLexicon().Terms(moderation.CatHate)[0]
	floorLine := "so true " + slur + " moment"

	return []processCase{
		{
			name: "a clip whose title carries floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: floorLine})},
		},
		{
			name: "a clip title is checked without its leading slashes", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: "/" + slur})},
		},
		{
			name: "a clip whose reply template carries floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Template: floorLine + " {clip:url}"})},
		},
		{
			name: "every choice of a clip reply is checked", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: "Sick play", Template: "{choice:" + slur + ",nice} {clip:url}"})},
		},
		{
			name: "the fallback for an empty clip title is checked", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Template: "{clip:title|" + slur + "} {clip:url}"})},
		},
		{
			name: "every choice inside a clip title is checked", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: "nice,/" + slur, Template: "{choice:{clip:title}} {clip:url}"})},
		},
		{
			name: "a clip title is checked as a nested token prints it", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: slur[:1] + "}" + slur[1:2] + "|" + slur[2:], Template: "{choice:{user} got {clip:title},Nice {clip:title}} {clip:url}"})},
		},
		{
			name: "a clip whose clipper name carries floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: slur, Text: "Sick play"})},
		},
		{
			name: "a stream title carrying floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeChannelUpdate, Reason: "title", Text: floorLine})},
		},
		{
			name: "a stream tag carrying floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeChannelUpdate, Reason: "tags", Text: "english," + slur + ",cozy"})},
		},
		{
			name: "a whisper carrying floor content is suppressed", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeWhisper, To: "alice", Action: outgress.Whisper{Message: floorLine}})},
		},
		{
			name: "an ordinary whisper still goes out", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeWhisper, To: "alice", Action: outgress.Whisper{Message: "you won the raffle"}})},
			want:    []published{{standardSubj, outgress.TypeWhisper, "", "you won the raffle"}},
		},
		{
			name: "an ordinary clip still goes out", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeClip, To: "alice", Text: "Sick play", Template: "{user} clipped {clip:title}: {clip:url}"})},
			want:    []published{{standardSubj, outgress.TypeClip, "", ""}},
		},
		{
			name: "ordinary stream tags still go out", lane: "standard", text: "hello",
			modules: []module.Module{outputModule(module.Output{Type: outgress.TypeChannelUpdate, Reason: "tags", Text: "english,cozy"})},
			want:    []published{{standardSubj, outgress.TypeChannelUpdate, "", ""}},
		},
	}
}

func processCommandCases() []processCase {
	command := fakeReader{cmd: projection.Command{Name: "hi", Response: "hello", IsActive: true}, cmdFound: true}

	return []processCase{
		{name: "a cohort never dispatches a command", text: "!hi", cohort: 2, reader: command},
		{
			name: "a normal command line still dispatches", lane: "standard", text: "!hi", reader: command,
			want: []published{{standardSubj, outgress.TypeChat, "", "hello"}},
		},
	}
}

func processModuleCases() []processCase {
	return []processCase{
		{
			name: "an enabled default module receives its configured blob", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindDefault)},
			reader:  fakeReader{modules: map[string]projection.ModuleView{"m": {Name: "m", IsEnabled: true, Configs: []byte(`{"x":1}`)}}},
			want:    []published{{standardSubj, outgress.TypeChat, "", `m:{"x":1}`}},
		},
		{
			name: "a disabled default module stays silent", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindDefault)},
			reader:  fakeReader{modules: map[string]projection.ModuleView{"m": {Name: "m", IsEnabled: false}}},
		},
		{
			name: "a default module without a projection row runs with no config", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindDefault)},
			want:    []published{{standardSubj, outgress.TypeChat, "", "m:"}},
		},
		{
			name: "an opt-in module without a projection row stays silent", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindOptIn)},
		},
		{
			name: "an enabled opt-in module receives its configured blob", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindOptIn)},
			reader:  fakeReader{modules: map[string]projection.ModuleView{"m": {Name: "m", IsEnabled: true, Configs: []byte(`{"m":"hi"}`)}}},
			want:    []published{{standardSubj, outgress.TypeChat, "", `m:{"m":"hi"}`}},
		},
		{
			name: "a disabled opt-in module stays silent", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindOptIn)},
			reader:  fakeReader{modules: map[string]projection.ModuleView{"m": {Name: "m", IsEnabled: false}}},
		},
		{
			name: "a core module runs beside a configured module without inheriting its config", lane: "standard", text: "hi",
			modules: []module.Module{configEcho("m", "m", module.KindDefault), configEcho("core", "", module.KindCore)},
			reader:  fakeReader{modules: map[string]projection.ModuleView{"m": {Name: "m", IsEnabled: true, Configs: []byte(`{"x":1}`)}}},
			want: []published{
				{standardSubj, outgress.TypeChat, "", `m:{"x":1}`},
				{standardSubj, outgress.TypeChat, "", "core:"},
			},
		},
	}
}

func TestProcessEmitsAtTheBroker(t *testing.T) {
	for _, tc := range slices.Concat(processRoutingCases(), processEmissionCases(), processConfirmedActionCases(), processCommandCases(), processModuleCases()) {
		t.Run(tc.name, func(t *testing.T) {
			pub := &fakePublisher{failErr: tc.pubErr}

			err := newPipelineWith(pub, tc.reader, tc.modules...).Process(tc.message(t))

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.want, publishedMessages(pub))
		})
	}
}

func TestProcessLoadsLocaleForEventHandlers(t *testing.T) {
	pub := &fakePublisher{}
	p := newPipelineWith(pub, fakeReader{user: projection.User{Locale: "fr"}}, emitLocaleModule("stream.online"))

	require.NoError(t, p.Process(eventMsg(t, "stream.online")))

	assert.Equal(t, []published{{standardSubj, outgress.TypeChat, "", "fr"}}, publishedMessages(pub))
}

type countingChatLines struct {
	calls []uint64
}

func (c *countingChatLines) countChatLine(_ context.Context, broadcasterID uint64, _ timerChatConfig) {
	c.calls = append(c.calls, broadcasterID)
}

func TestProcessCountsViewerChatLinesOnly(t *testing.T) {
	cases := []struct {
		name      string
		botID     string
		event     string
		wantCalls []uint64
	}{
		{name: "viewer line", wantCalls: []uint64{123}},
		{name: "bot's own line", botID: "999"},
		{name: "non-chat event", event: "stream.online"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			counter := &countingChatLines{}
			d := Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), ChatLines: counter}
			p := NewPipeline(d, NewRegistry(zap.NewNop()), Config{BotID: tc.botID, OutgressPremium: premiumSubj, OutgressStandard: standardSubj})
			msg := chatMsg(t, "standard", "hi")
			if tc.event != "" {
				msg = eventMsg(t, tc.event)
			}

			require.NoError(t, p.Process(msg))

			assert.Equal(t, tc.wantCalls, counter.calls)
		})
	}
}

func TestProcessFeedsRosterFromChatLines(t *testing.T) {
	p := newPipelineWith(&fakePublisher{}, fakeReader{})
	line := envelopeMsg(t, "uuid-roster", map[string]any{
		"chatter_user_id": "7", "chatter_user_login": "bob", "chatter_user_name": "Bob", "text": "hi",
	})

	require.NoError(t, p.Process(line))

	v, ok := p.roster.Resolve(123, "bob")
	require.True(t, ok)
	assert.Equal(t, Viewer{ID: 7, Login: "bob", Name: "Bob"}, v)
}

func TestProcessOutputIDsFollowTheEventID(t *testing.T) {
	cases := []struct {
		name      string
		eventIDs  []string
		wantIDs   int
		wantEmpty bool
	}{
		{"a replayed event reuses its output id", []string{"event-1", "event-1"}, 1, false},
		{"distinct events use distinct output ids", []string{"event-1", "event-2"}, 2, false},
		{"an event without an id publishes ordinarily", []string{""}, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub := &fakePublisher{}
			p := newPipelineWith(pub, fakeReader{}, emitModule("", module.KindCore, "pong"))
			for _, eventID := range tc.eventIDs {
				fields := map[string]any{"chatter_user_id": "999", "text": "hi"}
				if eventID != "" {
					fields["event_id"], fields["msg_id"] = eventID, "chat-message-1"
				}
				require.NoError(t, p.Process(envelopeMsg(t, "uuid-"+eventID, fields)))
			}

			ids := map[string]bool{}
			for _, c := range pub.snapshot() {
				ids[c.id] = true
			}

			assert.Len(t, pub.snapshot(), len(tc.eventIDs))
			assert.Len(t, ids, tc.wantIDs)
			assert.Equal(t, tc.wantEmpty, ids[""])
		})
	}
}

func TestProcessOutputKeepsOriginalEventTime(t *testing.T) {
	for _, timestamp := range []string{"2026-11-16T10:00:00.123Z", "", "invalid"} {
		t.Run(timestamp, func(t *testing.T) {
			pub := &fakePublisher{}
			p := newPipelineWith(pub, fakeReader{}, emitModule("", module.KindCore, "pong"))
			msg := envelopeMsg(t, "event-time", map[string]any{
				"chatter_user_id": "999", "text": "hi", "received_at": timestamp,
			})
			require.NoError(t, p.Process(msg))
			got := pub.snapshot()
			require.Len(t, got, 1)
			var want int64
			if original, err := time.Parse(time.RFC3339Nano, timestamp); err == nil {
				want = original.UnixMilli()
			}
			assert.Equal(t, want, got[0].msg.EventAt)
		})
	}
}

func TestPipelineFiltersNestedBatchesBeforePublishing(t *testing.T) {
	blocked := "so true " + moderation.EmbeddedLexicon().Terms(moderation.CatHate)[0] + " moment"
	b := module.NewModule("batch", module.KindCore)
	b.On(eventsub.ChatMessage, func(_ context.Context, c *module.Context, emit module.Emit) error {
		id := c.Env.BroadcasterUserID
		bad := module.Output{Type: outgress.TypeChat, BroadcasterID: id, Text: blocked}
		empty := module.Output{Type: outgress.TypeBatch, BroadcasterID: id, Items: []module.Output{bad}}
		emit(&module.Output{Type: outgress.TypeBatch, BroadcasterID: id, Items: []module.Output{empty}})
		nested := module.Output{Type: outgress.TypeBatch, BroadcasterID: id, Items: []module.Output{
			{Type: outgress.TypePin, BroadcasterID: id, Text: blocked},
			{Type: outgress.TypeChat, BroadcasterID: id, Text: "kept"},
		}}
		emit(&module.Output{Type: outgress.TypeBatch, BroadcasterID: id, Items: []module.Output{
			bad, nested, {Type: outgress.TypeAnnounce, BroadcasterID: id, Text: blocked},
		}})
		assert.Equal(t, 1, c.Emitted)
		return nil
	})
	pub := &fakePublisher{}
	p := newPipelineWith(pub, fakeReader{}, b.Build())
	require.NoError(t, p.Process(chatMsg(t, "standard", "hello")))
	got := pub.snapshot()
	require.Len(t, got, 1)
	expected := module.Output{Type: outgress.TypeBatch, Items: []module.Output{
		{Type: outgress.TypeBatch, Items: []module.Output{{Type: outgress.TypeChat, Text: "kept"}}},
	}}
	require.Equal(t, expected, outputOf(got[0].msg))
}

func TestFailedPublishLeavesFollowingProtectedHandlerForRetry(t *testing.T) {
	pub := &fakePublisher{failErr: errors.New("publish failed")}
	first := emitModule("first", module.KindCore, "first")
	second := emitModule("second", module.KindCore, "second")
	first.ProtectReplay, second.ProtectReplay = true, true
	d := Deps{Proj: fakeReader{}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: pub, Log: zap.NewNop(), Dedup: NewEventDedup(newRecordingStore(), "", time.Hour, nil)}
	p := NewPipeline(d, NewRegistry(zap.NewNop(), first, second), Config{OutgressStandard: standardSubj})
	t.Cleanup(p.Close)
	msg := func() *bus.Message {
		return envelopeMsg(t, "delivery", map[string]any{"event_id": "event", "text": "hello", "chatter_user_id": "999"})
	}
	firstTry := msg()
	require.Error(t, p.Process(firstTry))
	awaitCompletion(t, firstTry, false)
	pub.failErr = nil
	retry := msg()
	require.NoError(t, p.Process(retry))
	awaitCompletion(t, retry, true)
	require.Equal(t, []string{"second"}, pub.chatTexts(t))
}

func TestProcessSkipsInactiveTimerWork(t *testing.T) {
	for _, tc := range []struct {
		name       string
		enabled    bool
		config     string
		automation bool
		want       int
	}{
		{"absent", false, "", false, 0},
		{"module off", false, `{"timers":[{"enabled":true,"minChatLines":1}]}`, false, 0},
		{"empty", true, "", false, 0},
		{"disabled timer", true, `{"timers":[{"enabled":false,"minChatLines":1,"allowOffline":true}]}`, false, 0},
		{"scheduled only", true, `{"timers":[{"enabled":true}]}`, false, 0},
		{"gated", true, `{"timers":[{"enabled":true,"minChatLines":1}]}`, false, 1},
		{"offline", true, `{"timers":[{"enabled":true,"allowOffline":true}]}`, false, 1},
		{"automation only", false, "", true, 1},
		{"invalid config", true, "{", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			views := map[string]projection.ModuleView{}
			if tc.enabled || tc.config != "" {
				views[catalog.ModTimers] = projection.ModuleView{Name: catalog.ModTimers, IsEnabled: tc.enabled, Configs: []byte(tc.config)}
			}
			if tc.automation {
				views[catalog.ModAutomations] = projection.ModuleView{Name: catalog.ModAutomations, IsEnabled: true}
			}
			counter := &countingChatLines{}
			d := Deps{Proj: fakeReader{modules: views}, Live: liveAlways{}, Cooldown: NoopCooldown{}, Pub: &fakePublisher{}, Log: zap.NewNop(), ChatLines: counter}
			p := NewPipeline(d, NewRegistry(d.Log, gatedSilent()), Config{OutgressPremium: premiumSubj, OutgressStandard: standardSubj})
			t.Cleanup(p.Close)
			require.NoError(t, p.Process(chatMsg(t, "standard", "hi")))
			require.Len(t, counter.calls, tc.want)
		})
	}
}
