// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type readSubmission struct {
	context.Context
	waiting chan<- struct{}
	once    sync.Once
}

func (s *readSubmission) Done() <-chan struct{} {
	s.once.Do(func() { s.waiting <- struct{}{} })
	return s.Context.Done()
}

func blockModuleQueries(release <-chan struct{}, queries *atomic.Int64) ent.Interceptor {
	return ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, query ent.Query) (ent.Value, error) {
			queries.Add(1)
			select {
			case <-release:
				return next.Query(ctx, query)
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
	})
}

func TestConcurrentModuleMissesShareQueriesWithoutSharingRows(t *testing.T) {
	client, _, repo := setup(t)
	count := db.QueryConcurrency() + 16
	for i := 1; i <= count; i++ {
		client.Modules.Create().SetUserID(uint64(i)).SetName("welcome").SetRevision(i).ExecX(t.Context())
	}
	release := make(chan struct{})
	var queries atomic.Int64
	client.Modules.Intercept(blockModuleQueries(release, &queries))
	waiting := make(chan struct{}, count)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := 1; i <= count; i++ {
		wg.Go(func() {
			list, err := repo.List(&readSubmission{Context: ctx, waiting: waiting}, uint64(i))
			assert.NoError(t, err)
			if assert.Len(t, list, 1) {
				assert.Equal(t, i, list[0].Revision)
			}
		})
	}
	for range count {
		select {
		case <-waiting:
		case <-ctx.Done():
			t.Fatal("module loads did not enqueue")
		}
	}
	close(release)
	wg.Wait()
	require.LessOrEqual(t, queries.Load(), int64(db.QueryConcurrency()+2))
}

func TestCanceledModuleLoadDoesNotCacheEmptyRows(t *testing.T) {
	client, _, repo := setup(t)
	client.Modules.Create().SetUserID(42).SetName("welcome").ExecX(t.Context())
	release := make(chan struct{})
	client.Modules.Intercept(blockModuleQueries(release, new(atomic.Int64)))
	waiting := make(chan struct{}, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := repo.List(&readSubmission{Context: ctx, waiting: waiting}, 42)
		result <- err
	}()
	select {
	case <-waiting:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("load did not enqueue")
	}
	err := <-result
	close(release)
	require.ErrorIs(t, err, context.Canceled)
	views, err := repo.List(t.Context(), 42)
	require.NoError(t, err)
	require.Len(t, views, 1)
}
