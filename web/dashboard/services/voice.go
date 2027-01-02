// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"

	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	sesamerpc "ItsBagelBot/internal/domain/rpc/sesame"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
)

func voiceActor(sess *session.Session) usersrpc.VoiceGetRequest {
	return usersrpc.VoiceGetRequest{ActorID: sess.UserID, BroadcasterUserID: sess.EffectiveID()}
}

func ttsOwner(sess *session.Session) overlaysrpc.TtsUserRequest {
	return overlaysrpc.TtsUserRequest{UserID: sess.EffectiveID()}
}

func (s *Services) VoiceAllowance(ctx context.Context, sess *session.Session) (usersrpc.VoiceAllowance, error) {
	reply, err := rpc.Request[usersrpc.VoiceReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Dashboard + "." + usersrpc.DashboardVerbVoiceGet, Body: voiceActor(sess), Timeout: rpc.ReadTimeout})
	return reply.VoiceAllowance, err
}

func (s *Services) VoiceSafetyPausedUntil(ctx context.Context, sess *session.Session) (int64, error) {
	reply, err := rpc.Request[usersrpc.VoiceSafetyReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Dashboard + "." + usersrpc.DashboardVerbVoiceSafety, Body: voiceActor(sess), Timeout: rpc.ReadTimeout})
	return reply.PausedUntil, err
}

func (s *Services) VoiceOverlay(ctx context.Context, sess *session.Session) (overlaysrpc.TtsView, error) {
	return rpc.Request[overlaysrpc.TtsView](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.get", Body: ttsOwner(sess), Timeout: rpc.ReadTimeout})
}

func (s *Services) VoiceSave(ctx context.Context, sess *session.Session, save overlaysrpc.TtsSaveRequest) (overlaysrpc.TtsView, error) {
	save.TtsUserRequest = ttsOwner(sess)
	return rpc.Request[overlaysrpc.TtsView](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.save", Body: save, Timeout: rpc.WriteTimeout})
}

func (s *Services) VoiceRotateOverlay(ctx context.Context, sess *session.Session) (string, error) {
	reply, err := rpc.Request[overlaysrpc.TtsView](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.rotate", Body: ttsOwner(sess), Timeout: rpc.WriteTimeout})
	return reply.URL, err
}

func (s *Services) VoiceBlocks(ctx context.Context, sess *session.Session) ([]overlaysrpc.TtsViewerBlock, error) {
	reply, err := rpc.Request[overlaysrpc.TtsBlocksReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.blocks", Body: ttsOwner(sess), Timeout: rpc.ReadTimeout})
	return reply.Viewers, err
}

func (s *Services) VoiceBlock(ctx context.Context, sess *session.Session, viewer overlaysrpc.TtsViewerBlock) ([]overlaysrpc.TtsViewerBlock, error) {
	body := overlaysrpc.TtsBlockRequest{TtsUserRequest: ttsOwner(sess), ViewerID: viewer.ViewerID, ViewerLogin: viewer.ViewerLogin}
	reply, err := rpc.Request[overlaysrpc.TtsBlocksReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.block", Body: body, Timeout: rpc.WriteTimeout})
	return reply.Viewers, err
}

func (s *Services) VoiceUnblock(ctx context.Context, sess *session.Session, viewer overlaysrpc.TtsViewerBlock) ([]overlaysrpc.TtsViewerBlock, error) {
	body := overlaysrpc.TtsBlockRequest{TtsUserRequest: ttsOwner(sess), ViewerID: viewer.ViewerID}
	reply, err := rpc.Request[overlaysrpc.TtsBlocksReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Overlays + ".tts.unblock", Body: body, Timeout: rpc.WriteTimeout})
	return reply.Viewers, err
}

func (s *Services) VoiceTestAlert(ctx context.Context, sess *session.Session) (sesamerpc.VoiceTestStatus, error) {
	body := sesamerpc.VoiceTestRequest{
		ActorID: sess.UserID, BroadcasterUserID: sess.EffectiveID(), DisplayName: cmp.Or(sess.DisplayName, sess.Login),
	}
	reply, err := rpc.Request[sesamerpc.VoiceTestReply](ctx, s.RPC, rpc.Call{Subject: sesamerpc.VoiceTestSubject, Body: body, Timeout: rpc.WriteTimeout})
	return reply.Status, err
}
