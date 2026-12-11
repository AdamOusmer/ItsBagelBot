// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	"ItsBagelBot/internal/domain/outgress"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/domain/rpc/manage"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/platform/resilience"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	spotifyKeyTimeout    = 3 * time.Second
	spotifyWriteTimeout  = 5 * time.Second
	spotifyExchangeLimit = 10 * time.Second
	spotifyPlayerTimeout = 8 * time.Second
	valkeyGuardTimeout   = 200 * time.Millisecond
	publicQueueRows      = 100
)

var (
	publicSongQueueBreaker = resilience.NewBreaker(3, 5*time.Second)
	publicQueueLineBreaker = resilience.NewBreaker(3, 5*time.Second)
)

func (s *Services) SpotifyStatus(ctx context.Context, userID twitchID) (spotifyrpc.RefreshTokenStatusReply, error) {
	return rpc.Request[spotifyrpc.RefreshTokenStatusReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".status", Body: spotifyrpc.RefreshTokenStatusRequest{UserID: userID}, Timeout: spotifyKeyTimeout})
}

func (s *Services) SpotifyAppStatus(ctx context.Context, userID twitchID) (spotifyrpc.AppStatusReply, error) {
	return rpc.Request[spotifyrpc.AppStatusReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".app.status", Body: spotifyrpc.AppStatusRequest{UserID: userID}, Timeout: spotifyKeyTimeout})
}

func (s *Services) SpotifyAppSet(ctx context.Context, request spotifyrpc.AppSetRequest) (spotifyrpc.RefreshTokenMutateReply, error) {
	return rpc.Reply[spotifyrpc.RefreshTokenMutateReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".app.set", Body: request, Timeout: spotifyWriteTimeout})
}

func (s *Services) SpotifyAppClear(ctx context.Context, userID twitchID) (spotifyrpc.RefreshTokenMutateReply, error) {
	return rpc.Reply[spotifyrpc.RefreshTokenMutateReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".app.clear", Body: spotifyrpc.AppClearRequest{UserID: userID}, Timeout: spotifyWriteTimeout})
}

func (s *Services) SpotifyClear(ctx context.Context, userID twitchID) (spotifyrpc.RefreshTokenMutateReply, error) {
	return rpc.Reply[spotifyrpc.RefreshTokenMutateReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".clear", Body: spotifyrpc.RefreshTokenClearRequest{UserID: userID}, Timeout: spotifyKeyTimeout})
}

func (s *Services) SpotifySetToken(ctx context.Context, request spotifyrpc.RefreshTokenSetRequest) error {
	_, err := rpc.Request[spotifyrpc.RefreshTokenMutateReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.SpotifyKey + ".set", Body: request, Timeout: spotifyWriteTimeout})
	return err
}

func (s *Services) SpotifyExchange(ctx context.Context, userID, code string) (gossiprpc.SpotifyExchangeReply, error) {
	request := gossiprpc.Request{ChannelID: userID, Code: code, RedirectURI: s.Config.SpotifyRedirectURI}
	return rpc.Request[gossiprpc.SpotifyExchangeReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Gossip + ".spotify.exchange", Body: request, Timeout: spotifyExchangeLimit})
}

func (s *Services) SpotifyPlayerQueue(ctx context.Context, userID string) *gossiprpc.SpotifyQueueReply {
	request := gossiprpc.Request{ChannelID: userID, Progress: true}
	reply, err := rpc.Reply[gossiprpc.SpotifyQueueReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Gossip + ".spotify.playerqueue", Body: request, Timeout: spotifyPlayerTimeout})
	if err != nil || reply.Error != "" {
		return nil
	}
	return &reply
}

func (s *Services) SpotifyNext(ctx context.Context, userID string) (gossiprpc.SpotifyPlayerReply, error) {
	return rpc.Reply[gossiprpc.SpotifyPlayerReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Gossip + ".spotify.next", Body: gossiprpc.Request{ChannelID: userID}, Timeout: spotifyPlayerTimeout})
}

func (s *Services) SongqueueRewardCall(ctx context.Context, verb string, request manage.RewardRequest) (manage.RewardReply, error) {
	return rpc.Reply[manage.RewardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.OutgressRPC + ".channelpoints." + verb, Body: request, Timeout: spotifyPlayerTimeout})
}

func (s *Services) SongqueueEnsureOptionalEventSub(ctx context.Context, broadcasterID string) error {
	body := map[string]any{"type": outgress.TypeEventSub, "broadcaster_id": broadcasterID, "payload": map[string]string{"mode": outgress.ModeEnsureOptional}}
	return s.RPC.PublishJSON(ctx, s.Config.Subjects.Outgress, body, false)
}

func (s *Services) SongqueueDoc(ctx context.Context, userID string) pkgvalkey.SongQueueDoc {
	doc, err := pkgvalkey.ReadSongQueueDoc(ctx, pkgvalkey.Primary(s.Valkey), userID)
	if err != nil {
		return pkgvalkey.SongQueueDoc{}
	}
	return doc
}

func (s *Services) PublicSongQueueDoc(ctx context.Context, userID string) (pkgvalkey.SongQueueDoc, error) {
	return resilience.Do(ctx, publicSongQueueBreaker, valkeyGuardTimeout, func(ctx context.Context) (pkgvalkey.SongQueueDoc, error) {
		return pkgvalkey.ReadSongQueueDoc(ctx, s.Valkey, userID)
	})
}

func (s *Services) PublicQueueLine(ctx context.Context, userID string) (pkgvalkey.QueueSnapshot, error) {
	return resilience.Do(ctx, publicQueueLineBreaker, valkeyGuardTimeout, func(ctx context.Context) (pkgvalkey.QueueSnapshot, error) {
		return pkgvalkey.ChannelQueue(userID).Snapshot(ctx, s.Valkey, publicQueueRows)
	})
}
