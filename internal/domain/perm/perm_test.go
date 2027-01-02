// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package perm_test

import (
	"testing"

	"ItsBagelBot/internal/domain/perm"

	"github.com/stretchr/testify/assert"
)

func TestLadder(t *testing.T) {
	assert.Equal(t, []string{"everyone", "sub", "vip", "mod", "lead_mod", "broadcaster"}, perm.Names())

	perm.Levels()[0] = perm.Broadcaster
	assert.Equal(t, perm.Everyone, perm.Levels()[0], "callers get a copy")
}

func TestParse(t *testing.T) {
	for rank, name := range perm.Names() {
		level, ok := perm.Parse(name)
		assert.True(t, ok, name)
		assert.Equal(t, rank, level.Rank(), name)
	}
	for _, raw := range []string{"", "Mod", "moderator", "owner"} {
		level, ok := perm.Parse(raw)
		assert.False(t, ok, raw)
		assert.Equal(t, -1, level.Rank(), raw)
	}
}
