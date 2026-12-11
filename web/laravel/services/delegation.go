// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	"ItsBagelBot/internal/domain/consent"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/platform/fabric"
	"ItsBagelBot/web/laravel/platform/rpc"
	"ItsBagelBot/web/laravel/platform/session"
)

type DelegationToken struct {
	OwnerUserID string
	OwnerLogin  string
	Sections    []string
	Consumed    bool
}

type AccessGrant struct {
	OwnerUserID string   `json:"owner_user_id"`
	OwnerLogin  string   `json:"owner_login"`
	Sections    []string `json:"sections"`
}

func (s *Services) DelegationGet(ctx context.Context, token string) (*DelegationToken, error) {
	return fabric.ReadKey(ctx, s.Fabric, "delegation-token:"+token, fabric.PolicyEntity, func(ctx context.Context) (*DelegationToken, error) {
		reply, err := rpc.Request[struct {
			OwnerUserID string   `json:"owner_user_id"`
			OwnerLogin  string   `json:"owner_login"`
			Sections    []string `json:"sections"`
			Consumed    bool     `json:"consumed"`
		}](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Delegation + ".get", Body: usersrpc.TokenRequest{Token: token}, Timeout: rpc.ReadTimeout})
		if err != nil || reply.OwnerUserID == "" {
			return nil, err
		}
		return &DelegationToken{OwnerUserID: reply.OwnerUserID, OwnerLogin: reply.OwnerLogin, Sections: reply.Sections, Consumed: reply.Consumed}, nil
	})
}

type ConsumeReply struct {
	OK          bool     `json:"ok"`
	OwnerUserID string   `json:"owner_user_id"`
	OwnerLogin  string   `json:"owner_login"`
	Sections    []string `json:"sections"`
	Error       string   `json:"error"`
}

func (s *Services) DelegationConsume(ctx context.Context, token, delegateID, delegateLogin string) (ConsumeReply, error) {
	body := usersrpc.ConsumeDelegationRequest{Token: token, DelegateUserID: delegateID, DelegateLogin: delegateLogin}
	reply, err := rpc.Request[ConsumeReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Delegation + ".consume", Body: body, Timeout: rpc.WriteTimeout})
	s.Fabric.Invalidate("delegation-token:"+token, "delegations:"+delegateID)
	if reply.OwnerUserID != "" {
		s.Fabric.Invalidate("delegations:" + reply.OwnerUserID)
	}
	return reply, err
}

func (s *Services) DelegationAccess(ctx context.Context, delegateID string) ([]AccessGrant, error) {
	return fabric.ReadKey(ctx, s.Fabric, "delegations:"+delegateID+":access", fabric.PolicyEntity, func(ctx context.Context) ([]AccessGrant, error) {
		reply, err := rpc.Request[struct {
			Grants []AccessGrant `json:"grants"`
		}](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Delegation + ".access", Body: usersrpc.AccessRequest{DelegateUserID: delegateID}, Timeout: rpc.ReadTimeout})
		return emptyIfNil(reply.Grants), err
	})
}

func (s *Services) FindGrant(ctx context.Context, delegateID, ownerID string) (*AccessGrant, error) {
	grants, err := s.DelegationAccess(ctx, delegateID)
	for i := range grants {
		if grants[i].OwnerUserID == ownerID {
			return &grants[i], err
		}
	}
	return nil, err
}

type TermsChoice struct {
	Source    string
	Marketing bool
	Locale    kit.Locale
	RequestID string
}

func (s *Services) SetTermsConsent(ctx context.Context, sess *session.Session, choice TermsChoice) (marketingSkipped string, err error) {
	body := usersrpc.ConsentSetRequest{
		DashboardOwner: usersrpc.DashboardOwner{BroadcasterUserID: sess.UserID, ActorID: sess.UserID, ImpersonatorID: sess.ImpersonatorID},
		TermsVersion:   kit.TermsVersion, Marketing: choice.Marketing, Source: consent.Source(choice.Source),
		Locale: string(choice.Locale), RequestID: choice.RequestID,
	}
	reply, err := rpc.Request[usersrpc.ConsentWriteReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject("consent_set"), Body: body, Timeout: rpc.WriteTimeout})
	if err == nil && !reply.OK {
		err = &rpc.Error{Message: "Consent write failed"}
	}
	if err == nil {
		s.Fabric.Invalidate("state:" + sess.UserID)
	}
	return string(reply.MarketingSkipped), err
}
