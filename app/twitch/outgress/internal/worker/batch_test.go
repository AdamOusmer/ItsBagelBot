// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/kvstate/kvtest"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errAmbiguousTwitchFailure = errors.New("ambiguous twitch failure")

var threeChatBatch = batchOf(chatItem("one"), chatItem("two"), chatItem("three"))

func batchOf(items ...string) testMessage {
	return testMessage{Type: "batch", Payload: `{"id":"batch-1","items":[` + strings.Join(items, ",") + `]}`}
}

func chatItem(text string) string {
	return `{"type":"chat","payload":{"broadcaster_id":"` + testBroadcaster + `","message":"` + text + `"}}`
}

type batchRetryCase struct {
	name         string
	batch        testMessage
	script       []scriptedResponse
	first, retry []recordedRequest
}

type settingStep struct {
	kind, fields string
	sent         recordedRequest
}

func (s settingStep) retryCase() batchRetryCase {
	return batchRetryCase{
		name:   s.kind + " is sent until Twitch answers",
		batch:  batchOf(`{"type":"`+s.kind+`",`+s.fields+`}`, chatItem("done")),
		script: []scriptedResponse{{status: 502}, {status: 200}},
		first:  []recordedRequest{s.sent},
		retry:  []recordedRequest{s.sent, chatLine("done")},
	}
}

type endingStep struct{ kind, path, status string }

func (s endingStep) retryCase() batchRetryCase {
	contest := func(status string) scriptedResponse {
		return scriptedResponse{status: 200, body: `{"data":[{"id":"c1","status":"` + status + `"}]}`}
	}
	end := call("PATCH", s.path, broadcasterAuth, endBody(expectedEnding{id: "c1", status: s.status}))
	return batchRetryCase{
		name:   s.kind + " is checked again and not ended twice",
		batch:  batchOf(`{"type":"`+s.kind+`","payload":{"status":"`+s.status+`"}}`, chatItem("done")),
		script: []scriptedResponse{contest("ACTIVE"), {status: 502}, contest(s.status)},
		first:  []recordedRequest{latest(s.path), end},
		retry:  []recordedRequest{latest(s.path), chatLine("done")},
	}
}

const (
	inChannel   = "?broadcaster_id=" + testBroadcaster
	asModerator = inChannel + "&" + mod
	onRoles     = inChannel + "&user_id=777"
)

var settingSteps = []settingStep{
	{"redemption_update", `"reward_id":"rw-1","redemption_id":"rd-1","status":"CANCELED"`, call("PATCH", "/helix/channel_points/custom_rewards/redemptions"+inChannel+"&reward_id=rw-1&id=rd-1", broadcasterAuth, `{"status":"CANCELED"}`)},
	{"raid_cancel", `"payload":{}`, call("DELETE", "/helix/raids"+inChannel, broadcasterAuth, "")},
	{"ban", `"payload":{"data":{"user_id":"1"}}`, call("POST", "/helix/moderation/bans"+asModerator, botAuth, `{"data":{"user_id":"1"}}`)},
	{"timeout", `"payload":{"data":{"user_id":"1","duration":60}}`, call("POST", "/helix/moderation/bans"+asModerator, botAuth, `{"data":{"user_id":"1","duration":60}}`)},
	{"unban", `"target_user_id":"1"`, call("DELETE", "/helix/moderation/bans"+asModerator+"&user_id=1", botAuth, "")},
	{"unban_resolve", `"payload":{"request_id":"req-9","status":"denied"}`, call("PATCH", "/helix/moderation/unban_requests"+asModerator+"&status=denied&unban_request_id=req-9", botAuth, "")},
	{"delete", `"msg_id":"abc-123"`, call("DELETE", "/helix/moderation/chat"+asModerator+"&message_id=abc-123", botAuth, "")},
	{"mod_add", `"target_user_id":"777"`, call("POST", "/helix/moderation/moderators"+onRoles, broadcasterAuth, "")},
	{"mod_remove", `"target_user_id":"777"`, call("DELETE", "/helix/moderation/moderators"+onRoles, broadcasterAuth, "")},
	{"vip_add", `"target_user_id":"777"`, call("POST", "/helix/channels/vips"+onRoles, broadcasterAuth, "")},
	{"vip_remove", `"target_user_id":"777"`, call("DELETE", "/helix/channels/vips"+onRoles, broadcasterAuth, "")},
	{"shield_mode", `"payload":{"is_active":true}`, call("PUT", "/helix/moderation/shield_mode"+asModerator, botAuth, `{"is_active":true}`)},
	{"chat_settings", `"payload":{"mode":"emote","enabled":true}`, chatSettingsCall(`{"emote_mode":true}`)},
	{"branded_content", `"payload":{"enabled":true}`, call("PATCH", "/helix/channels"+inChannel, broadcasterAuth, `{"is_branded_content":true}`)},
}

