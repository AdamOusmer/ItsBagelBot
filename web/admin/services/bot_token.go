// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/rpc"
)

func (s *Services) BotTokenSet(ctx context.Context, tokens oauth.Tokens) error {
	botID := s.Config.Bot.UserID
	_, err := rpc.Request[usersrpc.AdminReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.User + ".bot_token_set",
		Body: usersrpc.AdminRequest{
			ActorID:      botID,
			UserID:       botID,
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},
		Timeout: rpc.WriteTimeout,
	})
	if err != nil {
		return err
	}
	s.Fabric.Invalidate(familyToken.Key(botID))
	return nil
}
