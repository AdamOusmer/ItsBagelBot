// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestFailureTextStaysPrivateAndExpires(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	d := messageDiagnostics{dir: t.TempDir(), log: zap.New(core)}
	require.Nil(t, d.start(t.Context(), false))
	now := time.Now()
	d.record("private\nmessage")
	files, err := os.ReadDir(d.dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
	info, err := files[0].Info()
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
	content, err := os.ReadFile(filepath.Join(d.dir, files[0].Name()))
	require.NoError(t, err)
	require.Contains(t, string(content), `private\nmessage`)
	require.Empty(t, logs.All())
	d.purge(now.Add(-time.Hour))
	require.FileExists(t, filepath.Join(d.dir, files[0].Name()))
	d.purge(now.Add(3 * time.Hour).Add(diagnosticSweep - diagnosticRetention))
	require.NoFileExists(t, filepath.Join(d.dir, files[0].Name()))
}

func TestPrivateDiagnosticShutdownPurgesSamples(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	d := messageDiagnostics{dir: t.TempDir(), log: zap.NewNop()}
	submit := d.start(ctx, true)
	require.Eventually(t, func() bool {
		submit("private")
		entries, _ := os.ReadDir(d.dir)
		return len(entries) > 0
	}, time.Second, time.Millisecond)
	cancel()
	<-d.done
	files, err := os.ReadDir(d.dir)
	require.NoError(t, err)
	require.Empty(t, files)
}
