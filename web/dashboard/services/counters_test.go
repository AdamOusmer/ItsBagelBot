// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

func countersServices(t *testing.T) (*services.Services, func(subject string, replies ...string)) {
	t.Helper()
	nc := bustest.NATS(t)
	client := rpc.NewClient(nc)
	svc := &services.Services{
		Log:    zap.NewNop(),
		RPC:    client,
		Fabric: fabric.New(100, "test", client, fabric.DashboardScopes()),
		Config: services.Config{Subjects: services.Subjects{
			Loyalty: "t.loyalty", Modules: "t.modules", Projector: "t.projector", OutgressRPC: "t.outgress",
		}},
	}
	return svc, func(subject string, replies ...string) { bustest.Respond(t, nc, subject, replies...) }
}

func testProjection(t *testing.T) *projection.Store {
	t.Helper()
	address := os.Getenv("VALKEY_TEST_ADDR")
	if address == "" {
		t.Skip("VALKEY_TEST_ADDR is not set")
	}
	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{address}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return projection.NewStore(client)
}

func TestRenamingACounterAnswersByTheReply(t *testing.T) {
	cases := []struct {
		name      string
		reply     string
		found     bool
		failsWith int
	}{
		{"a counter another session removed", `{"found":false}`, false, 0},
		{"a counter that exists", `{"found":true}`, true, 0},
		{"a refusal", `{"error":"gone","code":"not_found"}`, false, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, respond := countersServices(t)
			respond("t.loyalty.counter.rename", c.reply)
			found, err := svc.RenameCounter(context.Background(), "7", "deaths", "falls")
			if c.failsWith != 0 && rpc.ClientStatus(err) != c.failsWith {
				t.Fatalf("status %d, want %d (%v)", rpc.ClientStatus(err), c.failsWith, err)
			}
			if found != c.found {
				t.Fatalf("found %v, want %v", found, c.found)
			}
		})
	}
}

func TestNoAnswerFromTheServiceIsABadGateway(t *testing.T) {
	svc, _ := countersServices(t)
	_, err := svc.RenameCounter(context.Background(), "7", "deaths", "falls")
	if err == nil || rpc.ClientStatus(err) != http.StatusBadGateway {
		t.Fatalf("err %v status %d", err, rpc.ClientStatus(err))
	}
}

func TestListCountersFormatsValuesAndRejectsNegatives(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  []services.CounterDef
		fails bool
	}{
		{"scopes and values", `{"counters":[{"name":"deaths","scope":"viewer","value":"12"},{"name":"odd","scope":"nope","value":"0"}]}`,
			[]services.CounterDef{{Name: "deaths", Scope: services.ScopeViewer, Value: "12"}, {Name: "odd", Scope: services.ScopeChannel, Value: "0"}}, false},
		{"no counters", `{}`, []services.CounterDef{}, false},
		{"negative value", `{"counters":[{"name":"deaths","scope":"channel","value":"-1"}]}`, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, respond := countersServices(t)
			respond("t.loyalty.counter.list", c.reply)
			got, err := svc.ListCounters(context.Background(), "7")
			if (err != nil) != c.fails {
				t.Fatalf("err %v, fails %v", err, c.fails)
			}
			if gotJSON, wantJSON := marshal(t, got), marshal(t, c.want); gotJSON != wantJSON {
				t.Fatalf("got %s want %s", gotJSON, wantJSON)
			}
		})
	}
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

type editOutcome struct {
	number uint64
	status int
}

func statusOf(err error) int {
	if err == nil {
		return 0
	}
	return rpc.ClientStatus(err)
}

func TestEditingAQuoteAnswersByTheReply(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  editOutcome
	}{
		{"a quote another session deleted", `{"found":false}`, editOutcome{0, http.StatusNotFound}},
		{"a reply with no row", `{"found":true}`, editOutcome{0, http.StatusBadGateway}},
		{"an edited quote", `{"found":true,"quote":{"number":3,"text":"still here","created_at":"2026-11-01T12:00:00.000Z"}}`, editOutcome{3, 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, respond := countersServices(t)
			respond("t.modules.quote.edit", c.reply)
			quote, err := svc.EditQuote(context.Background(), "7", 3, services.QuoteDraft{Text: "still here", CreatedAt: "2026-11-01T12:00:00.000Z"})
			if got := (editOutcome{quote.Number, statusOf(err)}); got != c.want {
				t.Fatalf("quote %+v status %d err %v, want %+v", quote, got.status, err, c.want)
			}
		})
	}
}

