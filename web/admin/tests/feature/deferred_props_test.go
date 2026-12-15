// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/admin/tests"
)

type deferredPage struct {
	name      string
	path      string
	component string
	prop      string
	subject   string
	reply     string
}

var deferredPages = []deferredPage{
	{"audit first page", "/audit", "Admin/Audit", "firstPage", auditList, `{"entries":[],"page":1,"page_size":15,"max_pages":25,"has_more":false}`},
	{"staff roster", "/staff", "Admin/Staff", "roster", "rpc.admin.user.auth.list", `{"admins":[]}`},
}

func TestDeferredPropsLoadOnPartialReload(t *testing.T) {
	for _, c := range deferredPages {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Owner, nil)
			g.Answer(t, c.subject, c.reply)
			page := g.Client.Get(c.path).AssertInertia(c.component).AssertDeferred(c.prop)
			if got := len(g.Seen(c.subject)); got != 0 {
				t.Fatalf("first render read %s %d times, want 0", c.subject, got)
			}
			page.ReloadOnly(c.prop)
			if got := len(g.Seen(c.subject)); got != 1 {
				t.Fatalf("partial reload of %s read %s %d times, want 1", c.prop, c.subject, got)
			}
		})
	}
}

func TestAdminRefreshReadsCurrentLiveCountWithoutLoadingOtherPanels(t *testing.T) {
	g := admintests.NewRig(t, adminauth.Owner, nil)
	g.Answer(t, liveList, `{"ids":[10,20]}`)
	g.Answer(t, userList, `{"total":1}`)
	page := g.Client.Get("/").AssertInertia("Admin/Overview").AssertDeferred("liveCount")
	for i := 1; i <= 2; i++ {
		page.ReloadOnly("liveCount")
		if got := len(g.Seen(liveList)); got != i {
			t.Fatalf("live reads=%d want %d", got, i)
		}
	}
	assertUnsent(t, g, userEnrollment)
}
