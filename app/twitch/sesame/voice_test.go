// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/internal/config"
	"ItsBagelBot/app/twitch/sesame/internal/voice"
	"ItsBagelBot/app/twitch/sesame/modules"
	"ItsBagelBot/internal/domain/event/lane"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestPipelineContinuesAfterTTSProvisioningFailure(t *testing.T) {
	t.Setenv("WORKER_TTS_BUS_JWT", "")
	core, logs := observer.New(zap.InfoLevel)
	log := zap.New(core)
	pub := bustest.NewPublisher()
	deps := engine.Deps{Log: log, Pub: pub, Proj: voiceTestProjection{}}
	w := wireCtx{ctx: t.Context(), cfg: &config.Config{TTSEnabled: true}, log: log}
	t.Cleanup(startVoice(w, &deps))
	require.Eventually(t, func() bool {
		return logs.FilterMessage("TTS bus unavailable, retrying provisioning").Len() > 0
	}, 3*time.Second, 10*time.Millisecond)

	registry := engine.NewRegistry(log, modules.Alerts(deps), modules.AlertVoice(deps))
	pipe := engine.NewPipeline(deps, registry, engine.Config{OutgressStandard: "out"})
	t.Cleanup(pipe.Close)
	env := lane.Envelope{
		Type: "channel.cheer", Lane: "standard", MsgID: "cheer-1", BroadcasterUserID: "2",
		Event: []byte(`{"user_name":"Viewer","broadcaster_user_id":"2","bits":100,"message":"Hello stream!"}`),
	}
	payload, err := codec.Marshal(env)
	require.NoError(t, err)
	require.NoError(t, pipe.Process(bus.NewMessage(env.MsgID, payload)))
	require.Len(t, pub.On("out"), 1)

	skipped := logs.FilterMessage("voice alert skipped").All()
	require.Len(t, skipped, 1)
	require.Equal(t, "unavailable", skipped[0].ContextMap()["reason"])
}

func TestWiredVoiceRefusesBlockedViewers(t *testing.T) {
	nc := bustest.NATS(t)
	wiring := bus.RPCWiring{NC: nc, Queue: "test-voice", Log: zap.NewNop()}
	require.NoError(t, bus.Serve(wiring, overlaysrpc.TtsSettingsSubject, func(context.Context, overlaysrpc.TtsUserRequest) overlaysrpc.TtsSettingsReply {
		return overlaysrpc.TtsSettingsReply{BlockedViewers: []string{"7"}}
	}))
	wired := &pendingVoice{}
	wired.publisher.Store(&voice.Publisher{RPC: nc})
	speech := engine.Deps{AlertVoice: wired}.Speech()

	for viewer, want := range map[string]bool{"7": false, "8": true} {
		subject := engine.SpeechSubject{BroadcasterID: 2, ViewerID: viewer, Source: voiceplan.SourceViewer}
		_, allowed, err := speech.Screen(t.Context(), subject, moderation.SpeechInput{Message: "hello"})
		require.NoError(t, err)
		require.Equal(t, want, allowed, viewer)
	}
}

type voiceTestProjection struct{ projection.Reader }

func (voiceTestProjection) Modules(context.Context, uint64) (map[string]projection.ModuleView, error) {
	return map[string]projection.ModuleView{"alerts": {Name: "alerts", IsEnabled: true}}, nil
}

func (voiceTestProjection) User(context.Context, uint64) (projection.User, error) {
	return projection.User{Locale: "en"}, nil
}
