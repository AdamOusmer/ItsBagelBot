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
	campaignSave    = "rpc.admin.marketing.campaign_save"
	campaignTest    = "rpc.admin.marketing.campaign_test"
	campaignApprove = "rpc.admin.marketing.campaign_approve"
	campaignPause   = "rpc.admin.marketing.campaign_pause"
	campaignDraft   = `{"campaign":{"id":4,"name":"Launch","revision":3,"status":"draft"}}`
	campaignContent = `{"en":{"subject":"s","html":"<p>h</p>","text":"t"}}`
)

// Original: web/admin/test/campaigns.test.ts (list create, editor actions).
func TestCampaignActions(t *testing.T) {
	saved := map[string]string{campaignSave: campaignDraft}
	runExchanges(t, []exchange{
		{
			name: "creating a draft saves an empty campaign", role: adminauth.Admin, path: "/campaigns?/create",
			form: url.Values{"name": {"  Launch  "}}, replies: saved, status: http.StatusOK,
			json: map[string]any{"action.ok": true, "campaign.id": 4}, sent: map[string]string{campaignSave: `"name":"Launch","content":{}`},
		},
		{
			name: "a blank name never reaches the service", role: adminauth.Admin, path: "/campaigns?/create",
			form: url.Values{"name": {"   "}}, status: http.StatusBadRequest, unsent: []string{campaignSave},
		},
		{
			name: "save sends the parsed draft with its loaded revision", role: adminauth.Admin, path: "/campaigns/4?/save",
			form: url.Values{"revision": {"3"}, "name": {"Launch"}, "content": {campaignContent}}, replies: saved, status: http.StatusOK,
			json: map[string]any{"action.notice": "Draft saved."}, sent: map[string]string{campaignSave: `"id":4,"name":"Launch","revision":3`},
		},
		{
			name: "save refuses a missing revision", role: adminauth.Admin, path: "/campaigns/4?/save",
			form: url.Values{"name": {"Launch"}, "content": {campaignContent}}, status: http.StatusBadRequest, unsent: []string{campaignSave},
		},
		{
			name: "save refuses an unknown locale", role: adminauth.Admin, path: "/campaigns/4?/save",
			form:   url.Values{"revision": {"3"}, "name": {"Launch"}, "content": {`{"xx":{"subject":"","html":"","text":""}}`}},
			status: http.StatusBadRequest, unsent: []string{campaignSave},
		},
		{
			name: "save refuses malformed JSON", role: adminauth.Admin, path: "/campaigns/4?/save",
			form: url.Values{"revision": {"3"}, "name": {"Launch"}, "content": {"{"}}, status: http.StatusBadRequest, unsent: []string{campaignSave},
		},
		{
			name: "save refuses a part that is not text", role: adminauth.Admin, path: "/campaigns/4?/save",
			form:   url.Values{"revision": {"3"}, "name": {"Launch"}, "content": {`{"en":{"subject":1,"html":"","text":""}}`}},
			status: http.StatusBadRequest, unsent: []string{campaignSave},
		},
		{
			name: "the test email goes out for the campaign", role: adminauth.Admin, path: "/campaigns/4?/test",
			replies: map[string]string{campaignTest: `{}`}, form: url.Values{}, status: http.StatusOK,
			json: map[string]any{"action.notice": "Test email sent to your account."},
		},
		{
			name: "a conflict refusal shows a translated notice", role: adminauth.Admin, path: "/campaigns/4?/test",
			replies: map[string]string{campaignTest: `{"error":"raw service text","code":"conflict"}`}, form: url.Values{},
			status: http.StatusOK, json: map[string]any{"action.ok": false, "action.notice": "The campaign state changed. Reload and try again."},
		},
		{
			name: "only owners approve", role: adminauth.Admin, path: "/campaigns/4?/approve",
			form: url.Values{"revision": {"3"}}, status: http.StatusForbidden, unsent: []string{campaignApprove},
		},
		{
			name: "approval carries the reviewed revision", role: adminauth.Owner, path: "/campaigns/4?/approve",
			form: url.Values{"revision": {"3"}}, replies: map[string]string{campaignApprove: campaignDraft}, status: http.StatusOK,
			sent: map[string]string{campaignApprove: `"revision":3`},
		},
		{
			name: "approval refuses a zero revision", role: adminauth.Owner, path: "/campaigns/4?/approve",
			form: url.Values{"revision": {"0"}}, status: http.StatusBadRequest, unsent: []string{campaignApprove},
		},
		{
			name: "approval refuses a missing revision", role: adminauth.Owner, path: "/campaigns/4?/approve",
			form: url.Values{}, status: http.StatusBadRequest, unsent: []string{campaignApprove},
		},
		{
			name: "pause reaches its verb", role: adminauth.Admin, path: "/campaigns/4?/pause", form: url.Values{},
			replies: map[string]string{campaignPause: campaignDraft}, status: http.StatusOK, json: map[string]any{"action.notice": "Campaign paused."},
		},
	})
}
