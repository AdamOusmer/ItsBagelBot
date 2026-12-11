// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus_test

import (
	"testing"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOverlayPresenceReportsWhetherAStreamAnswers(t *testing.T) {
	table := []struct {
		name    string
		respond func(*nats.Msg)
		want    bool
	}{
		{"no stream open", nil, false},
		{"stream answers", func(m *nats.Msg) { _ = m.Respond([]byte(`{"accepted":true}`)) }, true},
		{"stream silent", func(*nats.Msg) {}, false},
	}
	for _, tc := range table {
		t.Run(tc.name, func(t *testing.T) {
			nc := bustest.JetStream(t)
			if tc.respond != nil {
				sub, err := nc.QueueSubscribe("overlays.session.presence.42", "presence", tc.respond)
				require.NoError(t, err)
				t.Cleanup(func() { _ = sub.Unsubscribe() })
				require.NoError(t, nc.Flush())
			}
			connected, err := bus.NewOverlayPresence(nc).TTSConnected(t.Context(), "42")
			require.NoError(t, err)
			assert.Equal(t, tc.want, connected)
		})
	}
}
