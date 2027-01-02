// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	"ItsBagelBot/internal/domain/invalidate"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

type Identity struct {
	UserID, Login, DisplayName string
}

type AuditLine struct {
	Action, Target, Detail string
	OK                     bool
	Error                  string
}

var authKey = fabric.Key[usersrpc.AuthReply]{Prefix: string(familyAuth), Policy: fabric.PolicyAdminRead}

func (s *Services) AdminCheck(ctx context.Context, who Identity) (usersrpc.AuthReply, error) {
	return fabric.Read(ctx, s.Fabric, authKey, who.UserID, func(ctx context.Context) (usersrpc.AuthReply, error) {
		return rpc.Request[usersrpc.AuthReply](ctx, s.RPC, rpc.Call{
			Subject: s.Config.Subjects.Auth + ".check",
			Body:    usersrpc.AuthRequest{UserID: who.UserID, Login: who.Login, DisplayName: who.DisplayName},
			Timeout: rpc.ReadTimeout,
		})
	})
}

func (s *Services) AuditAppend(ctx context.Context, actor Identity, line AuditLine) error {
	err := s.Staff.AppendAudit(ctx, usersrpc.AuthRequest{
		ActorID:    actor.UserID,
		ActorLogin: actor.Login,
		Action:     line.Action,
		Target:     line.Target,
		Detail:     line.Detail,
		OK:         line.OK,
		Err:        line.Error,
	})
	if err != nil {
		return err
	}
	s.Fabric.Broadcast(ctx, invalidate.ScopeAudit, actor.UserID)
	return nil
}
