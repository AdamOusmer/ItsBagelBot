// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testClipURL    = "https://clips.twitch.tv/AbCdEf"
	clipCreateBody = `{"data":[{"id":"AbCdEf","edit_url":"https://clips.twitch.tv/create/AbCdEf"}]}`
)

func sentMessage(t *testing.T, r recordedRequest) string {
	t.Helper()
	var body struct {
		Message string `json:"message"`
	}
	require.NoError(t, codec.Unmarshal([]byte(r.Body), &body))
	return body.Message
}

func TestClipCreationAnnouncesTheClipInChat(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{"credits the clipper and the title", `{"clipper":"viewer","title":"sick play"}`, "viewer clipped: sick play → " + testClipURL},
		{"credits the clipper alone", `{"clipper":"viewer"}`, "viewer made a clip → " + testClipURL},
		{"names the title alone", `{"title":"sick play"}`, "Clip: sick play → " + testClipURL},
		{"announces an anonymous clip", `{}`, "New clip → " + testClipURL},
		{
			"expands a custom template",
			`{"clipper":"viewer","title":"sick play","reply":"{user} made {clip} titled {target}"}`,
			"viewer made " + testClipURL + " titled sick play",
		},
		{"expands the namespaced URL", `{"clipper":"bob","reply":"{user} clipped it: {clip:url}"}`, "bob clipped it: " + testClipURL},
		{
			"keeps unknown tokens literal",
			`{"clipper":"viewer","title":"sick play","reply":"{clipper}: {title} {clip} {mystery}"}`,
			"viewer: sick play " + testClipURL + " {mystery}",
		},
		{
			"TestClipExpandCaseInsensitive",
			`{"clipper":"viewer","title":"sick play","reply":"{Clipper} clipped {TITLE} → {Clip} {broken"}`,
			"viewer clipped sick play → " + testClipURL + " {broken",
		},
		{
			"TestClipExpandSanitizesLeadingSlashTitle",
			`{"clipper":"viewer","title":" /announce pwned","reply":"{title} clipped by {clipper}"}`,
			"announce pwned clipped by viewer",
		},
		{"resolves the dynamic tokens", `{"clipper":"viewer","reply":"{choice:only}, @{user} {random:7-7} {CHOICE:Hi}"}`, "only, @viewer 7 Hi"},
		{"renders an empty choice as nothing", `{"reply":"[{choice:}]"}`, "[]"},
		{"leaves a bare choice literal", `{"reply":"{choice}"}`, "{choice}"},
		{
			"prints a typed brace as text",
			`{"clipper":"viewer","reply":"` + tmpl.LiteralBrace + `choice:/announce hi} {clip:url}"}`,
			"{choice:/announce hi} " + testClipURL,
		},
		{
			"posts a rendered reply with its spacing",
			`{"clipper":"viewer","reply":"\u00a0/announce hi {clip:url}"}`,
			"\u00a0/announce hi " + testClipURL,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := &scriptedTransport{responses: []scriptedResponse{{status: 202, body: clipCreateBody}}}

			require.NoError(t, testMessage{Type: "clip", Payload: tt.payload}.send(pipelineWorker(t, rt)))

			requests := rt.recorded()
			require.Len(t, requests, 2)
			assert.Equal(t, [2]string{"POST", "/helix/clips"}, [2]string{requests[0].Method, requests[0].Path})
			assert.Equal(t, tt.want, sentMessage(t, requests[1]))
		})
	}
}

func TestQuietClipPublishesFactWithoutChat(t *testing.T) {
	rt := &scriptedTransport{responses: []scriptedResponse{{status: 202, body: clipCreateBody}}}
	w := pipelineWorker(t, rt)
	facts := bustest.NewPublisher()
	w.SetFactPublisher(facts)

	msg := testMessage{Type: "clip", Payload: `{"clipper":"bob","title":"boss fight","duration":12.53,"quiet":true}`}
	require.NoError(t, msg.send(w))

	assert.Equal(t, []recordedRequest{call("POST", "/helix/clips?broadcaster_id="+testBroadcaster+"&duration=12.5&title=boss+fight", broadcasterAuth, "")}, rt.recorded())
	published := facts.On(data.SubjectClipCreated)
	require.Len(t, published, 1)
	var fact data.ClipCreated
	require.NoError(t, codec.Unmarshal(published[0].Payload, &fact))
	assert.Equal(t, data.ClipCreated{BroadcasterID: testBroadcaster, ClipID: "AbCdEf", URL: testClipURL, Clipper: "bob", Title: "boss fight"}, fact)
}

func TestClipCreate429WaitsOutTwitchsResetInsteadOfAnImmediateRetry(t *testing.T) {
	reset := time.Now().Add(7 * time.Second)
	rt := &scriptedTransport{responses: []scriptedResponse{{
		status:  http.StatusTooManyRequests,
		headers: http.Header{"Ratelimit-Reset": []string{strconv.FormatInt(reset.Unix(), 10)}},
	}}}

	err := testMessage{Type: "clip", Payload: `{"clipper":"bob"}`}.send(pipelineWorker(t, rt))

	require.Error(t, err)
	assert.Equal(t, "twitch 429 on clip create", err.Error())

	var nack interface{ ExpectedNack() bool }
	require.True(t, errors.As(err, &nack), "429 must mark itself an expected nack, not a real error")
	assert.True(t, nack.ExpectedNack())

	var retryable interface{ RetryAfter() time.Duration }
	require.True(t, errors.As(err, &retryable), "429 must carry Twitch's own backoff")
	assert.InDelta(t, 7*time.Second, retryable.RetryAfter(), float64(time.Second))
}
