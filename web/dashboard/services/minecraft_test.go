// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

func TestLinkedUUIDKeepsOnlyCanonicalUUIDs(t *testing.T) {
	const undashed = "deadbeefdeadbeefdeadbeefdeadbeef"
	cases := []struct{ name, input, want string }{
		{"undashed spelling", undashed, undashed},
		{"dashed uppercase spelling", "DEADBEEF-DEAD-BEEF-DEAD-BEEFDEADBEEF", undashed},
		{"username", "Technoblade", ""},
		{"short hex", "deadbeef", ""},
	}
	g := tests.NewRig(t, nil)
	urchin, _ := catalog.Module(catalog.ModUrchin)
	req := services.LinkedUUIDRequest{UserID: g.UID, Premium: func() bool { return false }}
	for _, tc := range cases {
		config := g.Svc.AttachLinkedUUID(g.Client.Context(), urchin, map[string]string{"account": tc.input}, req)
		if got := config["accountUuid"]; got != tc.want {
			t.Fatalf("%s: got %q", tc.name, got)
		}
	}
}

func TestParseGroupLightsKeepsDistinctLights(t *testing.T) {
	lights, ok := services.ParseGroupLights(`[{"device":"AA","sku":"H1","name":"Desk"},{"device":"BB","sku":"H2","name":"Lamp"}]`)
	if !ok || len(lights) != 2 {
		t.Fatalf("got %v %v", lights, ok)
	}
	if _, ok := services.ParseGroupLights(`[{"device":"AA","sku":"H1"},{"device":"AA","sku":"H1"}]`); ok {
		t.Fatal("one distinct light is not a group")
	}
}
