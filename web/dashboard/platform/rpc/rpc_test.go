// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"context"
	"errors"
	"testing"

	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

type reply struct {
	Value string `json:"value"`
}

func TestRequestMapsRefusalsToCodes(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		code  rpc.Code
		fails bool
		value string
	}{
		{"code field wins over the sentence", `{"error":"anything","code":"not_found"}`, rpc.CodeNotFound, true, ""},
		{"unknown code with no legacy text", `{"error":"boom","code":"weird"}`, rpc.CodeNone, true, ""},
		{"legacy invalid user_id", `{"error":"invalid user_id"}`, rpc.CodeInvalid, true, ""},
		{"legacy bad request", `{"error":"bad request: x"}`, rpc.CodeInvalid, true, ""},
		{"plain refusal", `{"error":"nope"}`, rpc.CodeNone, true, ""},
		{"success reply", `{"value":"ok"}`, rpc.CodeNone, false, "ok"},
		{"empty reply", `{}`, rpc.CodeNone, false, ""},
	}
	nc := bustest.NATS(t)
	client := rpc.NewClient(nc)
	for i, c := range cases {
		subject := "test.rpc." + string(rune('a'+i))
		bustest.Respond(t, nc, subject, c.reply)
		t.Run(c.name, func(t *testing.T) {
			got, err := rpc.Request[reply](context.Background(), client, rpc.Call{Subject: subject, Timeout: rpc.ReadTimeout})
			if (err != nil) != c.fails {
				t.Fatalf("err = %v, want failure %v", err, c.fails)
			}
			if rpc.CodeOf(err) != c.code || got.Value != c.value {
				t.Fatalf("code %q value %q, want %q %q", rpc.CodeOf(err), got.Value, c.code, c.value)
			}
		})
	}
}

func TestClientStatus(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{&rpc.Error{Code: rpc.CodeInvalid}, 400},
		{&rpc.Error{Code: rpc.CodeForbidden}, 403},
		{&rpc.Error{Code: rpc.CodeNotFound}, 404},
		{&rpc.Error{Code: rpc.CodeConflict}, 409},
		{&rpc.Error{Code: rpc.CodeUnavailable}, 502},
		{&rpc.Error{}, 502},
		{errors.New("timeout"), 502},
	}
	for _, c := range cases {
		if got := rpc.ClientStatus(c.err); got != c.want {
			t.Errorf("ClientStatus(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}
