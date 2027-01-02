// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

func TestChannelPointsFailWireShape(t *testing.T) {
	cp := &channelPoints{log: zap.NewNop()}
	cases := map[string]struct {
		err  error
		wire map[string]bool
	}{
		"duplicate title": {fmt.Errorf("create: %w", twitch.ErrDuplicateReward), map[string]bool{`"error":"`: true, `"code":"conflict"`: true, "missing_scope": false}},
		"not affiliate":   {fmt.Errorf("create: %w", twitch.ErrNotAffiliate), map[string]bool{`"code":"forbidden"`: true, `"not_affiliate":true`: true, "missing_scope": false}},
		"missing scope":   {twitch.ErrMissingScope, map[string]bool{`"error":"`: true, `"code":"forbidden"`: true, `"missing_scope":true`: true}},
		"dead grant":      {fmt.Errorf("twitch token: %w", twitch.ErrNoRefreshToken), map[string]bool{`"code":"forbidden"`: true, `"missing_scope":true`: true}},
		"other":           {&twitch.StatusError{Status: 500, Op: "POST", Body: "boom"}, map[string]bool{`"error":"`: true, `"code":"internal"`: true, "missing_scope": false}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			requireWire(t, cp.fail("channelpoints create", "1", tc.err), tc.wire)
		})
	}
}

func TestARewardGoneFromTwitchCanBeHiddenButNotShown(t *testing.T) {
	cp := &channelPoints{twitch: tierClient(twitchAnswers(http.StatusNotFound, `{}`)), log: zap.NewNop()}
	for _, tc := range []struct {
		name    string
		visible bool
		refusal string
	}{
		{"hidden", false, ""},
		{"shown", true, "twitch request failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := cp.handleUpdate(t.Context(), manage.RewardRequest{BroadcasterID: "1", RewardID: "rw-1", IsEnabled: &tc.visible})

			if reply.Error != tc.refusal {
				t.Fatalf("refusal = %q, want %q", reply.Error, tc.refusal)
			}
		})
	}
}

func requireWire(t *testing.T, reply manage.RewardReply, wire map[string]bool) {
	t.Helper()
	raw, err := codec.MarshalToString(reply)
	if err != nil {
		t.Fatal(err)
	}
	for fragment, want := range wire {
		if strings.Contains(raw, fragment) != want {
			t.Errorf("reply %s: carries %s = %v, want %v", raw, fragment, !want, want)
		}
	}
}
