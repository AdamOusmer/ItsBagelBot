// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func setOf(items ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[item] = struct{}{}
	}
	return out
}

func fakeSources(target probeTarget) (map[string]struct{}, error) {
	if target.moduleDir == "web/admin" {
		return setOf("internal/utils/", "internal/utils/id.go"), nil
	}
	switch target.pkg {
	case "./app/db/users":
		return setOf("internal/utils/", "internal/utils/id.go", "locales/en/chat/main.json", "locales/embed.go"), nil
	case "./app/projector":
		return setOf("internal/projection/", "internal/projection/feed.go"), nil
	case "./app/gossip":
		return setOf("pkg/policy/weighted/", "pkg/policy/weighted/weighted.go"), nil
	default:
		return nil, nil
	}
}

func failProbe(target probeTarget) (map[string]struct{}, error) {
	return nil, errors.New("unexpected probe: " + target.name)
}

func TestCatalog(t *testing.T) {
	wantGo := []goService{
		{"admin", "app/db/admin", "ItsBagelBot administration data service"},
		{"commands", "app/db/commands", "ItsBagelBot commands data service"},
		{"loyalty", "app/db/loyalty", "ItsBagelBot loyalty data service"},
		{"modules", "app/db/modules", "ItsBagelBot modules data service"},
		{"notifications", "app/db/notifications", "ItsBagelBot notifications data service"},
		{"overlays", "app/db/overlays", "ItsBagelBot overlays data service"},
		{"outgress", "app/twitch/outgress", "ItsBagelBot Twitch egress service"},
		{"projector", "app/projector", "ItsBagelBot settings projection service"},
		{"transactions", "app/db/transactions", "ItsBagelBot transactions data service"},
		{"users", "app/db/users", "ItsBagelBot users data service"},
		{"sesame", "app/twitch/sesame", "ItsBagelBot Twitch event worker (sesame)"},
		{"gossip", "app/gossip", "ItsBagelBot external API gossip service"},
	}
	if !reflect.DeepEqual(goServices, wantGo) {
		t.Fatalf("goServices = %v, want %v", goServices, wantGo)
	}
	wantStandalone := []standaloneImage{
		{Image: "warp", Containerfile: "app/warp/Containerfile", Description: "Cloudflare WARP client for the gossip untrusted-egress sidecar"},
		{Image: "twitch-ingress", Containerfile: "app/twitch/ingress/Containerfile", Description: "ItsBagelBot Twitch ingress service"},
		{Image: "controls-gateway", Containerfile: "app/controls/gateway/Containerfile", Description: "ItsBagelBot TTS overlay gateway"},
		{Image: "console-dashboard", Containerfile: "web/dashboard/Containerfile", Ignorefile: "web/dashboard/Containerfile.ignore", GoModule: "web/dashboard", Description: "ItsBagelBot console dashboard (Go, Inertia)"},
		{Image: "console-admin", Containerfile: "web/admin/Containerfile", Ignorefile: "web/admin/Containerfile.ignore", GoModule: "web/admin", Description: "ItsBagelBot console admin (Go, Inertia)"},
	}
	if !reflect.DeepEqual(standalone, wantStandalone) {
		t.Fatalf("standalone = %v, want %v", standalone, wantStandalone)
	}
	if len(allImageNames) != 17 {
		t.Fatalf("len(allImageNames) = %d, want 17", len(allImageNames))
	}
}

