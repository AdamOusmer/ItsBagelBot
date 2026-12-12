// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"ItsBagelBot/web/dashboard/tests"
)

type inertiaPage struct {
	Props         map[string]any            `json:"props"`
	DeferredProps map[string][]string       `json:"deferredProps"`
	OnceProps     map[string]map[string]any `json:"onceProps"`
}

func (p inertiaPage) defers(prop string) bool {
	for _, group := range p.DeferredProps {
		if slices.Contains(group, prop) {
			return true
		}
	}
	return false
}

func TestBellStaysCachedAcrossNavigationAndRefreshesOnReload(t *testing.T) {
	cases := []struct {
		name    string
		referer string
		refetch bool
	}{
		{name: "navigation keeps the cached bell", referer: "http://localhost/settings", refetch: false},
		{name: "reload of the same page refetches it", referer: "http://localhost/billing", refetch: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.AnswerState(t, `{"status":"free","active":true}`)
			g.Answer(t, "rpc.transactions.giveaways.mine", `{}`)
			visit := g.Client.WithHeader("X-Inertia", "true")
			version := visit.Get("/billing").Header.Get("X-Inertia-Version")
			res := visit.WithHeader("X-Inertia-Version", version).WithHeader("X-Inertia-Except-Once-Props", "bell").
				WithHeader("Referer", c.referer).Get("/billing").AssertOK()
			var page inertiaPage
			if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
				t.Fatalf("inertia body: %v: %s", err, res.Body)
			}
			if _, once := page.OnceProps["bell"]; !once {
				t.Fatalf("bell is not a once prop: %s", res.Body)
			}
			if page.defers("bell") != c.refetch {
				t.Fatalf("bell deferred = %v, want %v: %s", page.defers("bell"), c.refetch, res.Body)
			}
		})
	}
}

func TestModuleFlagsReloadSkipsDelegationLookup(t *testing.T) {
	rig := tests.NewRig(t, nil)
	rig.AnswerState(t, `{"status":"free","active":true}`)
	rig.Answer(t, "rpc.transactions.giveaways.mine", `{}`)
	access := rig.Svc.Config.Subjects.Delegation + ".access"
	rig.Answer(t, access, `{"grants":[]}`)
	visit := rig.Client.WithHeader("X-Inertia", "true")
	version := visit.Get("/billing").Header.Get("X-Inertia-Version")
	before := len(rig.Seen(access))
	rig.Svc.Fabric.Cache.Clear()
	res := visit.WithHeader("X-Inertia-Version", version).
		WithHeader("X-Inertia-Partial-Component", "Billing").
		WithHeader("X-Inertia-Partial-Data", "moduleFlags").
		Get("/billing").AssertOK()
	var page inertiaPage
	if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
		t.Fatal(err)
	}
	if page.Props["moduleFlags"] == nil || len(rig.Seen(access)) != before {
		t.Fatal("expected module flags without a delegation lookup")
	}
}

func TestFullVisitOverlapsNavigationReads(t *testing.T) {
	rig := tests.NewRig(t, nil)
	rig.AnswerState(t, `{"status":"free","active":true}`)
	rig.Answer(t, "rpc.transactions.giveaways.mine", `{}`)
	visit := rig.Client.WithHeader("X-Inertia", "true")
	version := visit.Get("/billing").Header.Get("X-Inertia-Version")
	rig.Svc.Fabric.Cache.Clear()

	access, modules := make(chan struct{}, 1), make(chan struct{}, 1)
	rig.AnswerFunc(t, rig.Svc.Config.Subjects.Delegation+".access", overlappingReply(t, access, modules))
	rig.AnswerFunc(t, rig.Svc.Config.Subjects.Projector+".modules.get", overlappingReply(t, modules, access))
	visit.WithHeader("X-Inertia-Version", version).Get("/billing").AssertOK()
	if len(rig.Seen(rig.Svc.Config.Subjects.Delegation+".access")) != 1 {
		t.Fatal("expected one delegation lookup")
	}
}

func overlappingReply(t *testing.T, started, peer chan struct{}) func([]byte) string {
	t.Helper()
	return func([]byte) string {
		started <- struct{}{}
		select {
		case <-peer:
		case <-time.After(time.Second):
			t.Error("navigation read blocked waiting for its peer")
		}
		return "{}"
	}
}
