// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package swr_test

import (
	"sync/atomic"
	"testing"

	"ItsBagelBot/web/console/platform/swr"
)

func TestSnapshotOnlyCommitsAgainstItsOriginalEntry(t *testing.T) {
	const key = "commands:42"
	for _, tc := range []struct {
		name   string
		change func(*swr.Cache)
		want   string
	}{
		{"unchanged", func(*swr.Cache) {}, "edit"},
		{"neighbor", func(c *swr.Cache) { c.Invalidate("commands:420") }, "edit"},
		{"invalidated", func(c *swr.Cache) { c.Invalidate(key) }, "reload"},
		{"reconnected", func(c *swr.Cache) { c.Clear() }, "reload"},
		{"replaced", func(c *swr.Cache) { c.Set(key, "new", fresh) }, "new"},
		{"evicted", func(c *swr.Cache) { c.Set("commands:1", "neighbor", fresh) }, "reload"},
	} {
		for _, start := range []string{"cold", "warm"} {
			t.Run(tc.name+"/"+start, func(t *testing.T) {
				c := swr.New(1, nil)
				if start == "warm" {
					c.Set(key, "previous", fresh)
				}
				snapshot := swr.Capture[string](c, key)
				tc.change(c)
				snapshot.Commit("edit", fresh)
				var calls atomic.Int32
				got, err := swr.Load(t.Context(), c, key, fresh, loader(&calls, "reload"))
				if err != nil || got != tc.want {
					t.Fatalf("got %q, %v, want %q", got, err, tc.want)
				}
			})
		}
	}
}
