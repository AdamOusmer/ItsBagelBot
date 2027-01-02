// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"
	notificationsrpc "ItsBagelBot/internal/domain/rpc/notifications"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/resilience"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	subReadTimeout   = 2 * time.Second
	subVerifyTimeout = 8 * time.Second
	verifyReuse      = 30 * time.Second
)

var (
	recentVerify    = newRecent[*Pending[ChannelSubState]](verifyReuse)
	settingsBreaker = resilience.NewBreaker(3, 5*time.Second)
)

func (s *Services) NotificationMarkRead(ctx context.Context, userID, notificationID string) error {
	request := notificationsrpc.MarkReadRequest{UserID: userID, NotificationID: notificationID}
	if _, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Notifications + ".mark_read", Body: request, Timeout: rpc.WriteTimeout}); err != nil {
		return err
	}
	s.Fabric.Invalidate(fabric.FamilyNotifications.Key(userID))
	return nil
}

func (s *Services) NotificationMarkPeeked(ctx context.Context, userID twitchID) error {
	request := notificationsrpc.MarkPeekedRequest{UserID: userID}
	if _, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Notifications + ".mark_peeked", Body: request, Timeout: rpc.WriteTimeout}); err != nil {
		return err
	}
	s.Fabric.Invalidate(fabric.FamilyNotifications.Key(userID))
	return nil
}

func (s *Services) SetActive(ctx context.Context, userID twitchID, active bool) error {
	return s.setState(ctx, usersrpc.DashboardVerbActiveSet, userID, usersrpc.ActiveSetRequest{BroadcasterUserID: userID, Active: active})
}

func (s *Services) RetryLifecycle(ctx context.Context, userID string) error {
	request := usersrpc.StateGetRequest{BroadcasterUserID: userID}
	if _, err := rpc.Request[map[string]any](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbLifecycleRetry), Body: request, Timeout: rpc.WriteTimeout}); err != nil {
		return err
	}
	s.Fabric.Broadcast(ctx, invalidate.ScopeStatus, userID)
	return nil
}

func (s *Services) PublishEventSubReconnect(ctx context.Context, broadcasterID string) error {
	return s.publishEventSub(ctx, broadcasterID, map[string]string{"mode": outgress.ModeReconnect}, false)
}

type SubStateOptions struct{ Verify, Repair bool }

type ChannelSubState struct {
	State        kit.SubState         `json:"state"`
	Error        string               `json:"error"`
	CheckedAt    *string              `json:"checkedAt"`
	Verification *manage.Verification `json:"verification,omitempty"`
	ChatDrop     string               `json:"chatDrop"`
}

const chatDropWindow = 24 * time.Hour

func recentChatDrop(channel *manage.Channel) string {
	if channel.IsMod || time.Since(channel.ChatDroppedAt) > chatDropWindow {
		return ""
	}
	return channel.ChatDropCode
}

func subStateFromReply(reply manage.ChannelReply) ChannelSubState {
	state := ChannelSubState{State: kit.SubUnknown, Verification: reply.Verification}
	if !reply.Found || reply.Channel == nil {
		return state
	}
	state.ChatDrop = recentChatDrop(reply.Channel)
	if !reply.Channel.SubState.Known() {
		return state
	}
	checked := reply.Channel.SubCheckedAt.Format(time.RFC3339Nano)
	state.State, state.Error, state.CheckedAt = reply.Channel.SubState, reply.Channel.SubError, &checked
	return state
}

func (s *Services) ChannelSubState(ctx context.Context, broadcasterID string, opts SubStateOptions) ChannelSubState {
	timeout := subReadTimeout
	if opts.Verify {
		timeout = subVerifyTimeout
	}
	request := manage.ChannelRequest{BroadcasterID: broadcasterID, Verify: opts.Verify, Repair: opts.Repair}
	reply, err := rpc.Request[manage.ChannelReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.OutgressRPC + ".channel.get", Body: request, Timeout: timeout})
	if err != nil {
		return ChannelSubState{State: kit.SubUnknown}
	}
	return subStateFromReply(reply)
}

func (s *Services) verifiedIfUnknown(ctx context.Context, uid string, stored ChannelSubState) ChannelSubState {
	if stored.State != kit.SubUnknown {
		return stored
	}
	detached := context.WithoutCancel(ctx)
	verified := recentVerify.get(uid, func() *Pending[ChannelSubState] {
		return spawn(func() ChannelSubState {
			return s.ChannelSubState(detached, uid, SubStateOptions{Verify: true, Repair: true})
		})
	})
	return verified.wait()
}

type ConnData struct {
	Signals  kit.ConnSignals `json:"signals"`
	UI       kit.ConnUI      `json:"ui"`
	ChatDrop string          `json:"chatDrop"`
}

type connReads struct {
	grant    bool
	grantErr error
	state    usersrpc.StateGetReply
	stateErr error
	sub      ChannelSubState
}

func (s *Services) readConn(ctx context.Context, uid string) connReads {
	var r connReads
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); r.grant, r.grantErr = s.HasGrant(ctx, uid) }()
	go func() { defer wg.Done(); r.state, r.stateErr = s.StateReply(ctx, uid) }()
	go func() { defer wg.Done(); r.sub = s.ChannelSubState(ctx, uid, SubStateOptions{}) }()
	wg.Wait()
	return r
}

func (r connReads) termsAccepted() bool {
	return r.stateErr == nil && !kit.NeedsTerms(r.state.TermsVersion, r.state.Onboarded)
}

func (s *Services) OverviewConn(ctx context.Context, uid string) ConnData {
	reads := s.readConn(ctx, uid)
	sub := reads.sub
	if reads.termsAccepted() {
		sub = s.verifiedIfUnknown(ctx, uid, sub)
	}
	signals := kit.ConnSignals{Grant: kit.Tri{}, Active: kit.Tri{}, Status: "unknown", Sub: sub.State}
	if reads.grantErr == nil {
		signals.Grant = kit.Known(reads.grant)
	}
	if reads.stateErr == nil {
		signals.Active = kit.Known(reads.state.Active)
		signals.Status = string(normalizeStatus(reads.state.Status))
		signals.Lifecycle = reads.state.Lifecycle
		signals.LifecycleRevision = &reads.state.StateRevision
		signals.AccountCreatedAt = &reads.state.AccountCreatedAt
	}
	return ConnData{Signals: signals, UI: kit.ConnectionUI(signals), ChatDrop: sub.ChatDrop}
}

func (s *Services) OverviewShares(ctx context.Context, uid string) ([]bool, error) {
	grants, err := s.DelegationList(ctx, uid)
	consumed := make([]bool, len(grants))
	for i, grant := range grants {
		consumed[i] = grant.Consumed
	}
	return consumed, err
}
