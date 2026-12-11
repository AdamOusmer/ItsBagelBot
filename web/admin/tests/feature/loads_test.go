// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/internal/adminauth"
)

const (
	auditList      = "rpc.admin.user.audit.list"
	userEnrollment = "rpc.admin.user.enrollment"
)

// Original: web/admin/test/audit-load.test.ts.
func TestAuditDataLoads(t *testing.T) {
	page := func(n string) map[string]string {
		return map[string]string{auditList: `{"entries":[],"page":` + n + `,"page_size":15,"max_pages":25,"has_more":true}`}
	}
	runExchanges(t, []exchange{
		{
			name: "initial page", role: adminauth.Admin, path: "/audit/data", replies: page("1"), status: http.StatusOK,
			json: map[string]any{"page": 1}, sent: map[string]string{auditList: `"page":1`},
		},
		{
			name: "paged search trims the query", role: adminauth.Admin, path: "/audit/data?page=3&q=%20operator%20", replies: page("3"),
			status: http.StatusOK, json: map[string]any{"page": 3}, sent: map[string]string{auditList: `"search":"operator"`},
		},
		{
			name: "a capped page during an outage reports the error", role: adminauth.Admin, path: "/audit/data?page=99",
			status: http.StatusOK, json: map[string]any{"page": 25, "max_pages": 25, "has_more": false},
		},
		{name: "a moderator is refused", role: adminauth.Moderator, path: "/audit/data", status: http.StatusForbidden},
	})
}

// Original: web/admin/test/overview-load.test.ts (enrollment window, gate and failure body).
func TestOverviewEnrollmentLoads(t *testing.T) {
	runExchanges(t, []exchange{
		{
			name: "a listed window is forwarded", role: adminauth.Moderator, path: "/overview/enrollment?days=7",
			replies: map[string]string{userEnrollment: `{"enrollment":{"days":[],"stats":{}}}`}, status: http.StatusOK, sent: map[string]string{userEnrollment: `"days":7`},
		},
		{
			name: "an unlisted window falls back to 30", role: adminauth.Moderator, path: "/overview/enrollment?days=14",
			replies: map[string]string{userEnrollment: `{"enrollment":{"days":[],"stats":{}}}`}, status: http.StatusOK, sent: map[string]string{userEnrollment: `"days":30`},
		},
		{
			name: "a service failure answers 503 with the message body", role: adminauth.Moderator, path: "/overview/enrollment",
			status: http.StatusServiceUnavailable, json: map[string]any{"message": "Error"},
		},
	})
}
