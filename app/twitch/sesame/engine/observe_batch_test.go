// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type queuedObserver struct {
	started   chan struct{}
	resume    chan struct{}
	first     sync.Once
	pending   atomic.Int64
	delivered int64
}

func (o *queuedObserver) Observe(ObservedEvent) {
	o.pending.Add(1)
}

func (o *queuedObserver) FlushObservations() {
	count := o.pending.Swap(0)
	o.first.Do(func() {
		close(o.started)
		<-o.resume
	})
	o.delivered += count
}

func TestQueuedObserverDrainsAfterSlowWrite(t *testing.T) {
	p := newPipelineWith(&fakePublisher{}, &fakeReader{})
	o := &queuedObserver{started: make(chan struct{}), resume: make(chan struct{})}
	p.RegisterObserver(o)
	finish := sync.OnceFunc(func() { close(o.resume); p.Close() })
	defer finish()
	require.NoError(t, p.Process(chatMsg(t, "standard", "start")))
	select {
	case <-o.started:
	case <-time.After(time.Second):
		t.Fatal("observer did not start")
	}
	const burst = 1024
	for range burst {
		require.NoError(t, p.Process(chatMsg(t, "standard", "chat")))
	}
	finish()
	require.EqualValues(t, burst+1, o.delivered)
}
