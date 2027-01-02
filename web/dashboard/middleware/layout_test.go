// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/analytics"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/console/platform/session"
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
		{name: "navigation keeps the cached bell", referer: "http://example.com/settings", refetch: false},
		{name: "reload of the same page refetches it", referer: "http://example.com/billing", refetch: true},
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

func settingsViews(t *testing.T, g *tests.Rig) int64 {
	t.Helper()
	ctx := g.Client.Context()
	if err := g.Svc.Analytics.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	counts, err := pkgvalkey.HashAllInts(ctx, g.Svc.Valkey, analytics.CounterKey(time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	return counts[analytics.Field(analytics.DashboardViews, "settings", "owner")]
}

func TestPageViewsCountVisitsAndNotReloads(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	for name, visit := range map[string]struct {
		referer string
		views   int64
	}{
		"typed address":                {referer: "", views: 1},
		"link from another page":       {referer: "http://example.com/commands", views: 1},
		"link from another site":       {referer: "https://elsewhere.example/settings", views: 1},
		"reload of the page on screen": {referer: "http://example.com/settings", views: 0},
	} {
		before := settingsViews(t, g)
		g.Client.WithHeader("Referer", visit.referer).Get("/settings").AssertOK()
		if got := settingsViews(t, g) - before; got != visit.views {
			t.Errorf("%s counted %d views, want %d", name, got, visit.views)
		}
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

func TestHelperPagesDescribeTheManagedBoard(t *testing.T) {
	const quotes = `{"modules":[{"name":"quotes","is_enabled":%t}]}`
	plans := map[bool]string{true: `{"status":"paid","active":true}`, false: `{"status":"free","active":true}`}
	for name, board := range map[string]bool{
		"premium board with quotes on, free helper with quotes off": true,
		"free board with quotes off, premium helper with quotes on": false,
	} {
		t.Run(name, func(t *testing.T) {
			rig := tests.NewDelegateRig(t, func(s *session.Session) { s.Sections = []string{"channelpoints"} })
			byAccount := func(boardReply, helperReply string) func([]byte) string {
				return func(body []byte) string {
					if strings.Contains(string(body), rig.OwnerID) {
						return boardReply
					}
					return helperReply
				}
			}
			state := rig.Svc.Config.Subjects.Dashboard + ".state_get"
			rig.AnswerFunc(t, state, byAccount(tests.WithConsent(t, plans[board]), tests.WithConsent(t, plans[!board])))
			rig.AnswerFunc(t, rig.Svc.Config.Subjects.Projector+".modules.get", byAccount(fmt.Sprintf(quotes, board), fmt.Sprintf(quotes, !board)))

			rig.Client.Get("/channelpoints").AssertOK().AssertProp("isPremium", board).AssertProp("moduleFlags.quotes", board)
			if reads := rig.Seen(state); len(reads) != 2 {
				t.Fatalf("expected one plan read for the helper and one for the board: %v", reads)
			}
		})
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
