// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"net/http"
	"testing"

	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/kvstate/kvtest"

	"github.com/stretchr/testify/require"
)

type dispatchRuntime struct {
	fakeRuntime
	reads    int
	revokeAt int
	failAt   int
	failure  error
}

func (r *dispatchRuntime) Get(context.Context, uint64) (channelruntime.Snapshot, error) {
	r.reads++
	if r.reads == r.failAt {
		return channelruntime.Snapshot{}, r.failure
	}
	if r.reads == r.revokeAt {
		r.snap.State.AdmissionGeneration++
	}
	return r.snap, nil
}

func dispatchEnvelope(t *testing.T, kind string, payload []byte) *bus.Message {
	t.Helper()
	body, err := codec.Marshal(outgress.Message{
		Type: kind, BroadcasterID: testBroadcaster, AccountCreatedAt: 123,
		AdmissionGeneration: 2, Payload: payload,
	})
	require.NoError(t, err)
	return bus.NewMessage("dispatch", body)
}

func TestChatDispatchChecksEachAdmissionBoundary(t *testing.T) {
	for _, tc := range []struct {
		name         string
		revokeAt     int
		responses    []scriptedResponse
		wantErr      error
		reads, sends int
	}{
		{"active", 0, nil, nil, 3, 1},
		{"stale envelope", 1, nil, nil, 1, 0},
		{"revoked before token", 2, nil, errLifecycleStopped, 2, 0},
		{"revoked before send", 3, nil, errLifecycleStopped, 3, 0},
		{"revoked before retry", 4, []scriptedResponse{{status: http.StatusUnauthorized}}, errLifecycleStopped, 4, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &dispatchRuntime{fakeRuntime: fakeRuntime{servingSnapshot()}, revokeAt: tc.revokeAt}
			rt := &scriptedTransport{responses: tc.responses}
			w := pipelineWorker(t, rt)
			w.runtime = runtime
			err := w.Process(dispatchEnvelope(t, outgress.TypeChat, []byte(`{"message":"hello"}`)))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.reads, runtime.reads)
			require.Equal(t, tc.sends, rt.callCount())
		})
	}
}

func TestStreamJobsRecheckAdmissionBeforeTheCall(t *testing.T) {
	for kind, payload := range map[string]string{
		outgress.TypeChannelUpdate: `{"field":"title","value":"x"}`,
		outgress.TypeStreamMarker:  `{"description":"d"}`,
		outgress.TypeCommercial:    `{"length":30}`,
	} {
		t.Run(kind, func(t *testing.T) {
			rt := &scriptedTransport{}
			w := pipelineWorker(t, rt)
			w.runtime = &dispatchRuntime{fakeRuntime: fakeRuntime{servingSnapshot()}, revokeAt: 2}
			require.ErrorIs(t, w.Process(dispatchEnvelope(t, kind, []byte(payload))), errLifecycleStopped)
			require.Zero(t, rt.callCount())
		})
	}
}

func TestJobRepliesReachAChannelThatReconnected(t *testing.T) {
	for _, tc := range []struct {
		kind, payload string
		response      scriptedResponse
	}{
		{outgress.TypeChannelUpdate, `{"field":"title","value":"x"}`, scriptedResponse{status: http.StatusNoContent}},
		{outgress.TypeStreamMarker, `{"description":"d"}`, scriptedResponse{status: http.StatusOK, body: `{"data":[{"id":"1"}]}`}},
		{outgress.TypeClip, `{"clipper":"viewer"}`, scriptedResponse{status: http.StatusAccepted, body: clipCreateBody}},
		{outgress.TypeClip, `{"clipper":"viewer","reply":"/announce {clip}"}`, scriptedResponse{status: http.StatusAccepted, body: clipCreateBody}},
	} {
		t.Run(tc.kind+tc.payload, func(t *testing.T) {
			rt := &scriptedTransport{responses: []scriptedResponse{tc.response}}
			w := pipelineWorker(t, rt)
			w.runtime = &fakeRuntime{servingSnapshot()}
			require.NoError(t, w.Process(dispatchEnvelope(t, tc.kind, []byte(tc.payload))))
			require.Equal(t, 2, rt.callCount(), "the job and its reply")
		})
	}
}

func TestChatBatchRechecksAdmissionBetweenChildren(t *testing.T) {
	runtime := &dispatchRuntime{fakeRuntime: fakeRuntime{servingSnapshot()}, revokeAt: 5}
	rt := &scriptedTransport{}
	w := pipelineWorker(t, rt, withBatchStore(NewJetStreamBatchStore(kvtest.New())))
	w.runtime = runtime
	item := outgress.Message{Type: outgress.TypeChat, Payload: []byte(`{"message":"hello"}`)}
	items, err := codec.Marshal(outgress.Batch{ID: "ordered", Items: []outgress.Message{item, item}})
	require.NoError(t, err)
	msg := dispatchEnvelope(t, outgress.TypeBatch, items)
	require.NoError(t, w.Process(msg))
	require.Equal(t, 5, runtime.reads)
	require.Equal(t, 1, rt.callCount())
}
