// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package utils_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTruncateBytes(t *testing.T) {
	for _, tc := range []struct {
		in    string
		limit int
		want  string
	}{
		{"abc", 3, "abc"},
		{"abcd", 3, "abc"},
		{"aéé", 4, "aé"},
		{"é", 1, ""},
		{"abc", 0, ""},
		{"abc", -1, ""},
	} {
		assert.Equal(t, tc.want, utils.TruncateBytes(tc.in, tc.limit), tc.in)
	}
}

func TestReadCapped(t *testing.T) {
	body, err := utils.ReadCapped(strings.NewReader("abc"), 3)
	require.NoError(t, err)
	assert.Equal(t, "abc", string(body))

	_, err = utils.ReadCapped(strings.NewReader("abcd"), 3)
	assert.ErrorIs(t, err, utils.ErrTooLarge)
}

func TestSleep(t *testing.T) {
	require.NoError(t, utils.Sleep(context.Background(), time.Millisecond))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, utils.Sleep(ctx, time.Hour), context.Canceled)
}
