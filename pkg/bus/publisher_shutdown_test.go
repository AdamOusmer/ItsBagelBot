// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/internal/testnats"
	"github.com/stretchr/testify/require"
)

func TestBlockedPublisherDoesNotStallOtherStreamsOrShutdown(t *testing.T) {
	p := newTestBatchPublisher()
	p.nc = testnats.Connect(t)
	stopped := &publishBatchWorker{owner: p, requests: make(chan publishRequest, 2), stop: make(chan struct{}), done: make(chan struct{}), batchSize: 1}
	p.workers[publishLane{stream: "slow"}] = stopped
	go func() { <-stopped.stop; close(stopped.done) }()
	command := publishCommand{ctx: context.Background(), stream: "slow", topic: "slow", msgID: "unconfirmed"}
	require.NoError(t, p.publish(command))
	command.msgID, command.confirmed = "confirmed", true
	confirmed := make(chan error, 1)
	go func() { confirmed <- p.publish(command) }()
	require.Eventually(t, func() bool { return len(stopped.requests) == 2 }, time.Second, time.Millisecond)
	blocked := make(chan error, 1)
	go func() { blocked <- p.admit(t.Context(), "slow", publishRequest{}) }()
	require.Eventually(t, func() bool { return p.accepted.Load() == 3 }, time.Second, time.Millisecond)
	started := make(chan error, 1)
	go func() { _, err := p.startWorker(publishLane{stream: "other"}); started <- err }()
	require.NoError(t, awaitPublisherResult(t, started))
	closed := make(chan error, 1)
	go func() { closed <- p.Close() }()
	require.ErrorIs(t, awaitPublisherResult(t, blocked), errPublisherClosed)
	select {
	case err := <-closed:
		require.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(7 * time.Second):
		t.Fatal("close stalled after flush deadline")
	}
	require.ErrorIs(t, awaitPublisherResult(t, confirmed), errPublisherClosed)
	require.ErrorIs(t, awaitPublisherResult(t, flushAsync(p)), errPublisherClosed)
	require.NoError(t, awaitPublisherResult(t, flushAsync(p)))
}

func awaitPublisherResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(time.Second):
		t.Fatal("publisher did not release caller")
		return nil
	}
}

func TestPublishConfirmationWinsConcurrentCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, want := range []error{nil, errPublisherClosed} {
		for range 64 {
			request := publishRequest{confirmed: getConfirmChan()}
			request.confirmed <- want
			require.ErrorIs(t, awaitPublishConfirmation(ctx, request), want)
		}
	}
	require.ErrorIs(t, awaitPublishConfirmation(ctx, publishRequest{confirmed: make(chan error, 1)}), context.Canceled)
}
