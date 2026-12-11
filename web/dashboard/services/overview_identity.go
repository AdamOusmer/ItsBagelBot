// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strings"
	"time"

	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"

	"ItsBagelBot/web/dashboard/platform/loginresolver"
	"ItsBagelBot/web/dashboard/platform/rpc"
)

const accountAgeTimeout = 4 * time.Second

type ResolvedChannel struct {
	UserID      string
	Username    string
	DisplayName string
}

type TwitchIdentity struct {
	ID          string
	Login       string
	DisplayName string
}

type LookupKind string

const (
	LoginFound   LookupKind = "found"
	LoginMissing LookupKind = "missing"
	LoginFailed  LookupKind = "failed"
)

type LoginLookup struct {
	Kind    LookupKind
	Channel ResolvedChannel
}

type Identity struct {
	s      *Services
	viewer *loginresolver.Resolver[string]
	heal   *loginresolver.Resolver[ResolvedChannel]
	twitch *loginresolver.Resolver[TwitchIdentity]
}

func newIdentity(s *Services) *Identity {
	i := &Identity{s: s}
	i.viewer = loginresolver.New(loginresolver.Options[string]{Lookup: i.viewerID})
	i.heal = loginresolver.New(loginresolver.Options[ResolvedChannel]{Lookup: i.healLogin, FoundTTL: loginresolver.MissingTTL})
	i.twitch = loginresolver.New(loginresolver.Options[TwitchIdentity]{Lookup: i.twitchIdentity})
	s.Fabric.OnRename(i.evict)
	return i
}

func (s *Services) Identity() *Identity { return s.identity }

func (i *Identity) evict(_ string, logins []string) {
	i.viewer.Invalidate(logins)
	i.heal.Invalidate(logins)
	i.twitch.Invalidate(logins)
}

func (s *Services) AccountAge(ctx context.Context, request outgressrpc.AccountAgeRequest) (outgressrpc.AccountAgeReply, error) {
	return rpc.Request[outgressrpc.AccountAgeReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.OutgressRPC + ".accountage.get", Body: request, Timeout: accountAgeTimeout})
}

func (i *Identity) viewerID(ctx context.Context, login loginName) (string, bool, error) {
	reply, err := i.s.AccountAge(ctx, outgressrpc.AccountAgeRequest{TargetLogin: login})
	if err != nil || !accountResolved(reply) {
		return "", false, err
	}
	return reply.TargetID, true, nil
}

func accountResolved(reply outgressrpc.AccountAgeReply) bool {
	return accountFound(reply) && reply.TargetID != ""
}

func accountFound(reply outgressrpc.AccountAgeReply) bool {
	return reply.UserFound && reply.Error == ""
}

func (i *Identity) twitchIdentity(ctx context.Context, login loginName) (TwitchIdentity, bool, error) {
	reply, err := i.s.AccountAge(ctx, outgressrpc.AccountAgeRequest{TargetLogin: login})
	if err != nil || !accountFound(reply) {
		return TwitchIdentity{}, false, err
	}
	id := strings.TrimSpace(reply.TargetID)
	if id == "" || strings.ToLower(reply.Login) != login {
		return TwitchIdentity{}, false, nil
	}
	name := strings.TrimSpace(reply.DisplayName)
	if name == "" {
		name = login
	}
	return TwitchIdentity{ID: id, Login: login, DisplayName: name}, true, nil
}

func definitiveMiss(err error) bool {
	code := rpc.CodeOf(err)
	return code == rpc.CodeNotFound || code == rpc.CodeInvalid
}

func (i *Identity) healLogin(ctx context.Context, login loginName) (ResolvedChannel, bool, error) {
	twitch, found, err := i.twitchIdentity(ctx, login)
	if !found || err != nil {
		return ResolvedChannel{}, false, err
	}
	if _, err := i.s.SyncIdentity(ctx, twitch.ID, twitch.Login, twitch.DisplayName); err != nil {
		return ResolvedChannel{}, false, ignoreMiss(err)
	}
	return ResolvedChannel{UserID: twitch.ID, Username: twitch.Login, DisplayName: twitch.DisplayName}, true, nil
}

func ignoreMiss(err error) error {
	if definitiveMiss(err) {
		return nil
	}
	return err
}

func (i *Identity) ResolveViewer(ctx context.Context, login loginName) loginresolver.Result[string] {
	return i.viewer.Resolve(ctx, login)
}

func (i *Identity) LookupTwitchUser(ctx context.Context, login string) loginresolver.Result[TwitchIdentity] {
	return i.twitch.Resolve(ctx, login)
}

func (i *Identity) storedLogin(ctx context.Context, login string) LoginLookup {
	channel, err := i.s.ResolveLogin(ctx, login)
	switch {
	case err != nil && definitiveMiss(err):
		return LoginLookup{Kind: LoginMissing}
	case err != nil:
		return LoginLookup{Kind: LoginFailed}
	case channel.UserID == "":
		return LoginLookup{Kind: LoginMissing}
	}
	return LoginLookup{Kind: LoginFound, Channel: channel}
}

func (i *Identity) healed(ctx context.Context, login string) LoginLookup {
	healing := i.heal.Resolve(ctx, login)
	switch healing.Kind {
	case loginresolver.Found:
		return LoginLookup{Kind: LoginFound, Channel: healing.Value}
	case loginresolver.Missing:
		return LoginLookup{Kind: LoginMissing}
	}
	return LoginLookup{Kind: LoginFailed}
}

func (i *Identity) LookupLogin(ctx context.Context, login string) LoginLookup {
	stored := i.storedLogin(ctx, login)
	if stored.Kind == LoginMissing {
		return i.healed(ctx, login)
	}
	return stored
}
