// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"
)

const (
	giveawayFreeze  = "rpc.admin.giveaways.freeze"
	giveawayInclude = "rpc.admin.giveaways.include"
	giveawayExclude = "rpc.admin.giveaways.exclude"
)

// Original: web/admin/test/giveaways.test.ts (freeze keys and digest, include and exclude).
func TestGiveawayActions(t *testing.T) {
	freeze := url.Values{"pool_digest": {"sha256:preview"}, "idempotency_key": {"c-1:freeze:4"}, "expected_version": {"4"}}
	withoutDigest := url.Values{"pool_digest": {"  "}, "idempotency_key": {"c-1:freeze:4"}, "expected_version": {"4"}}
	withoutKey := url.Values{"pool_digest": {"sha256:preview"}, "idempotency_key": {""}, "expected_version": {"4"}}
	runExchanges(t, []exchange{
		{
			name: "freeze keeps the operation key, version and digest", role: adminauth.Admin, path: "/giveaways/c-1?/freeze",
			form: freeze, replies: map[string]string{giveawayFreeze: `{}`}, status: http.StatusOK,
			sent: map[string]string{giveawayFreeze: `"idempotency_key":"c-1:freeze:4","expected_version":4`},
		},
		{
			name: "freeze without a digest never reaches the service", role: adminauth.Admin, path: "/giveaways/c-1?/freeze",
			form: withoutDigest, status: http.StatusBadRequest, unsent: []string{giveawayFreeze},
		},
		{
			name: "freeze without an operation key never reaches the service", role: adminauth.Admin, path: "/giveaways/c-1?/freeze",
			form: withoutKey, status: http.StatusBadRequest, unsent: []string{giveawayFreeze},
		},
		{
			name: "include adds the account back", role: adminauth.Admin, path: "/giveaways/c-1?/include",
			form: url.Values{"user_id": {"2"}}, replies: map[string]string{giveawayInclude: `{}`}, status: http.StatusOK,
			sent: map[string]string{giveawayInclude: `"user_id":2`},
		},
		{
			name: "exclude uses its own verb", role: adminauth.Admin, path: "/giveaways/c-1?/exclude",
			form: url.Values{"user_id": {"2"}}, replies: map[string]string{giveawayExclude: `{}`}, status: http.StatusOK,
			unsent: []string{giveawayInclude},
		},
		{
			name: "a non numeric user id is refused", role: adminauth.Admin, path: "/giveaways/c-1?/include",
			form: url.Values{"user_id": {"abc"}}, status: http.StatusBadRequest, unsent: []string{giveawayInclude},
		},
		{
			name: "a moderator is refused", role: adminauth.Moderator, path: "/giveaways/c-1?/freeze",
			form: freeze, status: http.StatusForbidden, unsent: []string{giveawayFreeze},
		},
	})
}
