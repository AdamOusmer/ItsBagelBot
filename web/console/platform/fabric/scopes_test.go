// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fabric_test

import (
	"maps"
	"slices"
	"testing"

	"ItsBagelBot/internal/domain/invalidate"

	"ItsBagelBot/web/console/platform/fabric"
)

func TestDashboardScopesClearTheirFamilies(t *testing.T) {
	everything := []string{
		"grant:1", "state:1", "tier:1", "commands:1", "modules:1", "automations:1",
		"delegations:1", "govee-devices:1", "govee-scenes:1", "fetches:1", "ban:1",
	}
	state := []string{"state:1"}
	want := map[invalidate.Scope][]string{
		"grant": {"grant:1", "state:1"}, "status": {"state:1", "tier:1", "ban:1"}, "commands": {"commands:1"},
		"modules": {"modules:1", "govee-devices:1", "govee-scenes:1"}, "automations": {"automations:1"},
		"delegation": {"delegations:1", "delegation-token:"}, "notifications": {"notifications:1"},
		"locale": state, "commands_page": state, "leaderboard_page": state, "songqueue_page": state,
		"live": {"stream-meta:1"}, "fetches": {"fetches:1"}, "rename": {"state:1", "login:old_name"},
		"user": everything, "*": everything,
		"token-warm": nil, "spotify": nil, "outgress": nil, "outgress-pause": nil,
		"loyalty": nil, "loyalty-counters": nil, "user-projection": nil, "overlays": nil,
	}
	got := map[invalidate.Scope][]string{}
	for scope, keys := range fabric.DashboardScopes() {
		got[scope] = keys("1", []string{"Old_Name"})
	}
	if !maps.EqualFunc(want, got, slices.Equal) {
		t.Errorf("scope keys = %v, want %v", got, want)
	}
}
