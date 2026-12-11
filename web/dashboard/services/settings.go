// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strings"

	"ItsBagelBot/internal/domain/consent"
	fetchkeyrpc "ItsBagelBot/internal/domain/rpc/fetchkey"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
)

type okReply struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

func (r okReply) refusal(fallback string) error {
	if r.OK {
		return nil
	}
	if r.Error != "" {
		return &rpc.Error{Message: r.Error}
	}
	return &rpc.Error{Message: fallback}
}

type Owner struct {
	ID    string
	Login string
}

type DelegationGrant struct {
	Token         string   `json:"token"`
	Sections      []string `json:"sections"`
	DelegateLogin string   `json:"delegate_login"`
	Consumed      bool     `json:"consumed"`
}

type GrantRef struct {
	OwnerID string
	Token   string
}

func (s *Services) delegationSubject(verb string) string {
	return s.Config.Subjects.Delegation + "." + verb
}

func (s *Services) DelegationCreate(ctx context.Context, owner Owner, sections []string) (string, error) {
	body := usersrpc.CreateDelegationRequest{OwnerUserID: owner.ID, OwnerLogin: owner.Login, Sections: sections}
	reply, err := rpc.Request[struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}](ctx, s.RPC, rpc.Call{Subject: s.delegationSubject("create"), Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return "", err
	}
	if reply.Token == "" {
		return "", okReply{Error: reply.Error}.refusal("create failed")
	}
	s.Fabric.Invalidate("delegations:" + owner.ID)
	return reply.Token, nil
}

func (s *Services) DelegationList(ctx context.Context, ownerID string) ([]DelegationGrant, error) {
	return fabric.ReadKey(ctx, s.Fabric, "delegations:"+ownerID+":given", fabric.PolicyEntity, func(ctx context.Context) ([]DelegationGrant, error) {
		reply, err := rpc.Request[struct {
			Grants []DelegationGrant `json:"grants"`
		}](ctx, s.RPC, rpc.Call{Subject: s.delegationSubject("list"), Body: usersrpc.OwnerRequest{OwnerUserID: ownerID}, Timeout: rpc.ReadTimeout})
		return emptyIfNil(reply.Grants), err
	})
}

type grantChangeReply struct {
	okReply
	DelegateUserID string `json:"delegate_user_id"`
}

func (s *Services) changeGrant(ctx context.Context, verb string, grant GrantRef, body any) error {
	reply, err := rpc.Request[grantChangeReply](ctx, s.RPC, rpc.Call{Subject: s.delegationSubject(verb), Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return err
	}
	if err := reply.refusal(verb + " failed"); err != nil {
		return err
	}
	s.Fabric.Invalidate("delegation-token:"+grant.Token, "delegations:"+grant.OwnerID)
	if reply.DelegateUserID != "" {
		s.Fabric.Invalidate("delegations:" + reply.DelegateUserID)
	}
	return nil
}

func (s *Services) DelegationUpdate(ctx context.Context, grant GrantRef, sections []string) error {
	body := usersrpc.UpdateDelegationRequest{OwnerUserID: grant.OwnerID, Token: grant.Token, Sections: sections}
	return s.changeGrant(ctx, "update", grant, body)
}

func (s *Services) DelegationRevoke(ctx context.Context, grant GrantRef) error {
	body := usersrpc.RevokeDelegationRequest{OwnerUserID: grant.OwnerID, Token: grant.Token}
	return s.changeGrant(ctx, "revoke", grant, body)
}

func (s *Services) DelegationOptOut(ctx context.Context, delegateID, ownerID string) error {
	body := usersrpc.OptOutDelegationRequest{OwnerUserID: ownerID, DelegateUserID: delegateID}
	reply, err := rpc.Request[okReply](ctx, s.RPC, rpc.Call{Subject: s.delegationSubject("opt_out"), Body: body, Timeout: rpc.WriteTimeout})
	if err != nil {
		return err
	}
	if err := reply.refusal("opt out failed"); err != nil {
		return err
	}
	s.Fabric.Invalidate("delegations:"+delegateID, "delegations:"+ownerID)
	return nil
}

type LinkChange struct {
	Token  string
	Source consent.Source
}

func (s *Services) SetMarketingLink(ctx context.Context, change LinkChange) error {
	body := usersrpc.MarketingTokenSetRequest{Token: change.Token, Status: consent.Withdrawn, Source: change.Source}
	reply, err := rpc.Request[usersrpc.MarketingTokenSetReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("marketing_token_set"), Body: body, Timeout: rpc.WriteTimeout})
	return okReply{OK: reply.OK}.refusalOr(err, "Marketing write refused")
}

func (r okReply) refusalOr(err error, fallback string) error {
	if err != nil {
		return err
	}
	if r.OK {
		return nil
	}
	return &rpc.Error{Message: fallback}
}

func (s *Services) SuppressAddress(ctx context.Context, email string, reason consent.SuppressionReason) error {
	reply, err := rpc.Request[usersrpc.MarketingSuppressReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.UsersMarketing + ".suppress", Body: usersrpc.MarketingSuppressRequest{Email: email, Reason: reason}, Timeout: rpc.WriteTimeout})
	return okReply{OK: reply.OK}.refusalOr(err, "Marketing write refused")
}

