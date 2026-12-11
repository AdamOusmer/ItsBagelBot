// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"go.laravel.com/config"

	"ItsBagelBot/web/dashboard/services"
)

func TestReplayReadsTheDeployedNewRelicKeys(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"NR_ACCOUNT_ID":             "3823179",
		"NR_BROWSER_APPLICATION_ID": "1103570298",
		"NR_BROWSER_LICENSE_KEY":    "NRJS-test",
	})
	got := services.LoadConfig(env).Replay
	want := services.ReplayApp{AccountID: "3823179", ApplicationID: "1103570298", LicenseKey: "NRJS-test"}
	if got != want || !got.Configured() {
		t.Fatalf("replay = %+v, want %+v configured", got, want)
	}
}
