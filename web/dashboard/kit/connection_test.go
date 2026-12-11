// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit_test

import (
	"encoding/json"
	"testing"

	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/web/dashboard/kit"
)

func base(patch func(*kit.ConnSignals)) kit.ConnSignals {
	s := kit.ConnSignals{Grant: kit.Known(true), Active: kit.Known(true), Status: "vip", Sub: kit.SubOK}
	if patch != nil {
		patch(&s)
	}
	return s
}

func withLifecycle(patch func(*lifecycle.State)) func(*kit.ConnSignals) {
	return func(s *kit.ConnSignals) {
		l := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Blocked, ChatRestriction: lifecycle.RestrictionBanned, GrantHealth: lifecycle.GrantMissing}
		patch(&l)
		s.Lifecycle = &l
	}
}

func TestConnectionUIKinds(t *testing.T) {
	cases := []struct {
		name  string
		patch func(*kit.ConnSignals)
		want  kit.ConnKind
	}{
		{"online", nil, kit.ConnOnline},
		{"pending is connecting", func(s *kit.ConnSignals) { s.Sub = kit.SubPending }, kit.ConnConnecting},
		{"unenrolled is connecting", func(s *kit.ConnSignals) { s.Sub = kit.SubUnenrolled }, kit.ConnConnecting},
		{"failing is degraded", func(s *kit.ConnSignals) { s.Sub = kit.SubFailing }, kit.ConnDegraded},
		{"unknown sub", func(s *kit.ConnSignals) { s.Sub = kit.SubUnknown }, kit.ConnSubUnknown},
		{"revoked", func(s *kit.ConnSignals) { s.Sub = kit.SubRevoked }, kit.ConnReauthRequired},
		{"chat banned", func(s *kit.ConnSignals) { s.Sub = kit.SubChatBanned }, kit.ConnBotBanned},
		{"revoked outranks inactive", func(s *kit.ConnSignals) { s.Active = kit.Known(false); s.Sub = kit.SubRevoked }, kit.ConnReauthRequired},
		{"chat ban outranks inactive", func(s *kit.ConnSignals) { s.Active = kit.Known(false); s.Sub = kit.SubChatBanned }, kit.ConnBotBanned},
		{"unenrolled inactive is disabled", func(s *kit.ConnSignals) { s.Active = kit.Known(false); s.Sub = kit.SubUnenrolled }, kit.ConnDisabled},
		{"no grant", func(s *kit.ConnSignals) { s.Grant = kit.Known(false) }, kit.ConnAuthRequired},
		{"inactive", func(s *kit.ConnSignals) { s.Active = kit.Known(false) }, kit.ConnDisabled},
		{"unknown grant", func(s *kit.ConnSignals) { s.Grant = kit.Tri{} }, kit.ConnUnavailable},
		{"unknown active", func(s *kit.ConnSignals) { s.Active = kit.Tri{} }, kit.ConnUnavailable},
		{"lifecycle ban outranks missing grant", withLifecycle(func(*lifecycle.State) {}), kit.ConnBotBanned},
		{"lifecycle disabled", withLifecycle(func(l *lifecycle.State) { l.DesiredEnabled = false }), kit.ConnDisabled},
		{"lifecycle dormant", withLifecycle(func(l *lifecycle.State) {
			l.ChatRestriction, l.GrantHealth, l.RuntimeState = lifecycle.RestrictionNone, lifecycle.GrantHealthy, lifecycle.Dormant
		}), kit.ConnDormant},
		{"lifecycle recovering", withLifecycle(func(l *lifecycle.State) {
			l.ChatRestriction, l.RuntimeState = lifecycle.RestrictionNone, lifecycle.Recovering
		}), kit.ConnRecovering},
		{"lifecycle version 2", withLifecycle(func(l *lifecycle.State) { l.Version = 2 }), kit.ConnUnavailable},
		{"active lifecycle outranks inactive flag", withLifecycle(func(l *lifecycle.State) {
			l.ChatRestriction, l.GrantHealth, l.RuntimeState = lifecycle.RestrictionNone, lifecycle.GrantHealthy, lifecycle.Active
		}), kit.ConnOnline},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := kit.ConnectionUI(base(c.patch)).Kind; got != c.want {
				t.Errorf("kind = %s, want %s", got, c.want)
			}
		})
	}
}

var connectionFlagCases = []struct {
	name  string
	patch func(*kit.ConnSignals)
	check func(kit.ConnUI) bool
}{
	{"online is live", nil, func(u kit.ConnUI) bool { return u.Live && !u.ShowEnable }},
	{"pending cannot be managed", func(s *kit.ConnSignals) { s.Sub = kit.SubPending }, func(u kit.ConnUI) bool { return !u.CanManage }},
	{"inactive shows enable", func(s *kit.ConnSignals) { s.Active = kit.Known(false) }, func(u kit.ConnUI) bool { return u.ShowEnable && !u.CanManage }},
	{"revoked shows connect", func(s *kit.ConnSignals) { s.Sub = kit.SubRevoked }, func(u kit.ConnUI) bool { return u.ShowConnect && !u.CanRetry }},
	{"unavailable can retry", func(s *kit.ConnSignals) { s.Active = kit.Tri{} }, func(u kit.ConnUI) bool { return u.CanRetry && !u.Live }},
	{"ban retained while disabled", withLifecycle(func(l *lifecycle.State) { l.DesiredEnabled = false }), func(u kit.ConnUI) bool { return u.RetainedBan && u.ShowEnable }},
	{"ban repairs", withLifecycle(func(*lifecycle.State) {}), func(u kit.ConnUI) bool { return u.VerifyRepair && !u.AutomaticRecovery }},
	{"healthy listeners promise recovery", withLifecycle(func(l *lifecycle.State) { l.ControlListenersHealthy = true }), func(u kit.ConnUI) bool { return u.AutomaticRecovery }},
	{"disabled drops the recovery promise", withLifecycle(func(l *lifecycle.State) { l.ControlListenersHealthy, l.DesiredEnabled = true, false }), func(u kit.ConnUI) bool { return !u.AutomaticRecovery }},
}

func TestConnectionUIFlags(t *testing.T) {
	for _, c := range connectionFlagCases {
		t.Run(c.name, func(t *testing.T) {
			if ui := kit.ConnectionUI(base(c.patch)); !c.check(ui) {
				t.Errorf("unexpected ui %+v", ui)
			}
		})
	}
}

func TestTriMarshals(t *testing.T) {
	got, err := json.Marshal([]kit.Tri{kit.Known(true), kit.Known(false), {}})
	if err != nil || string(got) != `[true,false,"unknown"]` {
		t.Errorf("got %s, %v", got, err)
	}
}
