// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"encoding/json"
	"strings"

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
)

type AccountStatus string

type AccountState struct {
	Locale          string        `json:"-"`
	Active          bool          `json:"active"`
	Status          AccountStatus `json:"status"`
	Onboarded       bool          `json:"onboarded"`
	TermsVersion    string        `json:"termsVersion"`
	MarketingStatus string        `json:"marketingStatus"`
	CreatorCode     *string       `json:"creatorCode"`
	Username        string        `json:"username"`
	DisplayName     string        `json:"displayName"`
	Lifecycle       any           `json:"lifecycle,omitempty"`

	MarketingReachable bool  `json:"marketingReachable"`
	SessionReplay      *bool `json:"sessionReplay"`
}

type StateReply struct {
	Alpha           bool    `json:"alpha"`
	Active          bool    `json:"active"`
	Status          string  `json:"status"`
	Onboarded       bool    `json:"onboarded"`
	TermsVersion    string  `json:"terms_version"`
	MarketingStatus string  `json:"marketing_status"`
	CreatorCode     *string `json:"creator_code"`

	MarketingReachable bool  `json:"marketing_reachable"`
	SessionReplay      *bool `json:"session_replay"`

	Username    *string `json:"username"`
	DisplayName *string `json:"display_name"`
	Lifecycle   any     `json:"lifecycle"`
	Locale      any     `json:"locale"`

	CommandsPageHidden    bool `json:"commands_page_hidden"`
	LeaderboardPageHidden bool `json:"leaderboard_page_hidden"`
	SongQueuePageHidden   bool `json:"songqueue_page_hidden"`

	StateRevision             *int64  `json:"state_revision"`
	AccountCreatedAt          *int64  `json:"account_created_at"`
	ExpiresAt                 *string `json:"expires_at"`
	Source                    string  `json:"source"`
	SubscriptionRef           *string `json:"subscription_ref"`
	SubscriptionCancelPending bool    `json:"subscription_cancel_pending"`
	SubscriptionPaymentFailed bool    `json:"subscription_payment_failed"`
}

func normalizeStatus(raw string) AccountStatus {
	switch status := strings.ToLower(raw); status {
	case "paid", "vip":
		return AccountStatus(status)
	}
	return "free"
}

func trimmed(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func (r StateReply) LifecycleState() *lifecycle.State {
	if r.Lifecycle == nil {
		return nil
	}
	raw, err := json.Marshal(r.Lifecycle)
	if err != nil {
		return nil
	}
	var state lifecycle.State
	if json.Unmarshal(raw, &state) != nil {
		return nil
	}
	return &state
}

func (r StateReply) Account() AccountState {
	var code *string
	if r.CreatorCode != nil && strings.TrimSpace(*r.CreatorCode) != "" {
		code = r.CreatorCode
	}
	marketing := r.MarketingStatus
	if marketing == "" {
		marketing = "none"
	}
	locale, _ := r.Locale.(string)
	return AccountState{
		Locale: locale,
		Active: r.Active, Status: normalizeStatus(r.Status), Onboarded: r.Onboarded,
		TermsVersion: r.TermsVersion, MarketingStatus: marketing, CreatorCode: code,
		Username: trimmed(r.Username), DisplayName: trimmed(r.DisplayName), Lifecycle: r.Lifecycle,
		MarketingReachable: r.MarketingReachable, SessionReplay: r.SessionReplay,
	}
}

func (s *Services) stateSubject(verb string) string { return s.Config.Subjects.Dashboard + "." + verb }

func (s *Services) fetchState(ctx context.Context, userID twitchID) (StateReply, error) {
	return rpc.Request[StateReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("state_get"), Body: usersrpc.StateGetRequest{BroadcasterUserID: userID}, Timeout: rpc.ReadTimeout})
}

func (s *Services) StateReply(ctx context.Context, userID twitchID) (StateReply, error) {
	return fabric.ReadKey(ctx, s.Fabric, "state:"+userID, fabric.PolicyEntity, func(ctx context.Context) (StateReply, error) {
		return s.fetchState(ctx, userID)
	})
}

func (s *Services) AccountState(ctx context.Context, userID twitchID) (AccountState, error) {
	reply, err := s.StateReply(ctx, userID)
	return reply.Account(), err
}

func (s *Services) accountUsername(ctx context.Context, userID twitchID) (string, error) {
	account, err := s.AccountState(ctx, userID)
	return account.Username, err
}

func (s *Services) FreshAccountState(ctx context.Context, userID twitchID) (AccountState, error) {
	reply, err := s.fetchState(ctx, userID)
	return reply.Account(), err
}

func (s *Services) UserLocale(ctx context.Context, userID twitchID) (string, error) {
	reply, err := s.StateReply(ctx, userID)
	if locale, ok := reply.Locale.(string); ok && locale != "" {
		return locale, err
	}
	return string(kit.DefaultLocale), err
}

func (s *Services) setState(ctx context.Context, verb string, userID twitchID, request any) error {
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(verb), Body: request, Timeout: rpc.WriteTimeout})
	if err == nil {
		s.Fabric.Invalidate("state:" + userID)
	}
	return err
}

func (s *Services) SetLocale(ctx context.Context, userID, locale string) error {
	return s.setState(ctx, "locale_set", userID, usersrpc.LocaleSetRequest{BroadcasterUserID: userID, Locale: locale})
}

func (s *Services) IsBanned(ctx context.Context, userID twitchID) bool {
	banned, err := fabric.ReadKey(ctx, s.Fabric, "ban:"+userID, fabric.PolicySecurity, func(ctx context.Context) (bool, error) {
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
	return fabric.ReadKey(ctx, s.Fabric, "grant:"+userID, fabric.PolicyEntity, func(ctx context.Context) (bool, error) {
		reply, err := rpc.Request[struct {
			HasGrant bool `json:"has_grant"`
		}](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("grant_has"), Body: usersrpc.GrantHasRequest{BroadcasterUserID: userID}, Timeout: rpc.ReadTimeout})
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
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("grant_save"), Body: body, Timeout: rpc.WriteTimeout})
	if err == nil {
		s.Fabric.Invalidate("grant:"+userID, "state:"+userID)
	}
	return err
}

type IdentitySync struct {
	Renamed       bool
	PriorUsername string
}

func (s *Services) SyncIdentity(ctx context.Context, userID, username, displayName string) (IdentitySync, error) {
	reply, err := rpc.Request[usersrpc.IdentitySyncReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("identity_sync"), Body: usersrpc.IdentitySyncRequest{UserID: userID, Username: username, DisplayName: displayName}, Timeout: rpc.ReadTimeout})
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
	_, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("upsert_user"), Body: body, Timeout: rpc.WriteTimeout})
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
	go func() { _, _ = rpc.Request[map[string]any](context.WithoutCancel(ctx), s.RPC, call) }()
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
	payload, err := codec.Marshal(map[string]string{"broadcaster_id": broadcasterID, "message": i18n.T(reply.Account().Locale, i18n.KeyBotTestChat)})
	if err != nil {
		return err
	}
	body := outgress.Message{Type: outgress.TypeChat, BroadcasterID: broadcasterID, Payload: payload}
	if state := reply.LifecycleState(); state != nil {
		body.AdmissionGeneration = state.AdmissionGeneration
	}
	return s.RPC.PublishJSON(ctx, s.Config.Subjects.Outgress, body, true)
}

func (s *Services) SetOnboarded(ctx context.Context, userID string, onboarded bool) error {
	return s.setState(ctx, "onboarded_set", userID, usersrpc.OnboardedSetRequest{BroadcasterUserID: userID, Onboarded: onboarded})
}
