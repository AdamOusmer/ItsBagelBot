// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package logger_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/logger"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func logged(t *testing.T, write func(*zap.Logger)) map[string]any {
	t.Helper()
	stderr, global := os.Stderr, zap.L()
	defer func() { os.Stderr = stderr; zap.ReplaceGlobals(global) }()
	path := filepath.Join(t.TempDir(), "log")
	file, err := os.Create(path)
	require.NoError(t, err)
	os.Stderr = file
	write(logger.New("production"))
	require.NoError(t, file.Close())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	line := map[string]any{}
	require.NoError(t, codec.Unmarshal(data, &line), string(data))
	for _, key := range []string{"level", "timestamp", "caller", "message", "stacktrace"} {
		delete(line, key)
	}
	return line
}

func TestLogLinesKeepTheRequestAndHideThePerson(t *testing.T) {
	decode := codec.Unmarshal([]byte(`{"login":"feinberg","text":hello there}`), &map[string]string{})
	require.ErrorContains(t, decode, "feinberg")
	problem, _, _ := strings.Cut(decode.Error(), `\n`)
	tests := []struct {
		name   string
		fields []zap.Field
		want   map[string]any
	}{
		{"request and outcome", []zap.Field{
			zap.String("query", "10000 hours https://open.spotify.com/track/4iV5W9uYEdYUVa79Axb7Rh"), zap.String("track", "4iV5W9uYEdYUVa79Axb7Rh"),
			zap.String("gossip.provider", "mcsr"), zap.String("upstream_message", "Player command failed"), zap.Int("viewer_count", 41), zap.Bool("offered", true),
		}, map[string]any{
			"query": "10000 hours https://open.spotify.com/track/4iV5W9uYEdYUVa79Axb7Rh", "track": "4iV5W9uYEdYUVa79Axb7Rh",
			"gossip.provider": "mcsr", "upstream_message": "Player command failed", "viewer_count": 41.0, "offered": true,
		}},
		{"people", []zap.Field{
			zap.String("broadcaster_id", "123456789"), zap.Uint64("user_id", 123456789), zap.Uint64("channel", 123456789), zap.String("login", "feinberg"),
			zap.String("user_name", "Feinberg"), zap.Uint64("gifted_by", 123456789), zap.String("bot_user_id", "123456789"), zap.String("id", "feinberg"),
			zap.String("message_id", "8d2f"), zap.String("clip_id", "FunnyClip"), zap.String("device_id", "AA:BB"), zap.String("remote", "203.0.113.9:443"),
		}, map[string]any{}},
		{"content and secrets", []zap.Field{
			zap.String("text", "hello there"), zap.String("body", "hello there"), zap.ByteString("sample_payload", []byte("hello there")),
			zap.String("access_token", "abc"), zap.String("client_secret", "abc"), zap.Any("event", map[string]string{"login": "feinberg"}),
		}, map[string]any{}},
		{"ids inside values", []zap.Field{
			zap.String("subject", "twitch.chat.123456789.send"), zap.String("key", "timer:{123456789}:water"), zap.String("run_id", "0192f3a4-aaaa-7bbb-8ccc-0123456789ab"),
			zap.String("timer_id", "123456789:water"), zap.Strings("subjects", []string{"chat.123456789", "chat.>"}),
		}, map[string]any{
			"subject": "twitch.chat.[hidden].send", "key": "timer:{[hidden]}:water", "run_id": "0192f3a4-aaaa-7bbb-8ccc-0123456789ab",
			"timer_id": "[hidden]:water", "subjects": "[chat.[hidden] chat.>]",
		}},
		{"error text", []zap.Field{zap.Error(fmt.Errorf("lookup: %w", context.DeadlineExceeded))},
			map[string]any{"error": "lookup: context deadline exceeded", "error_class": "timeout"}},
		{"links in errors", []zap.Field{zap.Error(errors.New(`Get "https://name:pass@api.example.com/users/feinberg?key=abc": EOF`))},
			map[string]any{"error": `Get "https://api.example.com": EOF`, "error_class": "*errors.errorString"}},
		{"credentials in errors", []zap.Field{zap.String("reason", "Bearer abc.def refused, eyJhbGciOi.eyJzdWIiOi.c2ln, 0123456789abcdefghijklmnopqrstuv")},
			map[string]any{"reason": "[hidden] refused, [hidden], [hidden]"}},
		{"names in upstream text", []zap.Field{zap.String("upstream_message", `{"status":400,"user_login":"feinberg","mail":"a@example.com"} Duplicate entry 'feinberg' for key`)},
			map[string]any{"upstream_message": `{"status":400,"[hidden]","mail":"[hidden]"} Duplicate [hidden] for key`}},
		{"the hidden name in other fields", []zap.Field{zap.String("account", "feinberg"), zap.String("reason", "no stats for Feinberg")},
			map[string]any{"reason": "no stats for [hidden]"}},
		{"documents quoted by decode errors", []zap.Field{zap.Error(decode)},
			map[string]any{"error": problem, "error_class": fmt.Sprintf("%T", decode)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, logged(t, func(log *zap.Logger) { log.Info("line", tc.fields...) }))
		})
	}
}

func TestLoggerContextHidesThePersonInLaterLines(t *testing.T) {
	got := logged(t, func(log *zap.Logger) {
		log.With(zap.String("login", "feinberg"), zap.String("stage", "decode")).Info("line", zap.String("reason", "feinberg not found"))
	})
	require.Equal(t, map[string]any{"stage": "decode", "reason": "[hidden] not found"}, got)
}
