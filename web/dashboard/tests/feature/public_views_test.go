// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

const (
	queueHost    = "https://queue.itsbagelbot.com"
	edgeShellTag = "dashboard-edge-shell"
)

func inertiaVersion(client *laraveltest.Client) string {
	return client.WithHeader("X-Inertia", "true").Get("/not-found").Header.Get("X-Inertia-Version")
}

type publicPage struct {
	name        string
	path        string
	view        string
	page        string
	title       string
	description string
	canonical   string
	hooks       []string
}

var publicPages = []publicPage{
	{
		name: "login", path: "/login", view: "public.login", page: "login",
		title: "Sign in - ItsBagelBot", canonical: "https://dashboard.itsbagelbot.com/login",
		hooks: []string{`class="bb-studio-hero login-hero"`, "bb-brand--gradient", `class="aurora"`, `data-bolota="oven_fresh"`, `data-bolota="sesame_742"`, `data-bolota="mirafox"`},
	},
	{
		name: "stats", path: "/stats", view: "public.stats", page: "stats",
		canonical: "https://stats.itsbagelbot.com/",
		hooks:     []string{`id="page-config"`, "data-stats-banner", `data-stat="messages"`, `data-stat="events"`, "data-rank-by", `data-board="traffic"`, `data-board="feed"`, "data-crew", "<template data-row-template>"},
	},
}

func TestPublicPagesRenderTheSharedShell(t *testing.T) {
	for _, c := range publicPages {
		t.Run(c.name, func(t *testing.T) {
			res := tests.New(t).Get(c.path).AssertOK().AssertViewIs(c.view)
			res.AssertSee(`<body class="bb-entrance-slide" data-page="` + c.page + `">`)
			res.AssertMetaMissing("csrf-token").AssertMetaMissing("robots")
			res.AssertLink("canonical", c.canonical).AssertMeta("og:url", c.canonical)
			res.AssertMeta("og:site_name", "ItsBagelBot").AssertMeta("twitter:card", "summary_large_image")
			if c.title != "" {
				res.AssertTitle(c.title)
			}
			for _, hook := range append([]string{"bb-nav", "bb-reading-progress", `src="/brand/v2/logo.png"`, `href="/brand/v2/site.webmanifest"`}, c.hooks...) {
				res.AssertSee(hook)
			}
			res.AssertDontSee(`src="/logo.png"`)
			if got := res.Header.Get("Set-Cookie"); got != "" {
				t.Fatalf("a public page must not set a cookie, got %q", got)
			}
			if got := res.Header.Get("Cache-Tag"); !strings.Contains(got, edgeShellTag) {
				t.Fatalf("Cache-Tag = %q, want %q", got, edgeShellTag)
			}
			if got := res.Header.Get("Vary"); !strings.Contains(got, "Accept-Language") {
				t.Fatalf("Vary = %q, want Accept-Language", got)
			}
		})
	}
}

func TestLoginFooterIsHiddenAndOtherPagesKeepIt(t *testing.T) {
	cases := []struct {
		path   string
		footer bool
	}{
		{"/login", false},
		{"/stats", true},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			body := tests.New(t).Get(c.path).AssertOK().Body
			if got := strings.Contains(body, `class="reveal-in"`); got != c.footer {
				t.Fatalf("footer present = %t, want %t", got, c.footer)
			}
		})
	}
}

func TestLoginNoticesAndCallToActionFollowTheQuery(t *testing.T) {
	const manageURL = "https://manage.example/cancel"
	cases := []struct {
		name      string
		query     string
		cancelURL string
		see       string
		cached    bool
		notSee    string
	}{
		{name: "plain", query: "", see: `href="/auth/login"`, cached: true, notSee: "bb-alert--danger"},
		{name: "known notice", query: "?e=banned", see: "bb-alert--danger"},
		{name: "unknown notice is ignored", query: "?e=nope", see: `href="/auth/login"`, notSee: "bb-alert--danger"},
		{name: "next is carried", query: "?next=%2Fbilling", see: `href="/auth/login?next=%2Fbilling"`},
		{name: "a banned account is told where a subscription ends", query: "?e=banned", see: "until you cancel it on Tebex", notSee: "Manage subscription"},
		{name: "a banned account can open subscription management", query: "?e=banned", cancelURL: manageURL, see: `href="` + manageURL + `"`, notSee: "Back to itsbagelbot.com"},
		{name: "other notices keep the way back", query: "?e=retry", cancelURL: manageURL, see: "Back to itsbagelbot.com", notSee: manageURL},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TEBEX_CANCEL_URL", c.cancelURL)
			res := tests.New(t).Get("/login" + c.query).AssertOK().AssertSee(c.see)
			if c.notSee != "" {
				res.AssertDontSee(c.notSee)
			}
			if got := res.Header.Get("CDN-Cache-Control") != ""; got != c.cached {
				t.Fatalf("edge cached = %t, want %t", got, c.cached)
			}
		})
	}
}

