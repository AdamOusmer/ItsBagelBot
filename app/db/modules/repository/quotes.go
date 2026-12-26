// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/quote"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/db"

	"go.uber.org/zap"
)

const QuoteTextMaxLen = 450

var ErrQuoteTooLong = fmt.Errorf("quote text exceeds %d characters", QuoteTextMaxLen)

var ErrQuoteEmpty = errors.New("quote text is empty")

var ErrQuoteChanged = errors.New("quote changed since it was opened")

const quoteAddAttempts = 3

const (
	quotesKeyPrefix = "quotes:"

	quotesCacheTTL = 5 * time.Minute

	quotesCacheCapacity int64 = 1024
)

type Quotes struct {
	client *ent.Client
	views  *cache.Cache[[]modulesrpc.Quote]
	pub    bus.Publisher
	log    *zap.Logger
}

func NewQuotes(client *ent.Client, pub bus.Publisher, log *zap.Logger) *Quotes {
	pub, h := bus.WithInvalidations(pub)
	return &Quotes{
		client: client,
		views:  cache.New[[]modulesrpc.Quote](quotesCacheCapacity, quotesCacheTTL, cache.StaleOnError(quotesCacheTTL)).InvalidateOn(h, cache.UserKeys(quotesKeyPrefix), data.SubjectQuoteChanged, invalidate.ScopeModules),
		pub:    pub,
		log:    log.Named("quotes"),
	}
}

// Announce must follow every quote write: the other replicas only drop their cached list on this event.
func (q *Quotes) Announce(ctx context.Context, userID uint64) {
	if err := bus.PublishJSON(ctx, q.pub, data.SubjectQuoteChanged, data.QuoteChangedDTO{UserID: userID}); err != nil {
		q.log.Error("failed to publish quote change", zap.Uint64("user_id", userID), zap.Error(err))
	}
}

func (q *Quotes) Close() {
	q.views.Close()
}

func (q *Quotes) cached(ctx context.Context, userID uint64) ([]modulesrpc.Quote, error) {
	return q.views.GetOrLoad(ctx, cache.UserKey(quotesKeyPrefix, userID), func(ctx context.Context) ([]modulesrpc.Quote, error) {
		rows, err := db.WithRead(ctx, q.client.Quote.Query().
			Where(quote.UserID(userID)).
			Order(ent.Asc(quote.FieldNumber)).
			All)
		if err != nil {
			return nil, err
		}
		out := make([]modulesrpc.Quote, len(rows))
		for i, row := range rows {
			out[i] = *quoteView(row)
		}
		return out, nil
	})
}

func quoteView(q *ent.Quote) *modulesrpc.Quote {
	return &modulesrpc.Quote{
		Number:    q.Number,
		Text:      q.Text,
		AddedBy:   q.AddedBy,
		CreatedAt: q.CreatedAt.UTC().Format(time.RFC3339),
	}
}

type QuoteDraft struct {
	Text      string
	AddedBy   string
	CreatedAt time.Time
}

func (q *Quotes) Add(ctx context.Context, userID uint64, draft QuoteDraft) (*modulesrpc.Quote, error) {
	draft.Text = strings.TrimSpace(draft.Text)
	if draft.Text == "" {
		return nil, ErrQuoteEmpty
	}
	if len(draft.Text) > QuoteTextMaxLen {
		return nil, ErrQuoteTooLong
	}
	if draft.CreatedAt.IsZero() {
		draft.CreatedAt = time.Now()
	}

	var lastErr error
	for range quoteAddAttempts {
		next, err := q.nextNumber(ctx, userID)
		if err != nil {
			return nil, err
		}
		row, err := db.WithQuery(ctx, q.client.Quote.Create().
			SetUserID(userID).
			SetNumber(next).
			SetText(draft.Text).
			SetAddedBy(draft.AddedBy).
			SetCreatedAt(draft.CreatedAt.UTC()).
			Save)
		if err == nil {
			q.Announce(ctx, userID)
			return quoteView(row), nil
		}
		if !ent.IsConstraintError(err) {
			return nil, err
		}
		lastErr = err
	}
	return nil, fmt.Errorf("quote add: numbering contention: %w", lastErr)
}

func (q *Quotes) nextNumber(ctx context.Context, userID uint64) (uint64, error) {
	last, err := db.WithRead(ctx, q.client.Quote.Query().
		Where(quote.UserID(userID)).
		Order(ent.Desc(quote.FieldNumber)).
		Select(quote.FieldNumber).
		First)
	switch {
	case ent.IsNotFound(err):
		return 1, nil
	case err != nil:
		return 0, err
	}
	return last.Number + 1, nil
}