func TestSelectionCases(t *testing.T) {
	goAndConsoles := append(slices.Clone(goNames), consoles...)
	cases := []struct {
		name  string
		paths []string
		want  []string
		probe sourceProbe
	}{
		{"service source", []string{"app/db/users/main.go"}, []string{"users"}, failProbe},
		{"service embed", []string{"app/db/transactions/mail/assets/premium-256.png"}, []string{"transactions"}, failProbe},
		{"service prefix boundary", []string{"app/db/users-extra/main.go"}, []string{}, failProbe},
		{"service tests and notes", []string{"app/db/users/main_test.go", "app/db/users/context.md", "app/db/users/README.md"}, []string{}, failProbe},
		{"test suffix boundary", []string{"app/db/users/main_test.go.bak"}, []string{"users"}, failProbe},
		{"previously excluded Go services", []string{"app/gossip/main.go", "app/twitch/outgress/main.go", "app/twitch/sesame/main.go"}, []string{"outgress", "sesame", "gossip"}, failProbe},
		{"elixir services", []string{"app/twitch/ingress/lib/app.ex", "app/controls/gateway/lib/app.ex"}, elixir, failProbe},
		{"service policies", []string{"app/twitch/ingress/policy/lib/module.ex", "app/controls/gateway/policy/lib/module.ex"}, elixir, failProbe},
		{"warp", []string{"app/warp/Containerfile"}, []string{"warp"}, failProbe},
		{"shared file reaches importers only", []string{"internal/utils/id.go"}, []string{"users", "console-admin"}, fakeSources},
		{"deleted shared file matches by package", []string{"internal/projection/gone.go"}, []string{"projector"}, fakeSources},
		{"deleted policy file matches by package", []string{"pkg/policy/weighted/gone.go"}, []string{"gossip"}, fakeSources},
		{"shared test", []string{"internal/utils/id_test.go"}, []string{}, failProbe},
		{"chat catalog", []string{"locales/en/chat/main.json"}, []string{"users", "console-dashboard", "console-admin"}, fakeSources},
		{"locale manifest", []string{"locales/manifest.json"}, consoles, fakeSources},
		{"locale embed", []string{"locales/embed.go"}, []string{"users"}, fakeSources},
		{"console catalog", []string{"locales/en/console/main.json"}, consoles, failProbe},
		{"website catalog", []string{"locales/en/website/home.json"}, []string{}, failProbe},
		{"shared Elixir", []string{"pkg/elixir/nats/lib/nats.ex", "pkg/elixir/new_relic/lib/nr.ex", "pkg/elixir/cache/lib/cache.ex", "pkg/elixir/cowboy/lib/cowboy.ex", "pkg/elixir/startup/lib/startup.ex"}, elixir, failProbe},
		{"shared Elixir policy", []string{"pkg/elixir/policy/paths.exs"}, elixir, failProbe},
		{"ingress valkey", []string{"pkg/elixir/valkey/lib/valkey.ex"}, []string{"twitch-ingress"}, failProbe},
		{"ingress websocket", []string{"pkg/elixir/websocket/lib/ws.ex"}, []string{"twitch-ingress"}, failProbe},
		{"ingress sift", []string{"pkg/elixir/sift/lib/sift.ex"}, []string{"twitch-ingress"}, failProbe},
		{"unmapped Elixir", []string{"pkg/elixir/other/lib/other.ex"}, []string{}, failProbe},
		{"overlay page", []string{"overlays/kinds/chatbox/page.js"}, []string{"controls-gateway", "console-dashboard"}, failProbe},
		{"brand gif", []string{"brand/motion/gif/symbol/logo-256.gif"}, []string{"controls-gateway", "console-dashboard"}, failProbe},
		{"brand gif wrong size", []string{"brand/motion/gif/symbol/logo-128.gif"}, []string{}, failProbe},
		{"brand symbols", []string{"brand/symbols.go"}, []string{"console-dashboard"}, failProbe},
		{"console shared files", []string{"ui/src/a.tsx", "web/console/a.ts", "web/kit/a.ts", "web/tsconfig.base.json", "web/sorted-readdir.mjs"}, consoles, failProbe},
		{"dashboard only", []string{"web/dashboard/main.go"}, []string{"console-dashboard"}, failProbe},
		{"admin only", []string{"web/admin/main.go"}, []string{"console-admin"}, failProbe},
		{"containerignore", []string{".containerignore"}, goNames, failProbe},
		{"app Containerfile", []string{"app/Containerfile"}, goNames, failProbe},
		{"root go.mod", []string{"go.mod"}, goAndConsoles, failProbe},
		{"root go.sum", []string{"go.sum"}, goAndConsoles, failProbe},
		{"policy go.mod", []string{"pkg/policy/go.mod"}, goAndConsoles, failProbe},
		{"policy go.sum", []string{"pkg/policy/go.sum"}, goAndConsoles, failProbe},
		{"policy package tests", []string{"pkg/policy/weighted/weighted_test.go", "pkg/policy/ranking/exact_test.go"}, []string{}, failProbe},
		{"image go cache action", []string{".github/actions/image-go-cache/action.yml"}, goAndConsoles, failProbe},
		{"workflow", []string{".github/workflows/publish-images.yml"}, allImageNames, failProbe},
		{"selector command", []string{"cmd/images/main.go"}, allImageNames, failProbe},
		{"selector test", []string{"cmd/images/main_test.go"}, []string{}, failProbe},
		{"removed selector paths", []string{".github/scripts/select_images.py", "app/release/cmd/images/main.go"}, []string{}, failProbe},
		{"deploy and docs", []string{"deploy/k8s/users.yaml", "docs/agents/build.md"}, []string{}, failProbe},
		{"unrelated app", []string{"app/release/main.go"}, []string{}, failProbe},
		{"dedupes and preserves order", []string{"web/admin/a.go", "app/db/users/a.go", "app/db/admin/a.go", "app/db/users/b.go"}, []string{"admin", "users", "console-admin"}, failProbe},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectImages(tc.paths, tc.probe)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("selectImages(%v) = %v, want %v", tc.paths, got, tc.want)
			}
		})
	}
}

