// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlanVersionsAfterStableRelease(t *testing.T) {
	cases := []struct {
		name     string
		tags     []string
		wantLast string
		wantNext string
	}{
		{"beta line", []string{"v0.4.1-beta", "v0.5.0-beta"}, "v0.5.0-beta", "v0.5.1-beta"},
		{"stable after beta", []string{"v0.5.0-beta", "v1.0.0", "v0.4.1-beta"}, "v1.0.0", "v1.0.1"},
		{"stable outranks its own beta", []string{"v1.0.0", "v1.0.0-beta"}, "v1.0.0", "v1.0.1"},
		{"other tags ignored", []string{"v1.0.0", "deploy-1", "v2.0.0-rc1"}, "v1.0.0", "v1.0.1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			refs := make([]githubRef, len(tc.tags))
			for i, tag := range tc.tags {
				refs[i].Ref = "refs/tags/" + tag
			}
			plan := planOf(planSources{tags: refs})
			assert.Equal(t, [2]string{tc.wantLast, tc.wantNext}, [2]string{plan.LastTag, plan.NextVersion})
		})
	}
}
