// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"maps"
	"testing"

	"go.laravel.com/config"

	"ItsBagelBot/web/laravel-admin/services"
)

func TestAssertConfigSane(t *testing.T) {
	good := map[string]string{
		"ORIGIN":                  "https://admin.example.com",
		"TWITCH_REDIRECT_URI":     "https://admin.example.com/auth/callback",
		"DASHBOARD_PUBLIC_ORIGIN": "https://dash.example.com",
	}
	cases := []struct {
		name   string
		change map[string]string
		valid  bool
	}{
		{"complete", nil, true},
		{"missing origin", map[string]string{"ORIGIN": ""}, false},
		{"origin with path", map[string]string{"ORIGIN": "https://admin.example.com/x"}, false},
		{"wrong callback path", map[string]string{"TWITCH_REDIRECT_URI": "https://admin.example.com/cb"}, false},
		{"wrong callback origin", map[string]string{"TWITCH_REDIRECT_URI": "https://other.example.com/auth/callback"}, false},
		{"missing dashboard origin", map[string]string{"DASHBOARD_PUBLIC_ORIGIN": ""}, false},
		{"bot callback ok", map[string]string{"BOT_REDIRECT_URI": "https://admin.example.com/auth/bot/callback"}, true},
		{"bot callback wrong path", map[string]string{"BOT_REDIRECT_URI": "https://admin.example.com/auth/callback"}, false},
		{"capacity not a number", map[string]string{"ADMIN_L1_CACHE_CAPACITY": "many"}, false},
		{"capacity zero", map[string]string{"ADMIN_L1_CACHE_CAPACITY": "0"}, false},
	}
	for _, c := range cases {
		vars := maps.Clone(good)
		maps.Copy(vars, c.change)
		err := services.AssertConfigSane(config.NewEnv(vars))
		if (err == nil) != c.valid {
			t.Errorf("%s: err = %v, want valid = %v", c.name, err, c.valid)
		}
	}
}
