// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package config_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/internal/config"

	"github.com/stretchr/testify/require"
)

func TestSesameColdStartCapacity(t *testing.T) {
	type policy struct {
		minimum, maximum   int
		scaleUp, scaleDown time.Duration
	}
	for _, tc := range []struct {
		name, minimum, maximum, scaleUp string
		want                            policy
	}{
		{"room for standard concurrency with premium reserved", "", "", "", policy{4, 8, time.Second, 30 * time.Second}},
		{"small ceiling limits initial workers", "", "2", "", policy{2, 2, time.Second, 30 * time.Second}},
		{"explicit settings win", "7", "7", "3s", policy{7, 7, 3 * time.Second, 30 * time.Second}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SESAME_MIN_ROUTINES", tc.minimum)
			t.Setenv("SESAME_MAX_ROUTINES", tc.maximum)
			t.Setenv("SESAME_SCALE_UP_AFTER", tc.scaleUp)
			t.Setenv("SESAME_SCALE_DOWN_AFTER", "")
			t.Setenv("SESAME_PREMIUM_RESERVE_PERCENT", "")
			cfg := config.Load()
			require.Equal(t, tc.want, policy{cfg.MinRoutines, cfg.MaxRoutines, cfg.ScaleUpAfter, cfg.ScaleDownAfter})
			require.Equal(t, 25, cfg.PremiumReserve)
		})
	}
}

func TestPartitionCounterRollout(t *testing.T) {
	for value, want := range map[string]bool{"": false, "false": false, "true": true} {
		t.Setenv("SESAME_PARTITION_COUNTERS", value)
		require.Equal(t, want, config.Load().PartitionCounters)
	}
}
