// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const (
	streamStateSubject   = "rpc.broadcaster.stream_info.get"
	streamDetailsSubject = "rpc.outgress.streaminfo.get"
	streamListSubject    = "rpc.loyalty.stream.list"
)

func overviewServices(t *testing.T, replies map[string]string) *services.Services {
	t.Helper()
	nc := bustest.NATS(t)
	for subject, reply := range replies {
		bustest.Respond(t, nc, subject, reply)
	}
	return overviewClient(nc)
}

func overviewClient(nc *nats.Conn) *services.Services {
	return &services.Services{
		Config: services.Config{Subjects: services.Subjects{StreamInfo: streamStateSubject, OutgressRPC: "rpc.outgress", Loyalty: "rpc.loyalty"}},
		RPC:    rpc.NewClient(nc),
		Fabric: fabric.New(64, "", nil, fabric.DashboardScopes()),
		Log:    zap.NewNop(),
	}
}

func TestOverviewStreamShowsTwitchDetailsOnlyWhileLive(t *testing.T) {
	started, viewers := "2026-12-23T18:05:00Z", 31
	details := `{"user_found":true,"live":true,"title":"Baking","game_name":"Food & Drink","viewer_count":31,"started_at":"2026-12-23T18:05:00Z"}`
	for name, tc := range map[string]struct {
		replies map[string]string
		want    services.StreamMeta
	}{
		"live": {map[string]string{streamStateSubject: `{"live":true}`, streamDetailsSubject: details},
			services.StreamMeta{Live: true, Title: "Baking", GameName: "Food & Drink", StartedAt: &started, Viewers: &viewers, OK: true}},
		"offline": {map[string]string{streamStateSubject: `{"live":false}`, streamDetailsSubject: details}, services.StreamMeta{OK: true}},
		"twitch has not caught up": {map[string]string{streamStateSubject: `{"live":true}`, streamDetailsSubject: `{"user_found":true,"title":"Old title"}`},
			services.StreamMeta{Live: true, OK: true}},
		"details refused":   {map[string]string{streamStateSubject: `{"live":true}`, streamDetailsSubject: `{"error":"lookup failed"}`}, services.StreamMeta{Live: true, OK: true}},
		"state unavailable": {map[string]string{streamStateSubject: `{"error":"live read failed"}`}, services.StreamMeta{}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := overviewServices(t, tc.replies).OverviewLanes(t.Context(), consoletest.UniqueID()).Stream.Await(t.Context())
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func readHistory(t *testing.T, reply string) services.StreamHistory {
	t.Helper()
	svc := overviewServices(t, map[string]string{streamListSubject: reply, streamStateSubject: `{}`})
	history, err := svc.OverviewLanes(t.Context(), consoletest.UniqueID()).History.Await(t.Context())
	require.NoError(t, err)
	return history
}

func TestOverviewHistorySummarizesFinishedStreams(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	past := func(days int, messages int64) loyaltyrpc.StreamSession {
		started := now.AddDate(0, 0, -days)
		return loyaltyrpc.StreamSession{StartedAtMs: started.UnixMilli(), EndedAtMs: started.Add(90 * time.Minute).UnixMilli(), Messages: messages, Answered: 2, Redemptions: 1, Points: 500}
	}
	streams := []loyaltyrpc.StreamSession{{StartedAtMs: now.UnixMilli()}}
	for day := 1; day <= 14; day++ {
		streams = append(streams, past(day, 10))
	}
	body, err := codec.Marshal(loyaltyrpc.StreamList{Streams: append(streams, past(45, 1000))})
	require.NoError(t, err)

	history := readHistory(t, string(body))
	require.Equal(t, now.Format(time.RFC3339Nano), *history.CurrentStartedAt)
	require.Equal(t, services.StreamSummary{Streams: 14, Minutes: 14 * 90, Messages: 140, Answered: 28, Redemptions: 14, Points: 7000}, history.Month)
	require.Len(t, history.Recent, 12)
	yesterday := now.AddDate(0, 0, -1)
	require.Equal(t, services.StreamRecord{
		StartedAt: yesterday.Format(time.RFC3339Nano), EndedAt: yesterday.Add(90 * time.Minute).Format(time.RFC3339Nano), Messages: 10, Answered: 2, Redemptions: 1, Points: 500,
	}, history.Recent[0])
}

func TestOverviewHistoryTellsEmptyFromUnavailable(t *testing.T) {
	require.Equal(t, services.StreamHistory{Recent: []services.StreamRecord{}, OK: true}, readHistory(t, `{"streams":[]}`))
	require.Equal(t, services.StreamHistory{Recent: []services.StreamRecord{}}, readHistory(t, `{"error":"down","code":"internal"}`))
}
