// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/codec"
	"go.uber.org/zap"
)

const diagnosticRetention = 3 * time.Hour
const diagnosticSweep = time.Minute

type messageDiagnostics struct {
	dir      string
	log      *zap.Logger
	messages chan string
	dropped  atomic.Uint64
	done     chan struct{}
}

type failedMessage struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

func (d *messageDiagnostics) start(ctx context.Context, enabled bool) func(string) {
	d.purge(time.Now().Add(time.Minute))
	if !enabled {
		return nil
	}
	d.messages = make(chan string)
	d.done = make(chan struct{})
	go d.watch(ctx)
	return func(text string) {
		select {
		case d.messages <- text:
		default:
			d.dropped.Add(1)
		}
	}
}

func (d *messageDiagnostics) watch(ctx context.Context) {
	ticker := time.NewTicker(diagnosticSweep)
	defer ticker.Stop()
	defer close(d.done)
	defer func() { d.purge(time.Now().Add(time.Minute)) }()
	for {
		select {
		case <-ctx.Done():
			return
		case text := <-d.messages:
			d.record(text)
		case <-ticker.C:
			if lost := d.dropped.Swap(0); lost > 0 {
				d.log.Warn("private diagnostic samples skipped", zap.Uint64("dropped", lost))
			}
			d.purge(time.Now().Add(diagnosticSweep - diagnosticRetention))
		}
	}
}

func (d *messageDiagnostics) purge(before time.Time) {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		if !os.IsNotExist(err) {
			d.log.Warn("private diagnostics directory unavailable", zap.Error(err))
		}
		return
	}
	for _, entry := range entries {
		d.expire(entry.Name(), before)
	}
}

func (d *messageDiagnostics) expire(name string, before time.Time) {
	if !strings.HasSuffix(name, ".jsonl") {
		return
	}
	minute, err := strconv.ParseInt(strings.TrimSuffix(name, ".jsonl"), 10, 64)
	if err != nil || !time.Unix(minute, 0).Before(before) {
		return
	}
	if err := os.Remove(filepath.Join(d.dir, name)); err != nil {
		d.log.Error("private diagnostics expiry failed", zap.Error(err))
	}
}

func (d *messageDiagnostics) record(text string) {
	now := time.Now().UTC()
	if err := d.write(failedMessage{At: now, Text: text}); err != nil {
		d.log.Warn("private diagnostics write failed", zap.Error(err))
	}
}

func (d *messageDiagnostics) write(msg failedMessage) error {
	data, err := codec.Marshal(msg)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%d.jsonl", msg.At.Truncate(time.Minute).Unix())
	f, err := os.OpenFile(filepath.Join(d.dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}