var publicLocales = []string{"de", "en", "es", "fr", "it", "pt-br", "ru"}

func TestPublicPagesRenderInEveryLocale(t *testing.T) {
	rawKeys := []string{"login.cta", "login.title1", "public.nav.cta", "public.footer.note", "stats.pageHeadline", "public.pager.label", "lang.switchAria"}
	for _, path := range []string{"/login", "/stats"} {
		for _, locale := range publicLocales {
			t.Run(path+"/"+locale, func(t *testing.T) {
				body := tests.New(t).Get(path + "?lang=" + locale).AssertOK().AssertSee(`<html lang="` + locale + `">`).Body
				for _, key := range rawKeys {
					if strings.Contains(body, ">"+key+"<") || strings.Contains(body, `"`+key+`"`) {
						t.Fatalf("%s rendered the raw key %q", locale, key)
					}
				}
			})
		}
	}
}

const queueModules = `{"user_id":"42","modules":[{"name":"queue","is_enabled":true},{"name":"songqueue","is_enabled":true}]}`

type boardPageCase struct {
	name      string
	path      string
	view      string
	page      string
	canonical string
	hooks     []string
}

var boardPageCases = []boardPageCase{
	{
		name: "viewer queue", path: "/queue/somechannel", view: "public.queue", page: "queue",
		canonical: "https://queue.itsbagelbot.com/somechannel",
		hooks:     []string{"data-queue-board", `data-poll-url="/queue/somechannel/data"`, `data-login="somechannel"`, "data-board-table", "data-board-empty", "data-board-search", `data-field="next-value"`, `data-field="count-value"`, `data-field="status-line"`},
	},
	{
		name: "song requests", path: "/sr/somechannel", view: "public.songqueue", page: "songqueue",
		canonical: "https://queue.itsbagelbot.com/sr/somechannel",
		hooks:     []string{"data-queue-board", `data-poll-url="/sr/somechannel/data"`, "<template data-row-template>", `id="page-config"`},
	},
}

func TestBoardPagesRenderHeadSchemaAndHooks(t *testing.T) {
	for _, c := range boardPageCases {
		t.Run(c.name, func(t *testing.T) {
			client, conn := tests.NewWithNATS(t)
			svc := services.From(client.Context())
			replies := consoletest.NewReplies(conn)
			replies.Answer(t, svc.Config.Subjects.Dashboard+".login_resolve", `{"user_id":"42","username":"somechannel"}`)
			replies.Answer(t, svc.Config.Subjects.Dashboard+".state_get", tests.WithConsent(t, stateWith(false)))
			replies.Answer(t, svc.Config.Subjects.Projector+".modules.get", queueModules)
			res := client.Get(queueHost + c.path).AssertOK().AssertViewIs(c.view)
			res.AssertSee(`data-page="` + c.page + `"`).AssertSchema("WebPage")
			res.AssertLink("canonical", c.canonical).AssertMeta("og:url", c.canonical).AssertMetaMissing("robots")
			for _, hook := range c.hooks {
				res.AssertSee(hook)
			}
			if got := res.Header.Get("Set-Cookie"); got != "" {
				t.Fatalf("a public page must not set a cookie, got %q", got)
			}
		})
	}
}

func TestCommandsPageRendersTheDirectoryHooks(t *testing.T) {
	client, conn := tests.NewWithNATS(t)
	svc := services.From(client.Context())
	replies := consoletest.NewReplies(conn)
	replies.Answer(t, svc.Config.Subjects.Dashboard+".login_resolve", `{"user_id":"42","username":"somechannel"}`)
	replies.Answer(t, svc.Config.Subjects.Dashboard+".state_get", tests.WithConsent(t, stateWith(false)))
	replies.Answer(t, svc.Config.Subjects.Projector+".modules.get", `{"user_id":"42","modules":[]}`)
	replies.Answer(t, svc.Config.Subjects.Projector+".commands.get", `{"user_id":"42","commands":[{"name":"hello","response":"hi","is_active":true,"perm":"everyone"}]}`)
	res := client.Get(commandsHost + "/user/somechannel").AssertOK().AssertViewIs("public.commands")
	res.AssertSee(`data-page="commands"`).AssertLink("canonical", commandsHost+"/user/somechannel")
	for _, hook := range []string{`id="page-config"`, "data-commands-search", "data-commands-filter", "data-list-heading", `data-group`, `id="group-custom"`, `data-kind="custom"`, `data-search="!hello  hi `, `data-empty="none"`, `data-empty="match"`, "data-commands-side"} {
		res.AssertSee(hook)
	}
}
