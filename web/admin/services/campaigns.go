// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"

	"ItsBagelBot/internal/domain/consent"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/rpc"
)

const errNoCampaignMessage = "Campaign service returned no campaign."

type CampaignOp string

const (
	CampaignTest    CampaignOp = usersrpc.CampaignVerbTest
	CampaignApprove CampaignOp = usersrpc.CampaignVerbApprove
	CampaignPause   CampaignOp = usersrpc.CampaignVerbPause
	CampaignResume  CampaignOp = usersrpc.CampaignVerbResume
)

type CampaignAudience struct {
	Eligible map[string]int `json:"eligible"`
	Total    int            `json:"total"`
}

type CampaignRef struct {
	ActorID  string
	ID       int64
	Revision int64
}

func (r CampaignRef) request() usersrpc.CampaignRequest {
	return usersrpc.CampaignRequest{ActorID: r.ActorID, ID: int(r.ID), Revision: int(r.Revision)}
}

type CampaignDraft struct {
	ActorID  string
	ID       int64
	Revision int64
	Name     string
	Content  map[string]consent.CampaignContent
}

// A save must send "content" even when empty: dropping it stores null content.
type campaignSaveRequest struct {
	usersrpc.CampaignRequest
	Content map[string]consent.CampaignContent `json:"content"`
}

func campaignAsk(ctx context.Context, s *Services, verb string, body any) (usersrpc.CampaignReply, error) {
	return rpc.Request[usersrpc.CampaignReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Marketing + "." + verb, Body: body, Timeout: rpc.WriteTimeout})
}

func requireCampaign(reply usersrpc.CampaignReply, err error) (usersrpc.CampaignView, error) {
	if err != nil {
		return usersrpc.CampaignView{}, err
	}
	if reply.Campaign == nil {
		return usersrpc.CampaignView{}, errors.New(errNoCampaignMessage)
	}
	return *reply.Campaign, nil
}

func (s *Services) CampaignList(ctx context.Context, actorID string) ([]usersrpc.CampaignView, error) {
	reply, err := campaignAsk(ctx, s, usersrpc.CampaignVerbList, usersrpc.CampaignRequest{ActorID: actorID})
	if err != nil {
		return nil, err
	}
	if reply.Campaigns == nil {
		return []usersrpc.CampaignView{}, nil
	}
	return reply.Campaigns, nil
}

func (s *Services) CampaignGet(ctx context.Context, ref CampaignRef) (usersrpc.CampaignView, error) {
	return requireCampaign(campaignAsk(ctx, s, usersrpc.CampaignVerbGet, ref.request()))
}

func (s *Services) CampaignAudience(ctx context.Context, ref CampaignRef) (CampaignAudience, error) {
	reply, err := campaignAsk(ctx, s, usersrpc.CampaignVerbPreview, ref.request())
	if err != nil {
		return CampaignAudience{}, err
	}
	if reply.Eligible == nil {
		reply.Eligible = map[string]int{}
	}
	return CampaignAudience{Eligible: reply.Eligible, Total: reply.EligibleTotal}, nil
}

func (s *Services) CampaignSave(ctx context.Context, draft CampaignDraft) (usersrpc.CampaignView, error) {
	content := draft.Content
	if content == nil {
		content = map[string]consent.CampaignContent{}
	}
	return requireCampaign(campaignAsk(ctx, s, usersrpc.CampaignVerbSave, campaignSaveRequest{
		CampaignRequest: usersrpc.CampaignRequest{ActorID: draft.ActorID, ID: int(draft.ID), Name: draft.Name, Revision: int(draft.Revision)},
		Content:         content,
	}))
}

func (s *Services) CampaignOperate(ctx context.Context, op CampaignOp, ref CampaignRef) error {
	reply, err := campaignAsk(ctx, s, string(op), ref.request())
	if op == CampaignTest {
		return err
	}
	_, err = requireCampaign(reply, err)
	return err
}
