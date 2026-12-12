// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCounterRows(t *testing.T) {
	for _, tc := range []struct {
		input, pattern string
		want           CounterRow
	}{
		{"username,value\r\n@Alice_2,00042", "", CounterRow{"@Alice_2", "alice_2", "00042"}},
		{"checkin_View_er\t0", "", CounterRow{"checkin_View_er", "view_er", "0"}},
		{"alice,5", " {USER} ", CounterRow{"alice", "alice", "5"}},
		{"alice-tail,5", "{user}-tail", CounterRow{"alice-tail", "alice", "5"}},
		{"daily-alice,5", "daily-{user}", CounterRow{"daily-alice", "alice", "5"}},
		{"daily-alice-end;123", "daily-{user}-end", CounterRow{"daily-alice-end", "alice", "123"}},
		{`[{"name":"bob_checkins","count":9223372036854775807}]`, "", CounterRow{"bob_checkins", "bob", "9223372036854775807"}},
		{`{"counters":[{"counter":"deaths","value":"2"}]}`, "", CounterRow{"deaths", "", "2"}},
		{"check-in:someone", "", CounterRow{"check-in:someone", "someone", ""}},
		{"a,b,c", "", CounterRow{Source: "a,b,c"}},
	} {
		got, err := (CounterSource{Input: tc.input, Pattern: tc.pattern}).Read(t.Context())
		require.NoError(t, err)
		require.Equal(t, []CounterRow{tc.want}, got)
	}
}

func TestCounterSourceRejectsAmbiguousPatterns(t *testing.T) {
	for _, pattern := range []string{"daily", "{user}{user}", "{viewer}", "{user:login}", "{user}-{other}"} {
		_, err := (CounterSource{Pattern: pattern, Input: "alice,5"}).Read(t.Context())
		require.Error(t, err, pattern)
	}
}

func TestPasteViewerCheckins(t *testing.T) {
	source := CounterSource{Input: "501sam_checkin\t1\tCreate command\t+\t−\r\n0alex_morgan_checkin\r\n1\r\nCreate command\r\ncheckin_fan_checkin 27"}
	rows, err := source.Read(t.Context())
	require.NoError(t, err)
	require.Equal(t, []CounterRow{
		{"501sam_checkin", "501sam", "1"},
		{"0alex_morgan_checkin", "0alex_morgan", "1"},
		{"checkin_fan_checkin", "checkin_fan", "27"},
	}, rows)
}

func TestNamedCountersReadOnlyMatchingNames(t *testing.T) {
	path := "/kappa/v2/bot/" + channelID + "/counters/alice_2_checkin"
	rec := serveKappa(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case mePath:
			_, _ = w.Write([]byte(`{"_id":"` + channelID + `"}`))
		case path:
			_, _ = w.Write([]byte(`{"counter":"alice_2_checkin","value":42}`))
		default:
			http.NotFound(w, r)
		}
	})
	rows, err := (CounterSource{Input: "alice_2_checkin\ndeaths", Credential: testJWT}).Read(t.Context())
	require.NoError(t, err)
	got := rec.snapshot()
	require.Len(t, got, 2)
	require.Equal(t, recorded{path, "Bearer " + testJWT, "application/json"}, got[1])
	require.Equal(t, "42", rows[0].Value)
}

func TestCounterNamesDoNotAssignGlobalTotalsToViewers(t *testing.T) {
	source := CounterSource{Input: "counter,count\ndeaths,17\ncheckin_Alice,22\nunknown,8"}
	rows, err := source.Read(t.Context())
	require.NoError(t, err)
	require.Equal(t, []CounterRow{{"deaths", "", "17"}, {"checkin_Alice", "alice", "22"}, {"unknown", "", "8"}}, rows)
}
