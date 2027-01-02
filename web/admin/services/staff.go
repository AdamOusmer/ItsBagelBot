// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/internal/domain/invalidate"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

type StaffTarget struct {
	UserID      string
	Login       string
	DisplayName string
	Role        adminauth.Role
	Restore     bool
}

type Roster struct {
	Staff    []usersrpc.AdminAcctView `json:"staff"`
	Degraded bool                     `json:"degraded"`
}

var staffKey = fabric.Key[[]usersrpc.AdminAcctView]{Prefix: string(familyStaff), Policy: fabric.PolicyAdminPage}

func (s *Services) staffRoster(ctx context.Context) ([]usersrpc.AdminAcctView, error) {
	return fabric.Read(ctx, s.Fabric, staffKey, "list", func(ctx context.Context) ([]usersrpc.AdminAcctView, error) {
		reply, err := s.authCall(ctx, "list", usersrpc.AuthRequest{}, rpc.ReadTimeout)
		return orEmpty(reply.Admins), err
	})
}

func (s *Services) LoadRoster(ctx context.Context) Roster {
	staff, err := s.staffRoster(ctx)
	if err != nil {
		return Roster{Staff: []usersrpc.AdminAcctView{}, Degraded: true}
	}
	return Roster{Staff: staff}
}

func (s *Services) authCall(ctx context.Context, verb string, req usersrpc.AuthRequest, timeout time.Duration) (usersrpc.AuthReply, error) {
	return rpc.Request[usersrpc.AuthReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.Auth + "." + verb,
		Body:    req,
		Timeout: timeout,
	})
}

func (s *Services) staffChanged(ctx context.Context, userID string, reply usersrpc.AuthReply) []usersrpc.AdminAcctView {
	s.Fabric.Broadcast(ctx, invalidate.ScopeStaff, userID)
	return orEmpty(reply.Admins)
}

func (s *Services) StaffUpsert(ctx context.Context, actorID string, target StaffTarget) ([]usersrpc.AdminAcctView, error) {
	reply, err := s.authCall(ctx, "upsert", usersrpc.AuthRequest{
		ActorID:     actorID,
		UserID:      target.UserID,
		Login:       target.Login,
		DisplayName: target.DisplayName,
		Role:        string(target.Role),
		Restore:     target.Restore,
	}, rpc.WriteTimeout)
	if err != nil {
		return nil, err
	}
	return s.staffChanged(ctx, target.UserID, reply), nil
}

func (s *Services) StaffRemove(ctx context.Context, ref UserRef) ([]usersrpc.AdminAcctView, error) {
	reply, err := s.authCall(ctx, "remove", usersrpc.AuthRequest{ActorID: ref.ActorID, UserID: ref.UserID}, rpc.WriteTimeout)
	if err != nil {
		return nil, err
	}
	return s.staffChanged(ctx, ref.UserID, reply), nil
}
