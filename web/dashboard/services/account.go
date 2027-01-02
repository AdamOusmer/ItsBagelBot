// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strings"

	"ItsBagelBot/internal/domain/account"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/domain/outgress"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"

	"go.uber.org/zap"
)

type AccountState struct {
	Locale          string           `json:"-"`
	Active          bool             `json:"active"`
	Status          account.Status   `json:"status"`
	Onboarded       bool             `json:"onboarded"`
	TermsVersion    string           `json:"termsVersion"`
	MarketingStatus string           `json:"marketingStatus"`
	CreatorCode     *string          `json:"creatorCode"`
	Username        string           `json:"username"`
	DisplayName     string           `json:"displayName"`
	Lifecycle       *lifecycle.State `json:"lifecycle,omitempty"`

	MarketingReachable bool  `json:"marketingReachable"`
	SessionReplay      *bool `json:"sessionReplay"`
}

func normalizeStatus(raw string) account.Status {
	if status, ok := account.ParseStatus(strings.ToLower(raw)); ok {
		return status
	}
	return account.Free
}

func accountOf(reply usersrpc.StateGetReply) AccountState {
	var code *string
	if reply.CreatorCode != nil && strings.TrimSpace(*reply.CreatorCode) != "" {
		code = reply.CreatorCode
	}
	marketing := string(reply.MarketingStatus)
	if marketing == "" {
		marketing = "none"
	}
	return AccountState{
		Locale: reply.Locale,
		Active: reply.Active, Status: normalizeStatus(reply.Status), Onboarded: reply.Onboarded,
		TermsVersion: reply.TermsVersion, MarketingStatus: marketing, CreatorCode: code,
		Username: strings.TrimSpace(reply.Username), DisplayName: strings.TrimSpace(reply.DisplayName), Lifecycle: reply.Lifecycle,
		MarketingReachable: reply.MarketingReachable, SessionReplay: reply.SessionReplay,
	}
}

func (s *Services) stateSubject(verb string) string { return s.Config.Subjects.Dashboard + "." + verb }

func (s *Services) fetchState(ctx context.Context, userID twitchID) (usersrpc.StateGetReply, error) {
	return rpc.Request[usersrpc.StateGetReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbStateGet), Body: usersrpc.StateGetRequest{BroadcasterUserID: userID}, Timeout: rpc.ReadTimeout})
}

func (s *Services) StateReply(ctx context.Context, userID twitchID) (usersrpc.StateGetReply, error) {
	return fabric.ReadKey(ctx, s.Fabric, fabric.FamilyState.Key(userID), fabric.PolicyEntity, func(ctx context.Context) (usersrpc.StateGetReply, error) {
		return s.fetchState(ctx, userID)
	})
}

func (s *Services) AccountState(ctx context.Context, userID twitchID) (AccountState, error) {
	reply, err := s.StateReply(ctx, userID)
	return accountOf(reply), err
}

func (s *Services) accountUsername(ctx context.Context, userID twitchID) (string, error) {
	account, err := s.AccountState(ctx, userID)
	return account.Username, err
}

func (s *Services) FreshAccountState(ctx context.Context, userID twitchID) (AccountState, error) {
	reply, err := s.fetchState(ctx, userID)
	return accountOf(reply), err
}

func (s *Services) UserLocale(ctx context.Context, userID twitchID) (string, error) {
	reply, err := s.StateReply(ctx, userID)
	if reply.Locale != "" {
		return reply.Locale, err
	}
	return string(kit.DefaultLocale), err
}

func (s *Services) setState(ctx context.Context, verb string, userID twitchID, request any) error {
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(verb), Body: request, Timeout: rpc.WriteTimeout})
	if err == nil {
		s.Fabric.Invalidate(fabric.FamilyState.Key(userID))
	}
	return err
}

func (s *Services) SetLocale(ctx context.Context, userID, locale string) error {
	return s.setState(ctx, usersrpc.DashboardVerbLocaleSet, userID, usersrpc.LocaleSetRequest{BroadcasterUserID: userID, Locale: locale})
}

func (s *Services) IsBanned(ctx context.Context, userID twitchID) bool {
	banned, err := fabric.ReadKey(ctx, s.Fabric, fabric.FamilyBan.Key(userID), fabric.PolicySecurity, func(ctx context.Context) (bool, error) {
		user, err := s.projectedUser(ctx, userID)
		if err == nil && user.Known {
			return user.Banned, nil
		}
		reply, err := rpc.Request[projectorrpc.StatusReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Broadcaster, Body: projectorrpc.StatusRequest{BroadcasterID: userID}, Timeout: rpc.ReadTimeout})
		return reply.Banned, err
	})
	return err == nil && banned
}

