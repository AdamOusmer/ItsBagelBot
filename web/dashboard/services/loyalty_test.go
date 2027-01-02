// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"encoding/json"
	"testing"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"ItsBagelBot/web/dashboard/tests"
)

func answerJSON(t *testing.T, g *tests.Rig, subject string, reply any) {
	t.Helper()
	body, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	g.Answer(t, subject, string(body))
}

func TestTopStandingsReadExactPoints(t *testing.T) {
	cases := []struct {
		name    string
		balance loyaltyrpc.Balance
		want    string
		ok      bool
	}{
		{"legacy number", loyaltyrpc.Balance{Points: 42}, "42", true},
		{"exact wins over a rounded number", loyaltyrpc.Balance{Points: 9007199254740992, PointsExact: "9007199254740993"}, "9007199254740993", true},
		{"leading zeros normalize", loyaltyrpc.Balance{PointsExact: "007"}, "7", true},
		{"negative balance", loyaltyrpc.Balance{PointsExact: "-5"}, "-5", true},
		{"past int64", loyaltyrpc.Balance{PointsExact: "9223372036854775808"}, "", false},
		{"not a number", loyaltyrpc.Balance{PointsExact: "12abc"}, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			answerJSON(t, g, g.Svc.Config.Subjects.Loyalty+".top.get", loyaltyrpc.Reply{Top: []loyaltyrpc.Balance{c.balance}, Total: 1})
			page, err := g.Svc.TopStandings(g.Client.Context(), g.UID)
			got := ""
			if err == nil {
				got = page.Rows[0].Points
			}
			if (err == nil) != c.ok || got != c.want {
				t.Fatalf("got %q err=%v, want %q ok=%v", got, err, c.want, c.ok)
			}
		})
	}
}

func TestReadFreezeNeedsBothTimes(t *testing.T) {
	cases := []struct {
		times loyaltyrpc.FreezeTimes
		want  bool
	}{
		{loyaltyrpc.FreezeTimes{FrozenAsOf: 100, ExpiresAt: 200}, true},
		{loyaltyrpc.FreezeTimes{FrozenAsOf: 100}, false},
		{loyaltyrpc.FreezeTimes{ExpiresAt: 200}, false},
	}
	for _, c := range cases {
		g := tests.NewRig(t, nil)
		answerJSON(t, g, g.Svc.Config.Subjects.Loyalty+"."+loyaltyrpc.VerbFreezeGet, loyaltyrpc.FreezeView{Active: true, FreezeTimes: c.times})
		view, err := g.Svc.ReadFreeze(g.Client.Context(), g.UID)
		if got := view != nil; err != nil || got != c.want {
			t.Errorf("%+v = %v (err %v), want %v", c.times, got, err, c.want)
		}
	}
}

func TestRaffleStatusReadsActiveRound(t *testing.T) {
	g := tests.NewRig(t, nil)
	answerJSON(t, g, drawrpc.RaffleStatusSubject, drawrpc.RaffleStatus{Rounds: []drawrpc.RaffleRound{{ID: "live"}}})
	status, err := g.Svc.RaffleStatus(g.Client.Context(), g.UID)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Rounds) != 1 || status.Rounds[0].ID != "live" {
		t.Fatalf("unexpected raffle status: %+v", status)
	}
}
