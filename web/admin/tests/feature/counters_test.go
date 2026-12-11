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
	counterCreate = "rpc.loyalty.counter.create"
	counterSet    = "rpc.loyalty.counter.set"
)

// Original: web/admin/test/counters-action.test.ts; the 403 body keeps ok:false (A6-04).
func TestCounterActions(t *testing.T) {
	maxCounter := `{"counter":{"name":"feeds","scope":"bot","value":"9223372036854775807"}}`
	runExchanges(t, []exchange{
		{
			name: "setting a counter another session deleted answers 404", role: adminauth.Owner, path: "/counters?/set",
			form: url.Values{"name": {"feeds"}, "value": {"5"}}, replies: map[string]string{counterSet: `{}`},
			status: http.StatusNotFound, json: map[string]any{"ok": false},
		},
		{
			name: "setting during an RPC outage answers 502", role: adminauth.Owner, path: "/counters?/set",
			form: url.Values{"name": {"feeds"}, "value": {"5"}}, status: http.StatusBadGateway, json: map[string]any{"ok": false},
		},
		{
			name: "creating returns the persisted 64-bit row", role: adminauth.Owner, path: "/counters?/create",
			form: url.Values{"name": {" !Feeds "}}, replies: map[string]string{counterCreate: maxCounter},
			status: http.StatusOK, json: map[string]any{"ok": true, "counter.value": "9223372036854775807"},
			sent: map[string]string{counterCreate: `"name":"feeds"`},
		},
		{
			name: "a padded value is sent as its canonical decimal", role: adminauth.Owner, path: "/counters?/set",
			form: url.Values{"name": {"feeds"}, "value": {"0005"}}, replies: map[string]string{counterSet: `{"found":true}`},
			status: http.StatusOK, json: map[string]any{"ok": true}, sent: map[string]string{counterSet: `"counter_value":"5"`},
		},
		{
			name: "a role below the gate is refused with ok false", role: adminauth.Admin, path: "/counters?/set",
			form: url.Values{"name": {"feeds"}, "value": {"5"}}, status: http.StatusForbidden,
			json: map[string]any{"ok": false, "error": "forbidden"}, unsent: []string{counterSet},
		},
	})
}
