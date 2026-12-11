// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"errors"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	campaignPrefix       = "rpc.admin.marketing."
	errNoCampaignMessage = "Campaign service returned no campaign."
)

type CampaignOp string

const (
	CampaignTest    CampaignOp = "campaign_test"
	CampaignApprove CampaignOp = "campaign_approve"
	CampaignPause   CampaignOp = "campaign_pause"
	CampaignResume  CampaignOp = "campaign_resume"
)

const (
	campaignList    = "campaign_list"
	campaignGet     = "campaign_get"
	campaignSave    = "campaign_save"
	campaignPreview = "campaign_preview"
)

type CampaignContent struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
	Text    string `json:"text"`
}

type CampaignWire struct {
	ID         int64                      `json:"id"`
	Name       string                     `json:"name"`
	Revision   int64                      `json:"revision"`
	Status     string                     `json:"status"`
	Content    map[string]CampaignContent `json:"content"`
	CreatedBy  string                     `json:"created_by"`
	CreatedAt  string                     `json:"created_at"`
	ApprovedBy string                     `json:"approved_by,omitempty"`
	ApprovedAt string                     `json:"approved_at,omitempty"`
	Sends      map[string]int64           `json:"sends"`
}

type CampaignAudience struct {
	Eligible map[string]int64 `json:"eligible"`
	Total    int64            `json:"total"`
}

type CampaignRef struct {
	ActorID  string
	ID       int64
	Revision int64
}

type CampaignDraft struct {
	ActorID string
	ID      int64
	Name    string
	Content map[string]map[string]any
}

type campaignRequest struct {
	ActorID  string                     `json:"actor_id"`
	ID       int64                      `json:"id,omitempty"`
	Name     string                     `json:"name,omitempty"`
	Content  *map[string]map[string]any `json:"content,omitempty"`
	Revision int64                      `json:"revision,omitempty"`
}

type campaignReply struct {
	Campaign      *CampaignWire    `json:"campaign"`
	Campaigns     []CampaignWire   `json:"campaigns"`
	Eligible      map[string]int64 `json:"eligible"`
	EligibleTotal int64            `json:"eligible_total"`
}

func campaignAsk(ctx context.Context, s *Services, verb string, body campaignRequest) (campaignReply, error) {
	return rpc.Request[campaignReply](ctx, s.RPC, rpc.Call{Subject: campaignPrefix + verb, Body: body, Timeout: rpc.WriteTimeout})
}

func requireCampaign(reply campaignReply, err error) (CampaignWire, error) {
	if err != nil {
		return CampaignWire{}, err
	}
	if reply.Campaign == nil {
		return CampaignWire{}, errors.New(errNoCampaignMessage)
	}
	return *reply.Campaign, nil
}

func (s *Services) CampaignList(ctx context.Context, actorID string) ([]CampaignWire, error) {
	reply, err := campaignAsk(ctx, s, campaignList, campaignRequest{ActorID: actorID})
	if err != nil {
		return nil, err
	}
	if reply.Campaigns == nil {
		return []CampaignWire{}, nil
	}
	return reply.Campaigns, nil
}

func (s *Services) CampaignGet(ctx context.Context, ref CampaignRef) (CampaignWire, error) {
	return requireCampaign(campaignAsk(ctx, s, campaignGet, campaignRequest{ActorID: ref.ActorID, ID: ref.ID}))
}

func (s *Services) CampaignAudience(ctx context.Context, ref CampaignRef) (CampaignAudience, error) {
	reply, err := campaignAsk(ctx, s, campaignPreview, campaignRequest{ActorID: ref.ActorID, ID: ref.ID})
	if err != nil {
		return CampaignAudience{}, err
	}
	if reply.Eligible == nil {
		reply.Eligible = map[string]int64{}
	}
	return CampaignAudience{Eligible: reply.Eligible, Total: reply.EligibleTotal}, nil
}

func (s *Services) CampaignSave(ctx context.Context, draft CampaignDraft) (CampaignWire, error) {
	content := draft.Content
	if content == nil {
		content = map[string]map[string]any{}
	}
	return requireCampaign(campaignAsk(ctx, s, campaignSave, campaignRequest{
		ActorID: draft.ActorID, ID: draft.ID, Name: draft.Name, Content: &content,
	}))
}

func (s *Services) CampaignOperate(ctx context.Context, op CampaignOp, ref CampaignRef) error {
	reply, err := campaignAsk(ctx, s, string(op), campaignRequest{ActorID: ref.ActorID, ID: ref.ID, Revision: ref.Revision})
	if op == CampaignTest {
		return err
	}
	_, err = requireCampaign(reply, err)
	return err
}
