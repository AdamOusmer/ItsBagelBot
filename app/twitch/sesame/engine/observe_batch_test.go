// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

type queuedObserver struct {
	started   chan struct{}
	resume    chan struct{}
	delivered chan []string
}

func (o *queuedObserver) Observe(ObservedEvent) {
	o.started <- struct{}{}
	<-o.resume
}

func (o *queuedObserver) ObserveBatch(events []ObservedEvent) {
	names := make([]string, len(events))
	for i, ev := range events {
		names[i] = ev.Actor
	}
	o.delivered <- names
}

func TestQueuedObserverDrainsReadyEventsInOrder(t *testing.T) {
	p := newPipelineWith(&fakePublisher{}, &fakeReader{})
	o := &queuedObserver{make(chan struct{}, 1), make(chan struct{}), make(chan []string, 1)}
	p.RegisterObserver(o)
	defer p.Close()
	require.NoError(t, p.Process(chatMsg(t, "standard", "start")))
	select {
	case <-o.started:
	case <-time.After(time.Second):
		t.Fatal("observer did not start")
	}
	names := []string{"one", "two", "three"}
	for _, name := range names {
		require.NoError(t, p.Process(envelopeMsg(t, name, map[string]any{"chatter_user_id": "999", "chatter_user_name": name, "text": "hello"})))
	}
	close(o.resume)
	select {
	case batch := <-o.delivered:
		require.Equal(t, names, batch)
	case <-time.After(time.Second):
		t.Fatal("queued observations were not delivered")
	}
}