func (s *Services) RecordDelivery(ctx context.Context, resendID string, event consent.SendStatus) error {
	reply, err := rpc.Request[usersrpc.MarketingDeliveryReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.UsersMarketing + ".delivery", Body: usersrpc.MarketingDeliveryRequest{ResendID: resendID, Event: event}, Timeout: rpc.WriteTimeout})
	return okReply{OK: reply.OK}.refusalOr(err, "Marketing write refused")
}

type MarketingChoice struct {
	Status consent.MarketingStatus
	Source consent.Source
	Locale string
}

func dashboardOwner(sess *session.Session) usersrpc.DashboardOwner {
	owner := sess.UserID
	if sess.DelegateOf != "" {
		owner = sess.DelegateOf
	}
	return usersrpc.DashboardOwner{BroadcasterUserID: owner, ActorID: sess.UserID, DelegateOf: sess.DelegateOf, ImpersonatorID: sess.ImpersonatorID}
}

func (s *Services) SetSessionReplay(ctx context.Context, sess *session.Session, on bool) error {
	body := usersrpc.SessionReplaySetRequest{DashboardOwner: dashboardOwner(sess), SessionReplay: on}
	reply, err := rpc.Request[usersrpc.ConsentWriteReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("session_replay_set"), Body: body, Timeout: rpc.WriteTimeout})
	if err = (okReply{OK: reply.OK}).refusalOr(err, "Consent write failed"); err != nil {
		return err
	}
	s.Fabric.Invalidate("state:" + sess.UserID)
	return nil
}

func (s *Services) SetMarketing(ctx context.Context, sess *session.Session, choice MarketingChoice) error {
	source := choice.Source
	if source == "" {
		source = consent.Settings
	}
	body := usersrpc.MarketingSetRequest{DashboardOwner: dashboardOwner(sess), Status: choice.Status, Source: source, Locale: choice.Locale}
	reply, err := rpc.Request[usersrpc.ConsentWriteReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("marketing_set"), Body: body, Timeout: rpc.WriteTimeout})
	if err = (okReply{OK: reply.OK}).refusalOr(err, "Consent write failed"); err != nil {
		return err
	}
	s.Fabric.Invalidate("state:" + sess.UserID)
	return nil
}

func (s *Services) DeleteSelf(ctx context.Context, userID twitchID) error {
	reply, err := rpc.Request[okReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("delete_self"), Body: usersrpc.DeleteSelfRequest{UserID: userID}, Timeout: rpc.WriteTimeout})
	if err != nil {
		return err
	}
	if err := reply.refusal("delete failed"); err != nil {
		return err
	}
	s.Fabric.InvalidateUser(userID)
	return nil
}

func (s *Services) ResolveLogin(ctx context.Context, login string) (ResolvedChannel, error) {
	return fabric.ReadKey(ctx, s.Fabric, "login:"+login, fabric.PolicyEntity, func(ctx context.Context) (ResolvedChannel, error) {
		reply, err := rpc.Request[struct {
			usersrpc.LoginResolveReply
			DisplayName string `json:"display_name"`
		}](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("login_resolve"), Body: usersrpc.LoginResolveRequest{Login: login}, Timeout: rpc.ReadTimeout})
		return ResolvedChannel{UserID: strings.TrimSpace(reply.UserID), Username: strings.TrimSpace(reply.Username), DisplayName: strings.TrimSpace(reply.DisplayName)}, err
	})
}

type Page string

const (
	PageCommands    Page = "commands"
	PageLeaderboard Page = "leaderboard"
	PageSongQueue   Page = "songqueue"
)

var PublicPages = []Page{PageCommands, PageLeaderboard, PageSongQueue}

type PageFlags struct {
	Commands    bool `json:"commands"`
	Leaderboard bool `json:"leaderboard"`
	SongQueue   bool `json:"songqueue"`
}

func (f PageFlags) On(page Page) bool {
	switch page {
	case PageCommands:
		return f.Commands
	case PageLeaderboard:
		return f.Leaderboard
	}
	return f.SongQueue
}

func (s *Services) PageToggles(ctx context.Context, userID string) (PageFlags, error) {
	reply, err := s.StateReply(ctx, userID)
	return PageFlags{Commands: !reply.CommandsPageHidden, Leaderboard: !reply.LeaderboardPageHidden, SongQueue: !reply.SongQueuePageHidden}, err
}

func pageRequest(page Page, userID string, hidden bool) any {
	switch page {
	case PageCommands:
		return usersrpc.CommandsPageSetRequest{BroadcasterUserID: userID, Hidden: hidden}
	case PageLeaderboard:
		return usersrpc.LeaderboardPageSetRequest{BroadcasterUserID: userID, Hidden: hidden}
	}
	return usersrpc.SongQueuePageSetRequest{BroadcasterUserID: userID, Hidden: hidden}
}

func (s *Services) SetPageHidden(ctx context.Context, page Page, userID string, hidden bool) error {
	return s.setState(ctx, string(page)+"_page_set", userID, pageRequest(page, userID, hidden))
}

type FetchKeyList struct {
	Fetches []fetchkeyrpc.FetchView `json:"fetches"`
	Keys    []fetchkeyrpc.KeyView   `json:"keys"`
}

func (s *Services) FetchKeyList(ctx context.Context, userID string) (FetchKeyList, error) {
	list, err := s.FetchList(ctx, userID, false)
	return FetchKeyList{Fetches: list.Defs, Keys: list.Keys}, err
}
