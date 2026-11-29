// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"net/http"
	"testing"

	"ItsBagelBot/internal/domain/outgress"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestProcessLogsTwitchChatDropReason(t *testing.T) {
	reasons := map[string]map[string]any{
		`{"data":[{"is_sent":false,"drop_reason":{"code":"automod_held","message":"Your message is being checked by mods"}}]}`: {
			"broadcaster_id": testBroadcaster, "drop_code": "automod_held", "drop_reason": "Your message is being checked by mods",
		},
		`{"data":[{"is_sent":false}]}`: {"broadcaster_id": testBroadcaster, "drop_code": "", "drop_reason": ""},
		`{"data":[{"is_sent":true,"drop_reason":null}]}`: nil,
	}
	for reply, want := range reasons {
		core, logs := observer.New(zapcore.WarnLevel)
		rt := &scriptedTransport{responses: []scriptedResponse{{status: http.StatusOK, body: reply}}}
		w := pipelineWorker(t, rt, withLog(zap.New(core)))
		require.NoError(t, testMessage{Type: outgress.TypeChat, Payload: `{"message":"hi"}`}.send(w))

		var got map[string]any
		if dropped := logs.FilterMessage("twitch dropped chat message").All(); len(dropped) == 1 {
			got = dropped[0].ContextMap()
		}
		require.Equal(t, want, got, reply)
	}
}
