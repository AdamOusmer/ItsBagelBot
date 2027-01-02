// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"net/url"
	"strconv"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	AuditPageSize = 15
	AuditMaxPages = 25
)

type AuditQuery struct {
	Page   int
	Search string
	Actor  string
}

type AuditPage struct {
	Entries  []usersrpc.AuditView `json:"entries"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	MaxPages int                  `json:"max_pages"`
	HasMore  bool                 `json:"has_more"`
	Error    string               `json:"error,omitempty"`
}

func ParseAuditQuery(values url.Values) AuditQuery {
	return AuditQuery{
		Page:   ParsePage(values.Get("page"), AuditMaxPages),
		Search: normalizeSearch(values.Get("q")),
	}
}

func (s *Services) AuditPage(ctx context.Context, q AuditQuery) (AuditPage, error) {
	key := familyAudit.Key("page:") + strconv.Itoa(q.Page) + ":" + q.Search + ":" + q.Actor
	return fabric.ReadKey(ctx, s.Fabric, key, fabric.PolicyAdminPage, func(ctx context.Context) (AuditPage, error) {
		reply, err := rpc.Request[usersrpc.AuthReply](ctx, s.RPC, rpc.Call{
			Subject: s.Config.Subjects.Audit + ".list",
			Body: usersrpc.AuthRequest{
				Page: q.Page, Limit: AuditPageSize, Search: q.Search, ActorFilter: q.Actor,
			},
			Timeout: rpc.ReadTimeout,
		})
		if err != nil {
			return AuditPage{}, err
		}
		meta := pageMetaOf(
			pageMeta{Page: reply.Page, PageSize: reply.PageSize, MaxPages: reply.MaxPages, HasMore: reply.HasMore},
			pageWindow{Page: q.Page, Size: AuditPageSize, MaxPages: AuditMaxPages},
		)
		return AuditPage{
			Entries: orEmpty(reply.Entries), Page: meta.Page, PageSize: meta.PageSize,
			MaxPages: meta.MaxPages, HasMore: meta.HasMore,
		}, nil
	})
}

func (s *Services) LoadAuditPage(ctx context.Context, q AuditQuery) AuditPage {
	page, err := s.AuditPage(ctx, q)
	if err != nil {
		return AuditPage{
			Entries: []usersrpc.AuditView{}, Page: q.Page, PageSize: AuditPageSize, MaxPages: AuditMaxPages,
			Error: err.Error(),
		}
	}
	return page
}

var auditListKey = fabric.Key[[]usersrpc.AuditView]{Prefix: string(familyAudit), Policy: fabric.PolicyAdminPage}

func (s *Services) AuditList(ctx context.Context, limit int) ([]usersrpc.AuditView, error) {
	id := "list:" + strconv.Itoa(limit) + ":"
	return fabric.Read(ctx, s.Fabric, auditListKey, id, func(ctx context.Context) ([]usersrpc.AuditView, error) {
		reply, err := rpc.Request[usersrpc.AuthReply](ctx, s.RPC, rpc.Call{
			Subject: s.Config.Subjects.Audit + ".list",
			Body:    usersrpc.AuthRequest{Limit: limit},
			Timeout: rpc.ReadTimeout,
		})
		return orEmpty(reply.Entries), err
	})
}
