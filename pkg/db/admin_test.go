// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package db

import (
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
)

func TestOpenAdminValidatesBeforeConnecting(t *testing.T) {
	_, _, caPEM := testCA(t)
	tests := []struct {
		name    string
		cfg     AdminConfig
		wantErr string
	}{
		{name: "rejects a missing CA", cfg: AdminConfig{Address: testDBAddr}, wantErr: "DB_CA_CERT is required"},
		{name: "rejects a non-PEM CA", cfg: AdminConfig{Address: testDBAddr, CACert: "not pem"}, wantErr: "valid PEM certificate"},
		{name: "rejects an address without a port", cfg: AdminConfig{Address: "10.0.0.4", CACert: string(caPEM)}, wantErr: "host:port"},
		{name: "rejects a client cert without its key", cfg: AdminConfig{Address: testDBAddr, CACert: string(caPEM), ClientCert: "cert"}, wantErr: "must be set together"},
		{name: "rejects an unparsable client key pair", cfg: AdminConfig{Address: testDBAddr, CACert: string(caPEM), ClientCert: "cert", ClientKey: "key"}, wantErr: "tls"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() { mysql.DeregisterTLSConfig(adminTLSConfigName) })

			pool, err := OpenAdmin(tc.cfg)

			require.ErrorContains(t, err, tc.wantErr)
			require.Nil(t, pool)
		})
	}
}

func TestOpenAdminReturnsASingleConnectionPool(t *testing.T) {
	_, _, caPEM := testCA(t)
	t.Cleanup(func() { mysql.DeregisterTLSConfig(adminTLSConfigName) })

	pool, err := OpenAdmin(AdminConfig{Address: testDBAddr, Username: "admin", Password: "pw", CACert: string(caPEM)})

	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	require.Equal(t, 1, pool.Stats().MaxOpenConnections)
}