func (q *Quotes) Get(ctx context.Context, userID, number uint64) (*modulesrpc.Quote, bool, error) {
	quotes, err := q.cached(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	i := slices.IndexFunc(quotes, func(view modulesrpc.Quote) bool { return view.Number == number })
	if i < 0 {
		return nil, false, nil
	}
	view := quotes[i]
	return &view, true, nil
}

func (q *Quotes) Random(ctx context.Context, userID uint64) (*modulesrpc.Quote, bool, error) {
	quotes, err := q.cached(ctx, userID)
	if err != nil || len(quotes) == 0 {
		return nil, false, err
	}
	view := quotes[rand.IntN(len(quotes))]
	return &view, true, nil
}

func (q *Quotes) Search(ctx context.Context, userID uint64, term string) (*modulesrpc.Quote, bool, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return nil, false, nil
	}
	match := q.client.Quote.Query().
		Where(quote.UserID(userID), quote.TextContainsFold(term))
	n, err := db.WithRead(ctx, match.Count)
	if err != nil {
		return nil, false, err
	}
	if n == 0 {
		return nil, false, nil
	}
	row, err := db.WithRead(ctx, match.
		Order(ent.Asc(quote.FieldNumber)).
		Offset(rand.IntN(n)).
		First)
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return quoteView(row), true, nil
}

type QuoteUpdate struct {
	Text      string
	CreatedAt time.Time
	Opened    *modulesrpc.QuoteOpened
}

func (upd QuoteUpdate) stale(stored *ent.Quote) bool {
	if upd.Opened == nil {
		return false
	}
	return upd.Opened.Text != stored.Text || upd.Opened.Date != stored.CreatedAt.UTC().Format(time.DateOnly)
}

func (q *Quotes) Update(ctx context.Context, userID, number uint64, upd QuoteUpdate) (*modulesrpc.Quote, bool, error) {
	upd.Text = strings.TrimSpace(upd.Text)
	if upd.Text == "" {
		return nil, false, ErrQuoteEmpty
	}
	if len(upd.Text) > QuoteTextMaxLen {
		return nil, false, ErrQuoteTooLong
	}
	row, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Quote, error) {
		return db.WithTxResult(ctx, q.client, func(tx *ent.Tx) (*ent.Quote, error) {
			return updateQuote(ctx, tx.Quote.Query().Where(quote.UserID(userID), quote.Number(number)), upd)
		})
	})
	switch {
	case ent.IsNotFound(err):
		return nil, false, nil
	case err != nil:
		return nil, false, err
	}
	q.Announce(ctx, userID)
	return quoteView(row), true, nil
}

func updateQuote(ctx context.Context, match *ent.QuoteQuery, upd QuoteUpdate) (*ent.Quote, error) {
	row, err := match.Clone().ForUpdate().Only(ctx)
	if db.RowLocksUnsupported(err) {
		row, err = match.Only(ctx)
	}
	if err != nil {
		return nil, err
	}
	if upd.stale(row) {
		return nil, ErrQuoteChanged
	}
	write := row.Update().SetText(upd.Text)
	if !upd.CreatedAt.IsZero() {
		write.SetCreatedAt(upd.CreatedAt.UTC())
	}
	return write.Save(ctx)
}

func (q *Quotes) List(ctx context.Context, userID uint64) ([]modulesrpc.Quote, error) {
	quotes, err := q.cached(ctx, userID)
	return slices.Clone(quotes), err
}

type QuoteRemoval struct {
	Number uint64
	Text   string
}

func (q *Quotes) Remove(ctx context.Context, userID uint64, gone QuoteRemoval) (bool, error) {
	removal := q.client.Quote.Delete().Where(quote.UserID(userID), quote.Number(gone.Number))
	if gone.Text != "" {
		removal.Where(quote.Text(gone.Text))
	}
	n, err := db.WithQuery(ctx, removal.Exec)
	if err != nil {
		return false, err
	}
	if n > 0 {
		q.Announce(ctx, userID)
	}
	return n > 0, nil
}

func (q *Quotes) DeleteAllForUser(ctx context.Context, userID uint64) error {
	_, err := db.WithQuery(ctx, q.client.Quote.Delete().Where(quote.UserID(userID)).Exec)
	if err == nil {
		q.Announce(ctx, userID)
	}
	return err
}
