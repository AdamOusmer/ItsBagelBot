// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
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
	case <-time.After(5 * observerFlushInterval):
		t.Fatal("observer did not start")
	}
	const burst = 1024
	for range burst {
		require.NoError(t, p.Process(chatMsg(t, "standard", "chat")))
	}
	finish()
	require.EqualValues(t, burst+1, o.delivered)
}

type chartObserver struct {
	count   atomic.Int64
	batches []int
}

func (*chartObserver) SummaryOnly() bool       { return true }
func (o *chartObserver) Observe(ObservedEvent) { o.count.Add(1) }
func (o *chartObserver) FlushObservations() {
	o.batches = append(o.batches, int(o.count.Swap(0)))
}

func TestChartObserverCoalescesAndDrainsOnClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPipelineWith(&fakePublisher{}, &fakeReader{})
		chart := &chartObserver{}
		p.RegisterObserver(chart)
		synctest.Wait()
		for range 12 {
			require.NoError(t, p.Process(chatMsg(t, "standard", "hello")))
			synctest.Wait()
		}
		time.Sleep(observerFlushInterval)
		synctest.Wait()
		require.NoError(t, p.Process(chatMsg(t, "standard", "goodbye")))
		p.Close()
		require.Equal(t, []int{12, 1}, chart.batches)
	})
}

type answeredObserver struct{ coldLocaleObserver }

func (answeredObserver) AnsweredCommandsOnly() bool { return true }

func TestSilentCommandNeedsNoLocaleForActivityAndChart(t *testing.T) {
	reader := &countingReader{}
	p := newPipelineWith(&fakePublisher{}, reader)
	events := make(chan ObservedEvent, 1)
	p.RegisterObserver(answeredObserver{coldLocaleObserver{events: events}})
	chart := &chartObserver{}
	p.RegisterObserver(chart)
	require.NoError(t, p.Process(chatMsg(t, "standard", "!unknown")))
	p.Close()
	require.Zero(t, reader.userReads)
	require.Equal(t, []int{1}, chart.batches)
}

type recoveringObserver struct {
	attempts int
	done     chan struct{}
}

func (o *recoveringObserver) Observe(ObservedEvent) {
	o.attempts++
	if o.attempts == 1 {
		panic("observer failure")
	}
	close(o.done)
}

func TestObserverFailureDoesNotDisableFutureObservations(t *testing.T) {
	p := newPipelineWith(&fakePublisher{}, &fakeReader{})
	defer p.Close()
	o := &recoveringObserver{done: make(chan struct{})}
	p.RegisterObserver(o)
	for range 2 {
		require.NoError(t, p.Process(chatMsg(t, "standard", "hello")))
	}
	select {
	case <-o.done:
	case <-time.After(time.Second):
		t.Fatal("observer did not recover")
	}
}