func (s *Services) HasGrant(ctx context.Context, userID twitchID) (bool, error) {
	return fabric.ReadKey(ctx, s.Fabric, fabric.FamilyGrant.Key(userID), fabric.PolicyEntity, func(ctx context.Context) (bool, error) {
		reply, err := rpc.Request[struct {
			HasGrant bool `json:"has_grant"`
		}](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbGrantHas), Body: usersrpc.GrantHasRequest{BroadcasterUserID: userID}, Timeout: rpc.ReadTimeout})
		return reply.HasGrant, err
	})
}

type Grant struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	Scopes       []string `json:"scopes"`
}

func (s *Services) SaveGrant(ctx context.Context, userID twitchID, grant Grant) error {
	body := usersrpc.GrantSaveRequest{BroadcasterUserID: userID, AccessToken: grant.AccessToken, RefreshToken: grant.RefreshToken, Scopes: grant.Scopes}
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbGrantSave), Body: body, Timeout: rpc.WriteTimeout})
	if err == nil {
		s.Fabric.Invalidate(fabric.FamilyGrant.Key(userID), fabric.FamilyState.Key(userID))
	}
	return err
}

type IdentitySync struct {
	Renamed       bool
	PriorUsername string
}

func (s *Services) SyncIdentity(ctx context.Context, userID, username, displayName string) (IdentitySync, error) {
	reply, err := rpc.Request[usersrpc.IdentitySyncReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbIdentitySync), Body: usersrpc.IdentitySyncRequest{UserID: userID, Username: username, DisplayName: displayName}, Timeout: rpc.ReadTimeout})
	if err != nil {
		return IdentitySync{}, err
	}
	prior := strings.ToLower(strings.TrimSpace(reply.PriorUsername))
	if reply.Renamed {
		s.Fabric.EvictRenamed(userID, []string{username, prior})
	}
	return IdentitySync{Renamed: reply.Renamed, PriorUsername: prior}, nil
}

type UserProfile struct {
	UserID      string
	Username    string
	DisplayName string
	Email       string
}

func (s *Services) UpsertUser(ctx context.Context, profile UserProfile) error {
	body := usersrpc.UpsertUserRequest{UserID: profile.UserID, Username: profile.Username, DisplayName: profile.DisplayName, Email: profile.Email}
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbUpsertUser), Body: body, Timeout: rpc.WriteTimeout})
	return err
}

func (s *Services) AuditImpersonation(ctx context.Context, sess *session.Session, action, detail string) {
	if sess == nil || sess.ImpersonatorID == "" {
		return
	}
	body := usersrpc.AuthRequest{
		ActorID: sess.ImpersonatorID, ActorLogin: sess.ImpersonatorLogin, Action: "dashboard:" + action,
		Target: sess.UserID, Detail: detail, OK: true,
	}
	call := rpc.Call{Subject: s.Config.Subjects.Audit + ".append", Body: body, Timeout: rpc.WriteTimeout}
	go func() {
		if _, err := rpc.Request[map[string]any](context.WithoutCancel(ctx), s.RPC, call); err != nil {
			s.Log.Error("view-as audit append failed", zap.String("actor_id", body.ActorID), zap.String("target_id", body.Target), zap.Error(err))
		}
	}()
}

func (s *Services) publishEventSub(ctx context.Context, broadcasterID string, job any, flush bool) error {
	payload, err := codec.Marshal(job)
	if err != nil {
		return err
	}
	body := outgress.Message{Type: outgress.TypeEventSub, BroadcasterID: broadcasterID, Payload: payload}
	return s.RPC.PublishJSON(ctx, s.Config.Subjects.Outgress, body, flush)
}

func (s *Services) PublishEventSub(ctx context.Context, broadcasterID string, enabled, flush bool) error {
	return s.publishEventSub(ctx, broadcasterID, outgress.EventSubJob{Enabled: enabled}, flush)
}

func (s *Services) SendTestChat(ctx context.Context, broadcasterID string) error {
	reply, err := s.fetchState(ctx, broadcasterID)
	if err != nil {
		return err
	}
	payload, err := codec.Marshal(map[string]string{"broadcaster_id": broadcasterID, "message": i18n.T(accountOf(reply).Locale, i18n.KeyBotTestChat)})
	if err != nil {
		return err
	}
	body := outgress.Message{Type: outgress.TypeChat, BroadcasterID: broadcasterID, Payload: payload}
	if state := reply.Lifecycle; state != nil {
		body.AdmissionGeneration = state.AdmissionGeneration
	}
	return s.RPC.PublishJSON(ctx, s.Config.Subjects.Outgress, body, true)
}

func (s *Services) SetOnboarded(ctx context.Context, userID string, onboarded bool) error {
	return s.setState(ctx, usersrpc.DashboardVerbOnboardedSet, userID, usersrpc.OnboardedSetRequest{BroadcasterUserID: userID, Onboarded: onboarded})
}
