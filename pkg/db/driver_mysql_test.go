// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package db

import (
	"context"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
)

func TestNewDriverRejectsUnusableTLSConfiguration(t *testing.T) {
	_, _, caPEM := testCA(t)
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{name: "rejects a missing pinned CA", wantErr: "DB_CA_CERT is required"},
		{name: "rejects a blank pinned CA", env: map[string]string{"DB_CA_CERT": " \n\t"}, wantErr: "DB_CA_CERT is required"},
		{name: "rejects a non-PEM pinned CA", env: map[string]string{"DB_CA_CERT": "not pem"}, wantErr: "DB_CA_CERT did not contain a valid PEM certificate"},
		{name: "rejects a client cert without its key", env: map[string]string{"DB_CA_CERT": string(caPEM), "DB_CLIENT_CERT": "cert"}, wantErr: "must both be set or both empty"},
		{name: "rejects an unparsable client key pair", env: map[string]string{"DB_CA_CERT": string(caPEM), "DB_CLIENT_CERT": "cert", "DB_CLIENT_KEY": "key"}, wantErr: "client key pair"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() { mysql.DeregisterTLSConfig(tlsConfigName) })
			for key, value := range tc.env {
				t.Setenv(key, value)
			}

			driver, err := NewDriver(Config{Address: testDBAddr, Schema: "test_schema"})

			require.ErrorContains(t, err, tc.wantErr)
			require.Nil(t, driver)
		})
	}
}

func TestNewDriverOpensPoolWhoseHealthProbeReportsAnUnreachableServer(t *testing.T) {
	_, _, caPEM := testCA(t)
	t.Setenv("DB_CA_CERT", string(caPEM))
	t.Cleanup(func() { mysql.DeregisterTLSConfig(tlsConfigName) })

	driver, err := NewDriver(Config{Address: "127.0.0.1:1", Schema: "test_schema", MaxConns: 2})
	require.NoError(t, err)

	err = HealthCheck("mysql", driver.DB()).Probe(context.Background())

	require.ErrorContains(t, err, "db: keepalive")

	require.NoError(t, driver.Close())
	require.Eventually(t, func() bool {
		_, running := keepAliveFor(driver.DB())
		return !running
	}, time.Second, time.Millisecond)
}
