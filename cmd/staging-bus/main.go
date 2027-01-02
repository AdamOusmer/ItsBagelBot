// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/svcboot"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

const (
	host = "127.0.0.1"
	port = 4222
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return serve(ctx, svcboot.NewLogger("staging-bus"))
	}
	if len(args) == 2 && args[0] == "ready" {
		return serviceReady(ctx, args[1])
	}
	if len(args) != 1 || args[0] != "ready" {
		return errors.New("usage: staging-bus [ready [port]]")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return bus.CheckStagingStreams(ctx, fmt.Sprintf("nats://%s:%d", host, port))
}

func brokerOptions() *server.Options {
	opts := &server.Options{Host: host, Port: port, NoSigs: true, JetStream: true, JetStreamDomain: "hub", StoreDir: "/state"}
	for _, spec := range bus.StagingStreams() {
		if spec.Storage == nats.MemoryStorage {
			opts.JetStreamMaxMemory += spec.MaxBytes
		}
	}
	return opts
}

func serve(ctx context.Context, log *zap.Logger) error {
	srv, err := server.NewServer(brokerOptions())
	if err != nil {
		return err
	}
	srv.ConfigureLogger()
	srv.Start()
	defer func() { srv.Shutdown(); srv.WaitForShutdown() }()
	if !srv.ReadyForConnections(10 * time.Second) {
		return errors.New("staging JetStream failed to start")
	}
	if err := bus.EnsureStagingStreams(ctx, srv.ClientURL(), log); err != nil {
		return err
	}
	log.Info("staging JetStream ready", zap.String("url", srv.ClientURL()))
	<-ctx.Done()
	return nil
}

func serviceReady(ctx context.Context, raw string) error {
	port, err := strconv.ParseUint(raw, 10, 16)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://%s:%d/readyz", host, port), nil)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	return nil
}