func TestSharedGo(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"pkg/bus/bus.go", true},
		{"pkg/policy/weighted/weighted.go", true},
		{"pkg/policy/ranking/exact.go", true},
		{"internal/utils/id.go", true},
		{"locales/embed.go", true},
		{"locales/manifest.json", true},
		{"locales/en/chat/main.json", true},
		{"pkg/elixir/nats/mix.exs", false},
		{"pkg/elixir/policy/paths.exs", false},
		{"pkg/policy/go.mod", false},
		{"pkg/policy/go.sum", false},
		{"pkg/bus/bus_test.go", false},
		{"locales/en/console/main.json", false},
		{"cmd/images/main.go", false},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			if got := isSharedGo(tc.path); got != tc.want {
				t.Fatalf("isSharedGo(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestSharedDependenciesProbeAllGoTargets(t *testing.T) {
	var seen []probeTarget
	probe := func(target probeTarget) (map[string]struct{}, error) {
		seen = append(seen, target)
		if target.pkg == "./app/gossip" {
			return setOf("pkg/policy/weighted/"), nil
		}
		return nil, nil
	}
	got, err := selectImages([]string{"pkg/policy/weighted/policy.go"}, probe)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"gossip"}) {
		t.Fatalf("got %v, want [gossip]", got)
	}
	var want []probeTarget
	for _, svc := range goServices {
		want = append(want, probeTarget{svc.name, ".", "./" + svc.pkg})
	}
	want = append(want,
		probeTarget{"console-dashboard", "web/dashboard", "."},
		probeTarget{"console-admin", "web/admin", "."},
	)
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("probed %v, want %v", seen, want)
	}
}

