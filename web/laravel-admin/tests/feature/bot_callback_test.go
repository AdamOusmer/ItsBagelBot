// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

// Original: web/admin/test/bot-callback.test.ts. Only the paths that never reach Twitch are reachable here.
func TestBotOAuthRefusals(t *testing.T) {
	cases := []struct {
		name, path string
		env        map[string]string
		want       string
	}{
		{"login without a configured bot id", "/auth/bot/login", map[string]string{"TWITCH_BOT_USER_ID": ""}, "/auth/bot/done?e=config"},
		{"callback without the state cookies", "/auth/bot/callback?code=code&state=state", map[string]string{"TWITCH_BOT_USER_ID": "configured-bot"}, "/auth/bot/done?e=state"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := admintests.New(t, laraveltest.Env(tc.env)).WithoutRedirects()
			client.Get(tc.path).AssertStatus(http.StatusFound).AssertRedirect(tc.want)
		})
	}
}
