// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"net/http"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"

	"github.com/stretchr/testify/require"
)

type recordedDrops []string

func (r *recordedDrops) SetChatDrop(_ context.Context, _, code string) error {
	*r = append(*r, code)
	return nil
}

func TestProcessRecordsWhyTwitchRefusesReplies(t *testing.T) {
	const sent = `{"data":[{"is_sent":true}]}`
	dropped := func(code string) string {
		return `{"data":[{"is_sent":false,"drop_reason":{"code":"` + code + `"}}]}`
	}
	for _, tc := range []struct {
		name  string
		held  string
		age   time.Duration
		lane  Lane
		reply string
		want  recordedDrops
	}{
		{"first refusal", "", 0, LanePremium, dropped("followers_only_mode"), recordedDrops{"followers_only_mode"}},
		{"refusal without a reason", "", 0, LanePremium, `{"data":[{"is_sent":false}]}`, recordedDrops{"unknown"}},
		{"repeat inside a minute", "followers_only_mode", time.Second, LanePremium, dropped("followers_only_mode"), nil},
		{"repeat after a minute", "followers_only_mode", 2 * time.Minute, LanePremium, dropped("followers_only_mode"), recordedDrops{"followers_only_mode"}},
		{"duplicate text is not a channel problem", "", 0, LanePremium, dropped("msg_duplicate"), nil},
		{"healthy send writes nothing", "", 0, LanePremium, sent, nil},
		{"send clears a room mode", "followers_only_mode", time.Hour, LanePremium, sent, recordedDrops{""}},
		{"send keeps an AutoMod hold", "automod_held", time.Hour, LanePremium, sent, nil},
		{"test message clears an AutoMod hold", "automod_held", time.Hour, LaneSystem, sent, recordedDrops{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got recordedDrops
			rt := &scriptedTransport{responses: []scriptedResponse{{status: http.StatusOK, body: tc.reply}}}
			w := pipelineWorker(t, rt, withLane(tc.lane), func(c *Config) { c.ChatHealth = &got })
			w.registry.Prime(manage.Channel{BroadcasterID: testBroadcaster, Enabled: true, IsMod: true, ChatDropCode: tc.held, ChatDroppedAt: time.Now().Add(-tc.age)})
			require.NoError(t, testMessage{Type: outgress.TypeChat, Payload: `{"message":"hi"}`}.send(w))
			require.Equal(t, tc.want, got)
		})
	}
}
