// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/providertest"

	"github.com/stretchr/testify/require"
)

type countedStore struct {
	core.Store
	reads atomic.Int32
	first func() error
}

func (s *countedStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	if s.reads.Add(1) == 1 && s.first != nil {
		return nil, false, s.first()
	}
	return s.Store.Get(ctx, key)
}

func TestCacheReadsOncePerOrdinaryMissOrHit(t *testing.T) {
	eachFlavor(t, func(t *testing.T, f cacheFlavor) {
		store := &countedStore{Store: providertest.NewMemStore()}
		c := core.NewCache(store)
		var calls atomic.Int32
		for i := 1; i <= 2; i++ {
			got, err := f.get(c, "k", nil, fetchOf(&calls, "ok", nil))
			require.NoError(t, err)
			require.Equal(t, "ok", got)
			require.EqualValues(t, i, store.reads.Load())
		}
		require.EqualValues(t, 1, calls.Load())
	})
}

func TestCacheRetriesTransientReadBeforeUpstream(t *testing.T) {
	eachFlavor(t, func(t *testing.T, f cacheFlavor) {
		mem := providertest.NewMemStore()
		seed(t, mem, f.entry("stored", true))
		store := &countedStore{Store: mem, first: func() error { return errors.New("transient read") }}
		var calls atomic.Int32
		got, err := f.get(core.NewCache(store), "k", nil, fetchOf(&calls, "unexpected", nil))
		require.NoError(t, err)
		require.Equal(t, "stored", got)
		require.Zero(t, calls.Load())
	})
}

func TestCacheMissOverlappingCompletedFillReusesIt(t *testing.T) {
	eachFlavor(t, func(t *testing.T, f cacheFlavor) {
		store := &countedStore{Store: providertest.NewMemStore()}
		c := core.NewCache(store)
		var calls atomic.Int32
		store.first = func() error {
			_, err := f.get(c, "k", nil, fetchOf(&calls, "winner", nil))
			require.NoError(t, err)
			return nil
		}
		got, err := f.get(c, "k", nil, fetchOf(&calls, "late", nil))
		require.NoError(t, err)
		require.Equal(t, "winner", got)
		require.EqualValues(t, 1, calls.Load())
	})
}
