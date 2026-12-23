// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/admin/tests"
)

func TestSettingsOffersTheBotLinkByRole(t *testing.T) {
	cases := []struct {
		name string
		role adminauth.Role
		link bool
	}{
		{"moderator", adminauth.Moderator, false},
		{"owner", adminauth.Owner, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := admintests.NewRig(t, tc.role, nil)
			body := g.Client.Get("/settings").AssertStatus(http.StatusOK).Body
			if got := strings.Contains(body, "/auth/bot/login"); got != tc.link {
				t.Fatalf("settings bot link present = %v, want %v", got, tc.link)
			}
		})
	}
}

func TestPageLanguageFollowsTheChosenLocale(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Moderator, nil)
	body := g.Client.Get("/login?lang=fr").AssertStatus(http.StatusOK).Body
	if !strings.Contains(body, `<html lang="fr">`) {
		t.Fatalf("login page language is not French:\n%s", body)
	}
}
