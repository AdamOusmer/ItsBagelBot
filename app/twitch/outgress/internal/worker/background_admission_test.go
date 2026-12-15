// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"testing"
	"testing/synctest"

	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/domain/rpc/manage"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type backgroundRuntime struct {
	fakeRuntime
	bounded []bool
}

func (r *backgroundRuntime) Get(ctx context.Context, _ uint64) (channelruntime.Snapshot, error) {
	_, bounded := ctx.Deadline()
	r.bounded = append(r.bounded, bounded)
	return r.snap, nil
}

func TestModAdmissionRunsOnlyWithinReservedCheck(t *testing.T) {
	for _, source := range []string{"chat", "stream"} {
		t.Run(source, func(t *testing.T) {
			runtime := &backgroundRuntime{}
			w := &Worker{runtime: runtime}
			client := &fakeModeratorClient{started: make(chan struct{}), release: make(chan struct{})}
			close(client.release)
			registry := &fakeModRegistry{saved: make(chan bool, 1)}
			v := newModVerifier(registry, client, testBot, "pod", zap.NewNop())
			v.Admit = w.BackgroundAllowed
			w.SetModVerifier(v)
			if source == "chat" {
				v.Status(t.Context(), manage.Channel{}, false, &outgress.Message{BroadcasterID: testBroadcaster})
			} else {
				w.scheduleModStatus(t.Context(), testBroadcaster, "")
			}
			v.Close()
			v.Schedule(t.Context(), testBroadcaster, "")
			require.Equal(t, []bool{true}, runtime.bounded)
			require.Empty(t, registry.saved)
		})
	}
}

func TestTokenWarmAdmissionRunsOnlyWithinReservedCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runtime := &backgroundRuntime{}
		w := &Worker{runtime: runtime, tokenWarm: make(chan struct{}, 1), log: zap.NewNop()}
		w.tokenWarm <- struct{}{}
		w.scheduleTokenWarm(testBroadcaster)
		<-w.tokenWarm
		require.Empty(t, runtime.bounded)
		w.scheduleTokenWarm(testBroadcaster)
		synctest.Wait()
		require.Equal(t, []bool{true}, runtime.bounded)
	})
}
