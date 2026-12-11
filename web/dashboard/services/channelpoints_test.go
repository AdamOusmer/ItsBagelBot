// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

func rewardServices(t *testing.T, verb, reply string) *services.Services {
	t.Helper()
	nc := bustest.NATS(t)
	bustest.Respond(t, nc, "rpc.outgress.channelpoints."+verb, reply)
	return &services.Services{
		Config: services.Config{Subjects: services.Subjects{OutgressRPC: "rpc.outgress"}},
		RPC:    rpc.NewClient(nc),
	}
}

func failureValue(failure *services.RewardFailure) services.RewardFailure {
	if failure == nil {
		return services.RewardFailure{}
	}
	return *failure
}

func TestCreateRewardRefusalsAreResultsExceptUnknownOnes(t *testing.T) {
	cases := []struct {
		name    string
		reply   string
		want    services.RewardFailure
		wantErr string
	}{
		{"duplicate title", `{"error":"duplicate reward title","code":"conflict"}`, services.RewardFailure{DuplicateTitle: true}, ""},
		{"not affiliate", `{"error":"broadcaster not affiliate","code":"forbidden","not_affiliate":true}`, services.RewardFailure{NotAffiliate: true}, ""},
		{"missing scope", `{"error":"reconnect required","code":"forbidden","missing_scope":true}`, services.RewardFailure{MissingScope: true}, ""},
		{"other refusal", `{"error":"twitch request failed","code":"internal"}`, services.RewardFailure{}, "twitch request failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := rewardServices(t, "create", c.reply)
			result, err := svc.CreateReward(context.Background(), "1", services.BlankReward())
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("err = %v, want %q", err, c.wantErr)
				}
				return
			}
			if got := failureValue(result.Failure); err != nil || got != c.want {
				t.Fatalf("got %+v, %v want %+v", result.Failure, err, c.want)
			}
		})
	}
}

func TestDeleteRemoteRewardTreatsAGoneRewardAsDeleted(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  services.RewardFailure
	}{
		{"deleted", `{}`, services.RewardFailure{}},
		{"already gone", `{"error":"not found","code":"not_found"}`, services.RewardFailure{}},
		{"missing scope", `{"missing_scope":true}`, services.RewardFailure{MissingScope: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := rewardServices(t, "delete", c.reply)
			failure, err := svc.DeleteRemoteReward(context.Background(), "1", "rw-1")
			if got := failureValue(failure); err != nil || got != c.want {
				t.Fatalf("got %+v, %v want %+v", got, err, c.want)
			}
		})
	}
}

func TestRewardFailureRefusalMatchesTheDashboardAnswers(t *testing.T) {
	cases := []struct {
		name    string
		failure services.RewardFailure
		status  int
		key     string
		want    any
	}{
		{"missing scope", services.RewardFailure{MissingScope: true}, 403, "missingScope", true},
		{"duplicate title", services.RewardFailure{DuplicateTitle: true}, 409, "error", "duplicate_title"},
		{"not affiliate", services.RewardFailure{NotAffiliate: true}, 403, "error", "not_affiliate"},
		{"code", services.RewardFailure{Code: "premium_required"}, 400, "code", "premium_required"},
		{"message", services.RewardFailure{Error: "missing reward id"}, 400, "error", "missing reward id"},
		{"blank", services.RewardFailure{}, 400, "error", "failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := c.failure.Refusal()
			if [3]any{status, body[c.key], body["ok"]} != [3]any{c.status, c.want, false} {
				t.Fatalf("got %d %v", status, body)
			}
		})
	}
}

func TestParseRewardDraftAccepts(t *testing.T) {
	accepted := []struct {
		name string
		text string
		want services.ManagedReward
	}{
		{"full", `{"title":" Hydrate ","cost":500,"color":"#00ccff","cooldown":60,"rewardId":"rw-1","inputRequired":true}`,
			services.ManagedReward{RewardID: "rw-1", Title: "Hydrate", Cost: 500, Color: "#00ccff", Cooldown: 60, InputRequired: true}},
		{"without optional fields", `{"title":"Hydrate","cost":5}`, services.ManagedReward{Title: "Hydrate", Cost: 5}},
	}
	for _, c := range accepted {
		t.Run("accepts "+c.name, func(t *testing.T) {
			got, ok := services.ParseRewardDraft(services.DraftJSON(c.text))
			if !ok || got != c.want {
				t.Fatalf("got %+v, %v want %+v", got, ok, c.want)
			}
		})
	}
}

func TestParseRewardDraftRejects(t *testing.T) {
	rejected := map[string]string{
		"not json":            `nope`,
		"an array":            `[]`,
		"an empty title":      `{"title":"  ","cost":5}`,
		"a long title":        `{"title":"` + strings.Repeat("x", 46) + `","cost":5}`,
		"a zero cost":         `{"title":"a","cost":0}`,
		"a fractional wait":   `{"title":"a","cost":5,"cooldown":1.5}`,
		"a cooldown over 7d":  `{"title":"a","cost":5,"cooldown":604801}`,
		"a colour not in hex": `{"title":"a","cost":5,"color":"red"}`,
	}
	for name, text := range rejected {
		t.Run("rejects "+name, func(t *testing.T) {
			if _, ok := services.ParseRewardDraft(services.DraftJSON(text)); ok {
				t.Fatalf("%s was accepted", text)
			}
		})
	}
}

func TestRewardJSONPreservesUnknownKeys(t *testing.T) {
	raw := `{"id":"rw-1","title":"Hydrate","cost":100,"customFlag":true,"extraMeta":{"v":2}}`
	var reward services.Reward
	if err := json.Unmarshal([]byte(raw), &reward); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	out, err := json.Marshal(reward)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(out), `"customFlag":true`) || !strings.Contains(string(out), `"extraMeta":{"v":2}`) {
		t.Fatalf("round-tripped JSON %s lost unknown keys", string(out))
	}
}
