// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package logger_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"ItsBagelBot/pkg/logger"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestExportedFieldsExcludePrivateContent(t *testing.T) {
	prev := os.Stderr
	saved := zap.L()
	defer func() { os.Stderr = prev; zap.ReplaceGlobals(saved) }()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer r.Close()
	os.Stderr = w
	log := logger.New("production").With(zap.String("login", "private-login"), zap.Uint64("user_id", 123456789))
	log.Info("stage profile", zap.String("stage", "sesame.decode"), zap.Uint64("count", 2),
		zap.Int64("malformed_total", 1000), zap.Int("unconfirmed_updates", 3),
		zap.Int64("projection_modules_estimated_bytes", 4321), zap.Int("projection_private_entries", 9),
		zap.String("message_id", "private-id"), zap.String("text", "private-message"),
		zap.Any("payload", map[string]string{"value": "private-payload"}), zap.Error(fmt.Errorf("private-error: %w", context.DeadlineExceeded)))
	require.NoError(t, w.Close())
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	for _, s := range []string{"private", "123456789"} {
		require.NotContains(t, string(data), s)
	}
	for _, s := range []string{"sesame.decode", "timeout", `"count":2`, `"malformed_total":1000`, `"unconfirmed_updates":3`, `"projection_modules_estimated_bytes":4321`} {
		require.Contains(t, string(data), s)
	}
}