type quotesSeen struct {
	enabled   bool
	addPerm   string
	editPerm  string
	triggers  string
	quotesLen int
}

func TestQuotesViewReadsThePageStateFromTheModuleRow(t *testing.T) {
	svc, respond := countersServices(t)
	svc.Projection = testProjection(t)
	respond("t.projector.modules.get", `{"modules":[{"name":"quotes","is_enabled":true,"configs":{"addPerm":"vip","disabledTriggers":"quote"}}]}`)
	respond("t.modules.quote.list", `{"quotes":[{"number":1,"text":"hi","created_at":"2026-11-01T12:00:00.000Z"}]}`)
	view, err := svc.ReadQuotes(context.Background(), "7")
	if err != nil {
		t.Fatal(err)
	}
	if got := (quotesSeen{view.Enabled, view.AddPerm, view.EditPerm, view.DisabledTriggers, len(view.Quotes)}); got != (quotesSeen{true, "vip", "mod", "quote", 1}) {
		t.Fatalf("view %+v", view)
	}
}

func TestATimerListWithNoRowReadsAsDisabledAndEmpty(t *testing.T) {
	svc, respond := countersServices(t)
	svc.Projection = testProjection(t)
	respond("t.projector.modules.get", `{"modules":[]}`)
	view, err := svc.ReadTimers(context.Background(), "7")
	if got := [3]any{err, view.Enabled, view.Timers != nil && len(view.Timers) == 0}; got != [3]any{nil, false, true} {
		t.Fatalf("view %+v err %v", view, err)
	}
}

func TestAnOlderTimerIsReadWithEveryField(t *testing.T) {
	svc, respond := countersServices(t)
	svc.Projection = testProjection(t)
	respond("t.projector.modules.get", `{"modules":[{"name":"timers","is_enabled":true,"configs":{"timers":[{"id":"t-1","message":"hi"}]}}]}`)
	view, err := svc.ReadTimers(context.Background(), "7")
	const want = `{"id":"t-1","message":"hi","intervalSeconds":600,"enabled":false,"minChatLines":0,"chatWindowMinutes":5,"allowOffline":false,"maxFiresPerStream":0,"endsAt":""}`
	if got := fmt.Sprintf("%s %v", view.Timers, err); got != "["+want+"] <nil>" {
		t.Fatalf("timers %s", got)
	}
}

func TestParseTimerID(t *testing.T) {
	cases := []struct {
		name string
		id   string
		ok   bool
	}{
		{"a new timer has none", "", true},
		{"a saved timer keeps its own", "0b9f3c52-6f0e-4b53-9d0a-2f3f1f6f7a11", true},
		{"a recipe timer id is not a chat timer", "auto:0b9f3c52-6f0e-4b53-9d0a-2f3f1f6f7a11", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			draft := services.ParseTimer(`{"id":"` + c.id + `","message":"hi"}`)
			if (draft != nil) != c.ok {
				t.Fatalf("draft %+v, want parsed %v", draft, c.ok)
			}
			if draft != nil && draft.ID != c.id {
				t.Fatalf("id %q, want %q", draft.ID, c.id)
			}
		})
	}
}

func TestNormalizeCounterName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""}, {"  Deaths ", "deaths"}, {"!Deaths", "deaths"}, {"!!x", "!x"},
	}
	long := ""
	for range 70 {
		long += "a"
	}
	cases = append(cases, struct{ in, want string }{long, long[:64]})
	for _, c := range cases {
		if got := services.NormalizeCounterName(c.in); got != c.want {
			t.Errorf("NormalizeCounterName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseCounterValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"5", "5", true}, {" 007 ", "7", true}, {"0", "0", true}, {"9223372036854775807", "9223372036854775807", true},
		{"9223372036854775808", "", false}, {"-1", "", false}, {"1.5", "", false}, {"", "", false}, {"abc", "", false},
	}
	for _, c := range cases {
		got, ok := services.ParseCounterValue(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseCounterValue(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
