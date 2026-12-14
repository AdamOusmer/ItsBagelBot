// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package idempotency

import (
	"errors"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestConcurrentJoinTransfersEveryAcceptedDependency(t *testing.T) {
	for range 256 {
		ctx, w := NewWork(t.Context())
		h := &Handoff{}
		joined := make(chan bool, 1)
		go func() { joined <- Join(ctx, h) }()
		deps, err := w.transfer(nil)
		require.NoError(t, err)
		require.Equal(t, <-joined, len(deps) == 1)
		require.Empty(t, h.watchers)
		require.False(t, Join(ctx, h))
	}
}

func TestTransferredWorkKeepsAlreadyResolvedFailure(t *testing.T) {
	ctx, w := NewWork(t.Context())
	failure := errors.New("rejected")
	h := &Handoff{}
	h.Resolve(failure)
	require.True(t, Join(ctx, h))
	deps, err := w.transfer(nil)
	require.Empty(t, deps)
	require.ErrorIs(t, err, failure)
}

func TestResolvedWorkRejectsLateDependencies(t *testing.T) {
	ctx, w := NewWork(t.Context())
	w.Seal(nil)
	require.False(t, Join(ctx, &Handoff{}))
}
