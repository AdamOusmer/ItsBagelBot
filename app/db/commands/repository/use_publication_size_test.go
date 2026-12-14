// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUsePublicationAdvancesPastOversizedKey(t *testing.T) {
	keys := []commandKey{{name: strings.Repeat("x", useMaxBytes/4+1)}, {name: "ping"}}
	require.Equal(t, 1, usePublicationSize(keys))
}
