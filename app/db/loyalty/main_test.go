// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type stubApplier struct {
	err     error
	subject string
	got     []repository.CounterDelivery
}

func (s *stubApplier) ApplyCounters(_ context.Context, subject string, batch []repository.CounterDelivery) error {
	s.subject, s.got = subject, batch
	return s.err
}

func counterPayload(t *testing.T, userID uint64) []byte {
	t.Helper()
	payload, err := codec.Marshal(data.CounterBumpedDTO{UserID: userID, Bumps: []data.CounterBumpEntry{{Name: "deaths", Delta: 1}}})
	require.NoError(t, err)
	return payload
}

func TestRecordCountersPassesSubjectAndFlagsBadPayloads(t *testing.T) {
	transient := errors.New("driver: bad connection")
	repo := &stubApplier{err: transient}
	batch := bus.OrderedBatch{Subject: data.CounterSubject(3), Messages: []*bus.Message{
		bus.NewMessage("a", counterPayload(t, 3)),
		bus.NewMessage("b", []byte("{")),
	}}

	require.ErrorIs(t, recordCounters(repo, zap.NewNop())(t.Context(), batch), transient)
	assert.Equal(t, data.CounterSubject(3), repo.subject)
	require.Len(t, repo.got, 2)
	malformed := []bool{repo.got[0].Malformed, repo.got[1].Malformed}
	assert.Equal(t, []bool{false, true}, malformed)
	assert.EqualValues(t, 3, repo.got[0].Event.UserID)
}

type lostAckApplier struct {
	repo  counterApplier
	calls atomic.Int32
}

func (l *lostAckApplier) ApplyCounters(ctx context.Context, subject string, batch []repository.CounterDelivery) error {
	err := l.repo.ApplyCounters(ctx, subject, batch)
	if err == nil && l.calls.Add(1) == 1 {
		return errors.New("ack lost after commit")
	}
	return err
}

func counterTestRepo(t *testing.T) (*repository.Loyalty, *ent.Client) {
	t.Helper()
	raw, err := sql.Open(testdb.Driver, testdb.MemDSN(testdb.Name(t.Name())))
	require.NoError(t, err)
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = raw.Close() })
	drv := entsql.OpenDB("sqlite3", raw)
	client := ent.NewClient(ent.Driver(drv))
	require.NoError(t, repository.MigrateSchema(t.Context(), client, "sqlite3"))
	repo := repository.NewLoyalty(client, drv, nil, zap.NewNop())
	return repo, client
}

func orderedTestStream(t *testing.T) (string, nats.JetStreamContext) {
	t.Helper()
	srv, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: -1, JetStream: true, JetStreamDomain: bus.JSDomain(), StoreDir: t.TempDir(), NoLog: true, NoSigs: true})
	require.NoError(t, err)
	srv.Start()
	t.Cleanup(func() {
		srv.Shutdown()
		srv.WaitForShutdown()
	})
	require.True(t, srv.ReadyForConnections(10*time.Second))
	stream := bus.DataStream
	stream.Replicas = 1
	require.NoError(t, bus.EnsureStreams(t.Context(), srv.ClientURL(), []bus.StreamSpec{stream}, zap.NewNop()))
	nc, err := nats.Connect(srv.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	js, err := nc.JetStream(nats.Domain(bus.JSDomain()))
	require.NoError(t, err)
	return srv.ClientURL(), js
}

func TestCounterPartitionRedeliveryAfterLostAckCountsOnce(t *testing.T) {
	url, js := orderedTestStream(t)
	repo, raw := counterTestRepo(t)
	applier := &lostAckApplier{repo: repo}
	consumer, err := bus.ConsumeOrdered(t.Context(), bus.OrderedLaneConfig{
		URL: url, Group: serviceName, Subjects: counterSubjects(), MaxBatch: counterBatchMessage, Log: zap.NewNop(),
	}, recordCounters(applier, zap.NewNop()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = consumer.Close() })
	const messages = 5
	for range messages {
		_, err := js.Publish(data.CounterSubject(1), counterPayload(t, 1))
		require.NoError(t, err)
	}

	counted := func() int64 {
		_, value, _, err := repo.CounterGet(t.Context(), repository.CounterRef{UserID: 1, Name: "deaths"}, repository.SetTarget{})
		require.NoError(t, err)
		return value
	}
	require.Eventually(t, func() bool { return applier.calls.Load() >= 2 && counted() == messages }, 20*time.Second, 20*time.Millisecond)
	time.Sleep(500 * time.Millisecond)
	lastSeq := raw.CounterOffset.GetX(t.Context(), data.CounterSubject(1)).LastSeq
	assert.Equal(t, [2]int64{messages, messages}, [2]int64{counted(), int64(lastSeq)})
}