func batchRetryCases() []batchRetryCase {
	setTitle := call("PATCH", "/helix/channels"+inChannel, broadcasterAuth, `{"title":"New title"}`)
	cases := []batchRetryCase{
		{
			name:   "a chat line is never sent twice",
			batch:  threeChatBatch,
			script: []scriptedResponse{{status: 204}, {err: errAmbiguousTwitchFailure}},
			first:  []recordedRequest{chatLine("one"), chatLine("two")},
			retry:  []recordedRequest{chatLine("three")},
		},
		{
			name:   "channel_update is sent until Twitch answers and confirmed once",
			batch:  batchOf(`{"type":"channel_update","payload":{"field":"title","value":"New title","locale":"en","user":"alice"}}`, chatItem("done")),
			script: []scriptedResponse{{status: 502}, {status: 204}},
			first:  []recordedRequest{setTitle},
			retry:  []recordedRequest{setTitle, chatLine("@alice updated the title to: New title"), chatLine("done")},
		},
		endingStep{"poll_end", "/helix/polls", "TERMINATED"}.retryCase(),
		endingStep{"prediction_end", "/helix/predictions", "CANCELED"}.retryCase(),
	}
	for _, step := range settingSteps {
		cases = append(cases, step.retryCase())
	}
	return cases
}

type failingCheckpoints struct{ err error }

func (f failingCheckpoints) Acquire(context.Context, BatchLease, time.Duration) (bool, error) {
	return true, nil
}
func (f failingCheckpoints) Next(context.Context, string) (int, error) { return 0, nil }
func (f failingCheckpoints) SaveNext(context.Context, BatchLease, int, time.Duration) error {
	return f.err
}
func (f failingCheckpoints) Release(context.Context, BatchLease) error { return nil }

func TestBatchRetryRepeatsOnlyStepsThatSetOrSettle(t *testing.T) {
	for _, tc := range batchRetryCases() {
		t.Run(tc.name, func(t *testing.T) {
			rt := &scriptedTransport{responses: tc.script}
			w := pipelineWorker(t, rt, withBatchStore(NewJetStreamBatchStore(kvtest.New())))

			require.Error(t, tc.batch.send(w))
			first := rt.recorded()
			assert.Equal(t, tc.first, first, "items go out in order and stop at the failed one")

			require.NoError(t, tc.batch.send(w))
			assert.Equal(t, tc.retry, rt.recorded()[len(first):], "the retry picks up from the saved position")
		})
	}
}

func TestBatchCheckpointFailureDoesNotSendItem(t *testing.T) {
	want := errors.New("valkey unavailable")
	rt := &scriptedTransport{}
	w := pipelineWorker(t, rt, withBatchStore(failingCheckpoints{err: want}))

	err := threeChatBatch.send(w)

	require.ErrorIs(t, err, want)
	assert.Empty(t, rt.recorded(), "an item is never sent without its at-most-once checkpoint")
}

func TestBatchWithoutAStoreIsRetriedLater(t *testing.T) {
	rt := &scriptedTransport{}

	err := threeChatBatch.send(pipelineWorker(t, rt))

	require.Error(t, err)
	assert.Empty(t, rt.recorded())
}

func TestBatchJSONDecoderPrecompiles(t *testing.T) {
	require.NoError(t, PrepareJSON())
}

func TestBatchWireCodecPreservesItems(t *testing.T) {
	body := []byte(`{"type":"batch","broadcaster_id":"123","payload":{"id":"batch-1","items":[{"type":"chat","payload":{"message":"one"}},{"type":"chat","payload":{"message":"two"}}]}}`)
	var got outgress.Message
	if err := decodeMessage(body, &got); err != nil {
		t.Fatal(err)
	}
	var batch outgress.Batch
	if err := decodeBatch(got.Payload, &batch); err != nil {
		t.Fatal(err)
	}
	if batch.ID != "batch-1" || len(batch.Items) != 2 {
		t.Fatalf("decoded batch = %#v", batch)
	}
}

func TestNewValkeyBatchStorePinsProgressReadsToThePrimary(t *testing.T) {
	assert.True(t, pkg_valkey.IsPrimary(NewValkeyBatchStore(nil).client),
		"batch progress is read back by the lock holder that wrote it")
}
