// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"strings"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/balance"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/app/db/loyalty/ent/predicate"
	"ItsBagelBot/pkg/db"

	entsql "entgo.io/ent/dialect/sql"
)

type EntryQuery struct {
	Limit  int
	Offset int
	Search string
}

type EntryPage struct {
	Rows   []*ent.CounterEntry
	Logins map[uint64]string
	Total  int64
}

func (r *Loyalty) CounterEntries(ctx context.Context, ref CounterRef, q EntryQuery) (EntryPage, error) {
	name, err := ValidCounterName(ref.Name)
	if err != nil {
		return EntryPage{}, err
	}
	page, err := db.WithQuery(ctx, func(ctx context.Context) (EntryPage, error) {
		return r.readEntryPage(ctx, CounterRef{UserID: ref.UserID, Name: name}, q)
	})
	if err != nil || len(page.Rows) == 0 {
		return page, err
	}
	page.Logins = r.viewerLogins(ctx, ref.UserID, page.Rows)
	return page, nil
}

func (r *Loyalty) readEntryPage(ctx context.Context, ref CounterRef, q EntryQuery) (EntryPage, error) {
	query := r.client.CounterEntry.Query().
		Where(counterentry.UserIDEQ(ref.UserID), counterentry.NameEQ(ref.Name))
	if search := strings.TrimPrefix(strings.TrimSpace(q.Search), "@"); search != "" {
		query.Where(entryMatches(ref.UserID, search))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return EntryPage{}, err
	}
	rows, err := query.
		Order(counterentry.ByValue(entsql.OrderDesc()), counterentry.ByViewerID(), counterentry.ByCommand()).
		Offset(max(0, q.Offset)).
		Limit(clampLimit(q.Limit)).
		All(ctx)
	return EntryPage{Rows: rows, Total: int64(total)}, err
}

func entryMatches(userID uint64, search string) predicate.CounterEntry {
	return counterentry.Or(
		counterentry.ViewerLoginContainsFold(search),
		counterentry.ViewerNameContainsFold(search),
		counterentry.And(counterentry.ViewerIDEQ(0), counterentry.CommandContainsFold(search)),
		legacyLoginMatches(userID, search),
	)
}

func legacyLoginMatches(userID uint64, search string) predicate.CounterEntry {
	return func(s *entsql.Selector) {
		login := s.C(counterentry.FieldViewerLogin)
		b := entsql.Dialect(s.Dialect())
		standings := b.Table(balance.Table)
		viewers := b.Select(standings.C(balance.FieldViewerID)).From(standings).Where(entsql.And(
			entsql.EQ(standings.C(balance.FieldUserID), userID),
			entsql.ContainsFold(standings.C(balance.FieldViewerLogin), search),
		))
		s.Where(entsql.And(
			entsql.Or(entsql.IsNull(login), entsql.EQ(login, "")),
			entsql.In(s.C(counterentry.FieldViewerID), viewers),
		))
	}
}

func (r *Loyalty) viewerLogins(ctx context.Context, userID uint64, rows []*ent.CounterEntry) map[uint64]string {
	logins := map[uint64]string{}
	ids := legacyViewerIDs(rows)
	if len(ids) == 0 {
		return logins
	}
	bals, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.Balance, error) {
		return r.client.Balance.Query().
			Where(balance.UserIDEQ(userID), balance.ViewerIDIn(ids...)).
			All(ctx)
	})
	if err != nil {
		return logins
	}
	for _, b := range bals {
		if b.ViewerLogin != "" {
			logins[b.ViewerID] = b.ViewerLogin
		}
	}
	return logins
}

func legacyViewerIDs(rows []*ent.CounterEntry) []uint64 {
	seen := map[uint64]struct{}{}
	ids := make([]uint64, 0, len(rows))
	for _, e := range rows {
		if e.ViewerID == 0 || e.ViewerLogin != "" {
			continue
		}
		if _, dup := seen[e.ViewerID]; !dup {
			seen[e.ViewerID] = struct{}{}
			ids = append(ids, e.ViewerID)
		}
	}
	return ids
}
