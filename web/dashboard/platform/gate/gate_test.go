// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gate_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
)

func TestDelegateCanOpen(t *testing.T) {
	govee, _ := catalog.Module("govee")
	quotes, _ := catalog.Module("quotes")
	triggers, _ := catalog.Module("triggers")
	owner := &session.Session{}
	delegate := func(sections ...string) *session.Session {
		return &session.Session{DelegateOf: "9", Sections: sections}
	}
	cases := []struct {
		name string
		def  catalog.ModuleDef
		s    *session.Session
		want bool
	}{
		{"nil session", govee, nil, true},
		{"owner", govee, owner, true},
		{"delegate with modules", govee, delegate("modules"), true},
		{"delegate without", govee, delegate("commands"), false},
		{"quotes via commands", quotes, delegate("commands"), true},
		{"module without href is open", triggers, delegate("billing"), true},
	}
	for _, c := range cases {
		if got := gate.DelegateCanOpen(c.def, c.s); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestGateRedirects(t *testing.T) {
	delegate := &session.Session{DelegateOf: "9", Sections: []string{"commands"}}
	if res := gate.GateSection(delegate, "modules"); res == nil || res.Status != http.StatusFound {
		t.Errorf("ungranted section did not redirect: %+v", res)
	}
	if res := gate.GateSection(delegate, "commands"); res != nil {
		t.Error("granted section redirected")
	}
	if res := gate.GateSection(&session.Session{}, "modules"); res != nil {
		t.Error("owner redirected")
	}
	if res := gate.GateModulePage(delegate, "nope"); res == nil {
		t.Error("unknown module did not redirect")
	}
	if res := gate.GateModulePage(delegate, "govee"); res == nil {
		t.Error("ungranted module did not redirect")
	}
}