func TestRunChangedFixture(t *testing.T) {
	changed := filepath.Join(t.TempDir(), "changed")
	if err := os.WriteFile(changed, []byte("internal/utils/id.go\r\n\r\npkg/elixir/policy/paths.exs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if err := run([]string{"--changed", changed}, &stdout, &stderr, fakeSources); err != nil {
		t.Fatal(err)
	}
	wantStderr := "Selected images: users, console-admin\nProtected images: twitch-ingress, controls-gateway\n"
	if stderr.String() != wantStderr {
		t.Fatalf("summary = %q, want %q", stderr.String(), wantStderr)
	}
	got := parsePlanOutput(t, stdout.String())
	assertFields(t, got, map[string]string{
		"has-changes":    "true",
		"has-go":         "true",
		"has-standalone": "true",
		"go-packages":    "./app/db/users",
		"go-images":      "users\tItsBagelBot users data service",
		"standalone":     `[{"image":"console-admin","containerfile":"web/admin/Containerfile","ignorefile":"web/admin/Containerfile.ignore","go_module":"web/admin","description":"ItsBagelBot console admin (Go, Inertia)"}]`,
		"images":         `["users","console-admin"]`,
		"protected":      "twitch-ingress,controls-gateway",
	})
}

func TestRunEmptyPlan(t *testing.T) {
	changed := filepath.Join(t.TempDir(), "changed")
	if err := os.WriteFile(changed, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if err := run([]string{"--changed", changed}, &stdout, &stderr, failProbe); err != nil {
		t.Fatal(err)
	}
	wantStderr := "Selected images: none\nProtected images: none\n"
	if stderr.String() != wantStderr {
		t.Fatalf("summary = %q, want %q", stderr.String(), wantStderr)
	}
	assertFields(t, parsePlanOutput(t, stdout.String()), map[string]string{
		"has-changes":    "false",
		"has-go":         "false",
		"has-standalone": "false",
		"go-packages":    "",
		"go-images":      "",
		"standalone":     "[]",
		"images":         "[]",
		"protected":      "none",
	})
}

func TestRunProtectedChanges(t *testing.T) {
	cases := []struct {
		name       string
		content    string
		probe      sourceProbe
		wantStderr string
		want       map[string]string
	}{
		{
			name:       "policy importer only",
			content:    "pkg/policy/weighted/weighted.go\n",
			probe:      fakeSources,
			wantStderr: "Selected images: none\nProtected images: gossip\n",
			want: map[string]string{
				"has-changes":    "false",
				"has-go":         "false",
				"has-standalone": "false",
				"go-packages":    "",
				"go-images":      "",
				"standalone":     "[]",
				"images":         "[]",
				"protected":      "gossip",
			},
		},
		{
			name:       "all protected canonical order",
			content:    "app/controls/gateway/lib/app.ex\napp/gossip/main.go\napp/twitch/ingress/lib/app.ex\napp/twitch/sesame/main.go\napp/twitch/outgress/main.go\n",
			probe:      failProbe,
			wantStderr: "Selected images: none\nProtected images: outgress, sesame, gossip, twitch-ingress, controls-gateway\n",
			want: map[string]string{
				"has-changes":    "false",
				"has-go":         "false",
				"has-standalone": "false",
				"go-packages":    "",
				"go-images":      "",
				"standalone":     "[]",
				"images":         "[]",
				"protected":      "outgress,sesame,gossip,twitch-ingress,controls-gateway",
			},
		},
		{
			name:       "shared overlay splits public and protected",
			content:    "overlays/kinds/chatbox/page.js\n",
			probe:      failProbe,
			wantStderr: "Selected images: console-dashboard\nProtected images: controls-gateway\n",
			want: map[string]string{
				"has-changes":    "true",
				"has-go":         "false",
				"has-standalone": "true",
				"go-packages":    "",
				"go-images":      "",
				"standalone":     `[{"image":"console-dashboard","containerfile":"web/dashboard/Containerfile","ignorefile":"web/dashboard/Containerfile.ignore","go_module":"web/dashboard","description":"ItsBagelBot console dashboard (Go, Inertia)"}]`,
				"images":         `["console-dashboard"]`,
				"protected":      "controls-gateway",
			},
		},
		{
			name:       "policy test ships nothing",
			content:    "pkg/policy/weighted/weighted_test.go\napp/gossip/main_test.go\n",
			probe:      failProbe,
			wantStderr: "Selected images: none\nProtected images: none\n",
			want: map[string]string{
				"has-changes":    "false",
				"has-go":         "false",
				"has-standalone": "false",
				"go-packages":    "",
				"go-images":      "",
				"standalone":     "[]",
				"images":         "[]",
				"protected":      "none",
			},
		},
		{
			name:       "selector command selects all then splits",
			content:    "cmd/images/main.go\n",
			probe:      failProbe,
			wantStderr: "Selected images: admin, commands, loyalty, modules, notifications, overlays, projector, transactions, users, warp, console-dashboard, console-admin\nProtected images: outgress, sesame, gossip, twitch-ingress, controls-gateway\n",
			want:       allPublicPlan(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := filepath.Join(t.TempDir(), "changed")
			if err := os.WriteFile(changed, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr strings.Builder
			if err := run([]string{"--changed", changed}, &stdout, &stderr, tc.probe); err != nil {
				t.Fatal(err)
			}
			if stderr.String() != tc.wantStderr {
				t.Fatalf("summary = %q, want %q", stderr.String(), tc.wantStderr)
			}
			assertFields(t, parsePlanOutput(t, stdout.String()), tc.want)
		})
	}
}

func TestRunManualDispatch(t *testing.T) {
	cases := []struct {
		image      string
		wantStderr string
		want       map[string]string
	}{
		{
			image:      "all",
			wantStderr: "Selected images: admin, commands, loyalty, modules, notifications, overlays, projector, transactions, users, warp, console-dashboard, console-admin\nProtected images: outgress, sesame, gossip, twitch-ingress, controls-gateway\n",
			want:       allPublicPlan(),
		},
		{
			image:      "users",
			wantStderr: "Selected images: users\nProtected images: none\n",
			want: map[string]string{
				"has-changes":    "true",
				"has-go":         "true",
				"has-standalone": "false",
				"go-packages":    "./app/db/users",
				"go-images":      "users\tItsBagelBot users data service",
				"standalone":     "[]",
				"images":         `["users"]`,
				"protected":      "none",
			},
		},
		{
			image:      "warp",
			wantStderr: "Selected images: warp\nProtected images: none\n",
			want: map[string]string{
				"has-changes":    "true",
				"has-go":         "false",
				"has-standalone": "true",
				"go-packages":    "",
				"go-images":      "",
				"standalone":     `[{"image":"warp","containerfile":"app/warp/Containerfile","description":"Cloudflare WARP client for the gossip untrusted-egress sidecar"}]`,
				"images":         `["warp"]`,
				"protected":      "none",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.image, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if err := run([]string{"--image", tc.image}, &stdout, &stderr, failProbe); err != nil {
				t.Fatal(err)
			}
			if stderr.String() != tc.wantStderr {
				t.Fatalf("summary = %q, want %q", stderr.String(), tc.wantStderr)
			}
			assertFields(t, parsePlanOutput(t, stdout.String()), tc.want)
		})
	}
}

func TestRunRejectsProtectedImages(t *testing.T) {
	for _, name := range []string{"gossip", "outgress", "sesame", "twitch-ingress", "controls-gateway"} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			err := run([]string{"--image", name}, &stdout, &stderr, failProbe)
			if err == nil {
				t.Fatalf("run(--image %q) succeeded, want error", name)
			}
			if !strings.Contains(err.Error(), "protected") {
				t.Fatalf("err = %q, want protected mention", err.Error())
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
		})
	}
}

func TestRunRejectsInvalidArgs(t *testing.T) {
	badArgs := [][]string{
		{},
		{"--changed", "a", "--image", "all"},
		{"--changed", "a", "--needs-go"},
		{"--image", "unknown"},
		{"--image", "%s\nPLAN_EOF"},
		{"--image", "all", "extra"},
	}
	for _, args := range badArgs {
		var stdout, stderr strings.Builder
		if err := run(args, &stdout, &stderr, failProbe); err == nil {
			t.Errorf("run(%v) succeeded, want error", args)
		}
		if stdout.Len() != 0 {
			t.Errorf("run(%v) wrote stdout %q", args, stdout.String())
		}
	}
}

func allPublicPlan() map[string]string {
	return map[string]string{
		"has-changes":    "true",
		"has-go":         "true",
		"has-standalone": "true",
		"go-packages":    "./app/db/admin ./app/db/commands ./app/db/loyalty ./app/db/modules ./app/db/notifications ./app/db/overlays ./app/projector ./app/db/transactions ./app/db/users",
		"go-images": strings.Join([]string{
			"admin\tItsBagelBot administration data service",
			"commands\tItsBagelBot commands data service",
			"loyalty\tItsBagelBot loyalty data service",
			"modules\tItsBagelBot modules data service",
			"notifications\tItsBagelBot notifications data service",
			"overlays\tItsBagelBot overlays data service",
			"projector\tItsBagelBot settings projection service",
			"transactions\tItsBagelBot transactions data service",
			"users\tItsBagelBot users data service",
		}, "\n"),
		"standalone": `[{"image":"warp","containerfile":"app/warp/Containerfile","description":"Cloudflare WARP client for the gossip untrusted-egress sidecar"},{"image":"console-dashboard","containerfile":"web/dashboard/Containerfile","ignorefile":"web/dashboard/Containerfile.ignore","go_module":"web/dashboard","description":"ItsBagelBot console dashboard (Go, Inertia)"},{"image":"console-admin","containerfile":"web/admin/Containerfile","ignorefile":"web/admin/Containerfile.ignore","go_module":"web/admin","description":"ItsBagelBot console admin (Go, Inertia)"}]`,
		"images":     `["admin","commands","loyalty","modules","notifications","overlays","projector","transactions","users","warp","console-dashboard","console-admin"]`,
		"protected":  "outgress,sesame,gossip,twitch-ingress,controls-gateway",
	}
}

func TestRunPropagatesProbeError(t *testing.T) {
	changed := filepath.Join(t.TempDir(), "changed")
	if err := os.WriteFile(changed, []byte("pkg/policy/weighted/weighted.go\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if err := run([]string{"--changed", changed}, &stdout, &stderr, failProbe); err == nil {
		t.Fatal("expected probe error")
	}
}

func TestParseSourceLines(t *testing.T) {
	raw := "/repo/internal/utils/\r\n/repo/internal/utils/id.go\n/stdlib/fmt/print.go\n/repo-other/x.go\n"
	got := parseSourceLines(raw, "/repo")
	want := setOf("internal/utils/", "internal/utils/id.go")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseSourceLines = %v, want %v", got, want)
	}
}

func parsePlanOutput(t *testing.T, raw string) map[string]string {
	t.Helper()
	out := map[string]string{}
	lines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		key, ok := strings.CutSuffix(lines[i], "<<PLAN_EOF")
		if !ok {
			t.Fatalf("expected header at line %d, got %q", i, lines[i])
		}
		var body []string
		for i++; i < len(lines) && lines[i] != "PLAN_EOF"; i++ {
			body = append(body, lines[i])
		}
		if i >= len(lines) {
			t.Fatalf("unterminated block for %q", key)
		}
		out[key] = strings.Join(body, "\n")
	}
	return out
}

func assertFields(t *testing.T, got, want map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}
