// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package consoletest

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"testing"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/session"
)

func OfflineRevocations(t *testing.T) *session.Revocations {
	t.Helper()
	client, _ := valkey_go.NewClient(valkey_go.ClientOption{
		InitAddress: []string{"offline:0"}, ForceSingleClient: true, DisableCache: true, DisableRetry: true,
		DialCtxFn: func(context.Context, string, *net.Dialer, *tls.Config) (net.Conn, error) {
			return nil, errors.New("offline")
		},
	})
	t.Cleanup(client.Close)
	return session.NewRevocations(client, zap.NewNop())
}
