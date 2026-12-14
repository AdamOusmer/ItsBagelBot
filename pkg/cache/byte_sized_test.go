// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cache_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/pkg/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func payloadBytes(payload []byte) int64 { return int64(cap(payload)) }

func TestByteSizedReclaimsSpaceByCost(t *testing.T) {
	c := cache.NewByteSized(1024, time.Minute, payloadBytes)
	defer c.Close()
	c.Set("one", make([]byte, 1, 600))
	c.SetFor("two", make([]byte, 1, 600), time.Minute)

	require.Eventually(t, func() bool { return c.Len() == 1 }, time.Second, time.Millisecond)
	_, first := c.Get("one")
	_, second := c.Get("two")
	assert.NotEqual(t, first, second)
}

func TestByteSizedOversizedReplacement(t *testing.T) {
	c := cache.NewByteSized(1024, time.Minute, payloadBytes, cache.StaleOnError(time.Minute))
	defer c.Close()
	c.Set("key", make([]byte, 32))
	_, ok := c.Get("key")
	require.True(t, ok)
	c.Set("key", make([]byte, 1025))
	_, ok = c.Get("key")
	assert.False(t, ok)
}

func TestByteSizedServesOversizedLoadWithoutRetaining(t *testing.T) {
	c := cache.NewByteSized(1024, time.Minute, payloadBytes)
	defer c.Close()
	load := func(context.Context) ([]byte, error) { return make([]byte, 1025), nil }
	value, err := c.GetOrLoad(t.Context(), "large", load)
	require.NoError(t, err)
	assert.Len(t, value, 1025)
	assert.Zero(t, c.Len())
}
