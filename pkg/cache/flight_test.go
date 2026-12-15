// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cache_test

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"ItsBagelBot/pkg/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWaitingCallerCanLeaveAnActiveLoad(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := cache.New[int](16, time.Minute)
		defer c.Close()
		release := make(chan struct{})
		var loads atomic.Int32
		loader := func(context.Context) (int, error) {
			loads.Add(1)
			<-release
			return 7, nil
		}
		leader := make(chan int, 1)
		go func() {
			value, err := c.GetOrLoad(t.Context(), "key", loader)
			assert.NoError(t, err)
			leader <- value
		}()
		synctest.Wait()
		ctx, cancel := context.WithCancel(t.Context())
		follower := make(chan error, 1)
		go func() {
			_, err := c.GetOrLoad(ctx, "key", loader)
			follower <- err
		}()
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case err := <-follower:
			assert.ErrorIs(t, err, context.Canceled)
		default:
			t.Error("canceled reader is still waiting on the loader")
		}
		close(release)
		assert.Equal(t, 7, <-leader)
		assert.Equal(t, int32(1), loads.Load())
	})
}

func TestCanceledLoaderHandsOffToOneHealthyCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := cache.New[int](16, time.Minute)
		defer c.Close()
		ctx, cancel := context.WithCancel(t.Context())
		leader := make(chan error, 1)
		go func() {
			_, err := c.GetOrLoad(ctx, "key", func(ctx context.Context) (int, error) {
				<-ctx.Done()
				return 0, ctx.Err()
			})
			leader <- err
		}()
		synctest.Wait()
		const readers = 16
		release := make(chan struct{})
		results := make(chan int, readers)
		var loads atomic.Int32
		for range readers {
			go func() {
				value, err := c.GetOrLoad(t.Context(), "key", func(context.Context) (int, error) {
					loads.Add(1)
					<-release
					return 7, nil
				})
				assert.NoError(t, err)
				results <- value
			}()
		}
		synctest.Wait()
		cancel()
		synctest.Wait()
		close(release)
		assert.ErrorIs(t, <-leader, context.Canceled)
		for range readers {
			assert.Equal(t, 7, <-results)
		}
		assert.Equal(t, int32(1), loads.Load())
	})
}

func TestLoaderCanCacheNilInterface(t *testing.T) {
	c := cache.New[any](16, time.Minute)
	defer c.Close()
	value, err := c.GetOrLoad(t.Context(), "key", func(context.Context) (any, error) { return nil, nil })
	require.NoError(t, err)
	assert.Nil(t, value)
	_, ok := c.Get("key")
	assert.True(t, ok)
}
