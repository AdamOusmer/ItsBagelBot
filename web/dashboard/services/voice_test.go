// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nats-io/nats.go"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type served struct {
	subject string
	body    map[string]any
}

func voiceServices(t *testing.T, replies map[string]string) (*services.Services, *[]served) {
	t.Helper()
	nc := bustest.NATS(t)
	var seen []served
	for subject, reply := range replies {
		sub, err := nc.Subscribe(subject, func(msg *nats.Msg) {
			var body map[string]any
			_ = json.Unmarshal(msg.Data, &body)
			seen = append(seen, served{msg.Subject, body})
			_ = msg.Respond([]byte(reply))
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sub.Unsubscribe() })
	}
	subjects := services.Subjects{Dashboard: "rpc.dashboard", Overlays: "rpc.overlays"}
	return &services.Services{RPC: rpc.NewClient(nc), Config: services.Config{Subjects: subjects}}, &seen
}

func staffViewingOwner() *session.Session {
	return &session.Session{UserID: "42", Login: "owner", DisplayName: "", ImpersonatorID: "97"}
}

func requireSent(t *testing.T, seen *[]served, want map[string]any) {
	t.Helper()
	for _, call := range *seen {
		for key, value := range want {
			if call.body[key] != value {
				t.Errorf("%s sent %v", call.subject, call.body)
			}
		}
	}
}

func TestVoiceReadsUseTheActingAndBoardIdentity(t *testing.T) {
	svc, seen := voiceServices(t, map[string]string{
		"rpc.dashboard.voice_get":    `{"plan":"premium","period":"2026-11","limit_tokens":90000,"used_tokens":1,"remaining_tokens":89999,"resets_at":"2026-12-01T00:00:00Z","reason":"ok"}`,
		"rpc.dashboard.voice_safety": `{"paused_until":123}`,
	})
	ctx := context.Background()
	allowance, err := svc.VoiceAllowance(ctx, staffViewingOwner())
	if got := [3]any{err, allowance.Reason, allowance.RemainingTokens}; got != [3]any{nil, "ok", int64(89999)} {
		t.Fatalf("allowance %+v, %v", allowance, err)
	}
	paused, err := svc.VoiceSafetyPausedUntil(ctx, staffViewingOwner())
	if err != nil || paused != 123 {
		t.Fatalf("paused %d, %v", paused, err)
	}
	requireSent(t, seen, map[string]any{"actor_id": "42", "broadcaster_user_id": "42"})
}

func TestVoiceSaveAndRotateCarryTheBoard(t *testing.T) {
	svc, seen := voiceServices(t, map[string]string{
		"rpc.overlays.tts.save":   `{"settings":{"enabled":true,"voice":"Puck","max_seconds":45},"configured":true,"revision":7}`,
		"rpc.overlays.tts.rotate": `{"url":"https://overlay.itsbagelbot.com/tts#abc","revision":8}`,
	})
	ctx := context.Background()
	sess := staffViewingOwner()
	view, err := svc.VoiceSave(ctx, sess, overlaysrpc.TtsSaveRequest{Settings: overlaysrpc.TtsSettings{Enabled: true, Voice: "Puck", MaxSeconds: 45}, Revision: 6})
	if err != nil || view.Revision != 7 {
		t.Fatalf("save %+v, %v", view, err)
	}
	if url, err := svc.VoiceRotateOverlay(ctx, sess); err != nil || url != "https://overlay.itsbagelbot.com/tts#abc" {
		t.Fatalf("rotate %q, %v", url, err)
	}
	requireSent(t, seen, map[string]any{"user_id": "42"})
}

func TestVoiceBlockCarriesTheBoardAndRefusalsSurface(t *testing.T) {
	svc, seen := voiceServices(t, map[string]string{
		"rpc.overlays.tts.block":   `{"viewers":[{"viewer_id":"5","viewer_login":"spammer","created_at":1}]}`,
		"rpc.overlays.tts.unblock": `{"error":"conflict","code":"conflict"}`,
	})
	ctx := context.Background()
	sess := staffViewingOwner()
	if viewers, err := svc.VoiceBlock(ctx, sess, overlaysrpc.TtsViewerBlock{ViewerID: "5", ViewerLogin: "spammer"}); err != nil || len(viewers) != 1 {
		t.Fatalf("block %v, %v", viewers, err)
	}
	if _, err := svc.VoiceUnblock(ctx, sess, overlaysrpc.TtsViewerBlock{ViewerID: "5"}); rpc.CodeOf(err) != rpc.CodeConflict {
		t.Fatalf("unblock error %v", err)
	}
	requireSent(t, seen, map[string]any{"user_id": "42"})
}
