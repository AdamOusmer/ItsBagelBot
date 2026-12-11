// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"go.laravel.com/config"

	"ItsBagelBot/web/dashboard/services"
)

func TestAssertConfigSane(t *testing.T) {
	good := map[string]string{"ORIGIN": "https://dash.example", "TWITCH_REDIRECT_URI": "https://dash.example/auth/callback"}
	cases := []struct {
		name   string
		change map[string]string
		wantOK bool
	}{
		{"valid", nil, true},
		{"localhost over http", map[string]string{"ORIGIN": "http://localhost:8000", "TWITCH_REDIRECT_URI": "http://localhost:8000/auth/callback"}, true},
		{"origin with path", map[string]string{"ORIGIN": "https://dash.example/app"}, false},
		{"callback on another origin", map[string]string{"TWITCH_REDIRECT_URI": "https://evil.example/auth/callback"}, false},
		{"callback on another path", map[string]string{"TWITCH_REDIRECT_URI": "https://dash.example/cb"}, false},
		{"callback missing", map[string]string{"TWITCH_REDIRECT_URI": ""}, false},
		{"checkout over http", map[string]string{"TEBEX_CANCEL_URL": "http://shop.example"}, false},
		{"capacity zero", map[string]string{"DASHBOARD_L1_CACHE_CAPACITY": "0"}, false},
		{"capacity text", map[string]string{"DASHBOARD_L1_CACHE_CAPACITY": "many"}, false},
	}
	for _, c := range cases {
		values := map[string]string{}
		for k, v := range good {
			values[k] = v
		}
		for k, v := range c.change {
			values[k] = v
		}
		err := services.AssertConfigSane(config.NewEnv(values))
		if (err == nil) != c.wantOK {
			t.Errorf("%s: err = %v, wantOK %v", c.name, err, c.wantOK)
		}
	}
}