type blockingSubscriber struct{ bus.Subscriber }

func (blockingSubscriber) Close() error { select {} }

type blockingCloser struct{ closed chan struct{} }

func (c blockingCloser) Close() error {
	close(c.closed)
	select {}
}

func TestCounterIntakeStopsWithinOneShutdownBudget(t *testing.T) {
	signal, stop := context.WithCancel(context.Background())
	const budget = 50 * time.Millisecond
	shutdown := shutdownContext(signal, budget)
	counters := blockingCloser{closed: make(chan struct{})}
	stop()
	started := time.Now()
	counterIntake{grouped: blockingSubscriber{}, counters: counters}.stop(shutdown, zap.NewNop())
	assert.Less(t, time.Since(started), budget+time.Second)
	require.ErrorIs(t, context.Cause(shutdown), errShutdownBudget)
	select {
	case <-counters.closed:
	case <-time.After(time.Second):
		t.Fatal("counter consumer was never asked to close")
	}
}

func TestShutdownBudgetStartsAtTheSignal(t *testing.T) {
	signal, stop := context.WithCancel(context.Background())
	shutdown := shutdownContext(signal, time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	require.NoError(t, shutdown.Err())
	stop()
	require.Eventually(t, func() bool { return shutdown.Err() != nil }, time.Second, time.Millisecond)
}

func TestShutdownBudgetFitsTheManifestGracePeriod(t *testing.T) {
	manifest, err := os.ReadFile("../../../deploy/k8s/loyalty.yaml")
	require.NoError(t, err)
	match := regexp.MustCompile(`terminationGracePeriodSeconds:\s*(\d+)`).FindAllSubmatch(manifest, -1)
	require.Len(t, match, 1)
	seconds, err := strconv.Atoi(string(match[0][1]))
	require.NoError(t, err)
	assert.Equal(t, terminationGrace, time.Duration(seconds)*time.Second)
	assert.Contains(t, string(manifest), "path: /drain")
	requiredGrace := preStopDrain + shutdownBudget + exitReserve
	assert.LessOrEqual(t, requiredGrace, terminationGrace)
	assert.Positive(t, shutdownBudget)
}

type earnedApplier struct {
	err error
	got data.LoyaltyEarnedDTO
}

func (s *earnedApplier) ApplyEarned(_ context.Context, dto data.LoyaltyEarnedDTO) error {
	s.got = dto
	return s.err
}
func TestRecordEarnedWaitsForDurableResult(t *testing.T) {
	failure := errors.New("SQL unavailable")
	repo := &earnedApplier{err: failure}
	payload, err := codec.Marshal(data.LoyaltyEarnedDTO{UserID: 1, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}})
	require.NoError(t, err)
	msg := bus.NewMessage("stable-broker-id", payload)
	require.ErrorIs(t, recordEarned(repo, zap.NewNop())(msg), failure)
	require.Equal(t, "stable-broker-id", repo.got.BatchID)
	repo.err = nil
	require.NoError(t, recordEarned(repo, zap.NewNop())(msg))
	require.Equal(t, "stable-broker-id", repo.got.BatchID)
}

func TestRecordEarnedDropsInvalidInput(t *testing.T) {
	repo := &earnedApplier{err: fmt.Errorf("%w: watch balance overflow", repository.ErrInvalidInput)}
	payload, err := codec.Marshal(data.LoyaltyEarnedDTO{BatchID: "invalid-earned", UserID: 1, Entries: []data.LoyaltyEarnEntry{{ViewerID: 7, Points: 10}}})
	require.NoError(t, err)
	require.NoError(t, recordEarned(repo, zap.NewNop())(bus.NewMessage("id", payload)))
	require.Equal(t, "invalid-earned", repo.got.BatchID)
}
