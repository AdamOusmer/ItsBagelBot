// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"

	"ItsBagelBot/internal/domain/consent"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"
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
	return fabric.ReadKey(ctx, s.Fabric, fabric.FamilyDelegationToken.Key(token), fabric.PolicyEntity, func(ctx context.Context) (*DelegationToken, error) {
		reply, err := rpc.Request[struct {
			OwnerUserID string   `json:"owner_user_id"`
			OwnerLogin  string   `json:"owner_login"`
			Sections    []string `json:"sections"`
			Consumed    bool     `json:"consumed"`
		}](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Delegation + ".get", Body: usersrpc.TokenRequest{Token: token}, Timeout: rpc.ReadTimeout})
		if rpc.CodeOf(err) == rpc.CodeNotFound {
			return nil, nil
		}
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
	s.Fabric.Invalidate(fabric.FamilyDelegationToken.Key(token), fabric.FamilyDelegations.Key(delegateID))
	if reply.OwnerUserID != "" {
		s.Fabric.Invalidate(fabric.FamilyDelegations.Key(reply.OwnerUserID))
	}
	return reply, err
}

func (s *Services) DelegationAccess(ctx context.Context, delegateID string) ([]AccessGrant, error) {
	return fabric.ReadKey(ctx, s.Fabric, fabric.FamilyDelegations.Key(delegateID+":access"), fabric.PolicyEntity, func(ctx context.Context) ([]AccessGrant, error) {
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
			grant := grants[i]
			grant.Sections = slices.Clone(grant.Sections)
			return &grant, err
		}
	}
	return nil, err
}

type TermsChoice struct {
	Source    string
	Locale    kit.Locale
	RequestID string
}

func (s *Services) SetTermsConsent(ctx context.Context, sess *session.Session, choice TermsChoice) error {
	body := usersrpc.ConsentSetRequest{
		DashboardOwner: usersrpc.DashboardOwner{BroadcasterUserID: sess.UserID, ActorID: sess.UserID, ImpersonatorID: sess.ImpersonatorID},
		TermsVersion:   kit.TermsVersion, Source: consent.Source(choice.Source),
		Locale: string(choice.Locale), RequestID: choice.RequestID,
	}
	reply, err := rpc.Request[usersrpc.ConsentWriteReply](ctx, s.RPC, rpc.Call{Subject: s.stateSubject(usersrpc.DashboardVerbConsentSet), Body: body, Timeout: rpc.WriteTimeout})
	if err == nil && !reply.OK {
		err = &rpc.Error{Message: "Consent write failed"}
	}
	if err == nil {
		s.Fabric.Invalidate(fabric.FamilyState.Key(sess.UserID))
	}
	return err
}
