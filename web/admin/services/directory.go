// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	"ItsBagelBot/internal/domain/account"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
)

const (
	userPageSize    = 15
	maxSearchLength = 200
)

type UserOrder string

const (
	OrderNewest UserOrder = "newest"
	OrderOldest UserOrder = "oldest"
)

var directoryStates = []string{string(account.VIP), string(account.Paid), string(account.Free), "banned", "inactive"}

type DirectoryQuery struct {
	Page   int
	Search string
	State  string
	Order  UserOrder
	Live   bool
}

type UserDirectory struct {
	Recent   []usersrpc.AdminUserView `json:"recent"`
	Stats    usersrpc.AdminStats      `json:"stats"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	MaxPages int                      `json:"maxPages"`
	HasMore  bool                     `json:"hasMore"`
	Total    *int                     `json:"total"`
	Degraded bool                     `json:"degraded"`
}

type overviewReply struct {
	usersrpc.AdminReply
	Total *int `json:"total"`
}

type pageWindow struct {
	Page, Size, MaxPages int
}

type pageMeta struct {
	Page     int
	PageSize int
	MaxPages int
	HasMore  bool
}

func finite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, 0)
}

func ParsePage(raw string, maxPages int) int {
	number, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || !finite(number) {
		return 1
	}
	return int(min(max(math.Trunc(number), 1), float64(maxPages)))
}

func normalizeSearch(raw string) string {
	return kit.UTF16Prefix(importer.TrimJS(raw), maxSearchLength)
}

func ParseDirectoryQuery(values url.Values) DirectoryQuery {
	state := strings.TrimSpace(values.Get("state"))
	if !slices.Contains(directoryStates, state) {
		state = ""
	}
	order := OrderNewest
	if values.Get("order") == string(OrderOldest) {
		order = OrderOldest
	}
	return DirectoryQuery{
		Page:   ParsePage(values.Get("page"), kit.MaxSafeInteger),
		Search: normalizeSearch(values.Get("q")),
		State:  state,
		Order:  order,
		Live:   values.Get("live") == "1",
	}
}

func pageMetaOf(reply pageMeta, fallback pageWindow) pageMeta {
	return pageMeta{
		Page:     cmp.Or(reply.Page, fallback.Page),
		PageSize: cmp.Or(reply.PageSize, fallback.Size),
		MaxPages: cmp.Or(reply.MaxPages, fallback.MaxPages),
		HasMore:  reply.HasMore,
	}
}

func degradedDirectory() UserDirectory {
	return UserDirectory{Recent: []usersrpc.AdminUserView{}, Page: 1, PageSize: userPageSize, MaxPages: 1, Degraded: true}
}

func overviewRequest(actorID string, q DirectoryQuery, liveIDs []uint64) usersrpc.AdminRequest {
	req := usersrpc.AdminRequest{
		ActorID: actorID, Page: q.Page, Limit: userPageSize, Search: q.Search, State: q.State, Order: string(q.Order),
	}
	if q.Live {
		req.OnlyLive = true
		req.LiveIDs = liveIDs
	}
	return req
}

func (s *Services) userOverview(ctx context.Context, actorID string, q DirectoryQuery, liveIDs []uint64) (UserDirectory, error) {
	load := func(ctx context.Context) (UserDirectory, error) {
		reply, err := rpc.Request[overviewReply](ctx, s.RPC, s.userRPC(verbOverview, overviewRequest(actorID, q, liveIDs), rpc.ReadTimeout))
		if err != nil {
			return UserDirectory{}, err
		}
		meta := pageMetaOf(
			pageMeta{Page: reply.Page, PageSize: reply.PageSize, MaxPages: reply.MaxPages, HasMore: reply.HasMore},
			pageWindow{Page: q.Page, Size: userPageSize, MaxPages: 1},
		)
		return UserDirectory{
			Recent:   orEmpty(reply.Users),
			Stats:    statsOf(reply.Stats),
			Page:     meta.Page,
			PageSize: meta.PageSize,
			MaxPages: meta.MaxPages,
			HasMore:  meta.HasMore,
			Total:    reply.Total,
		}, nil
	}
	if q.Live {
		return load(ctx)
	}
	return fabric.ReadKey(ctx, s.Fabric, overviewKey(q), fabric.PolicyAdminPage, load)
}

func overviewKey(q DirectoryQuery) string {
	return familyUsers.Key("overview:") + strconv.Itoa(q.Page) + ":" + q.Search + ":" + q.State + ":" + string(q.Order)
}

func orEmpty[T any](rows []T) []T {
	if rows == nil {
		return []T{}
	}
	return rows
}

func statsOf(stats *usersrpc.AdminStats) usersrpc.AdminStats {
	if stats == nil {
		return usersrpc.AdminStats{}
	}
	return *stats
}

func (s *Services) LoadUserDirectory(ctx context.Context, actorID string, q DirectoryQuery) UserDirectory {
	var liveIDs []uint64
	if q.Live {
		ids, ok := s.liveBroadcasterIDs(ctx)
		if !ok {
			return degradedDirectory()
		}
		liveIDs = ids
	}
	return s.directoryForIDs(ctx, actorID, q, liveIDs)
}

func (s *Services) directoryForIDs(ctx context.Context, actorID string, q DirectoryQuery, liveIDs []uint64) UserDirectory {
	directory, err := s.userOverview(ctx, actorID, q, liveIDs)
	if err != nil {
		return degradedDirectory()
	}
	return directory
}

type DirectoryRefresh struct {
	Directory *UserDirectory `json:"directory"`
	LiveCount *int64         `json:"liveCount"`
}

func (s *Services) RefreshDirectory(ctx context.Context, actorID string, q DirectoryQuery) DirectoryRefresh {
	var refresh DirectoryRefresh
	var group sync.WaitGroup
	ids, known := s.liveBroadcasterIDs(ctx)
	if known {
		group.Go(func() {
			refresh.LiveCount = s.userLiveTotal(ctx, actorID, ids)
		})
	}
	directory := degradedDirectory()
	if known || !q.Live {
		directory = s.directoryForIDs(ctx, actorID, q, ids)
	}
	refresh.Directory = &directory
	group.Wait()
	return refresh
}
