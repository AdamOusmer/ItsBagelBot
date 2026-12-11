// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"crypto/tls"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	adminTLSConfigName = "admin-mysql"
	adminDialTimeout   = 5 * time.Second
)

var errAdminClientPair = errors.New("db: admin client certificate and key must be set together")

type AdminConfig struct {
	Address    string
	Username   string
	Password   string
	CACert     string
	ClientCert string
	ClientKey  string
}

func (c AdminConfig) clientCerts() ([]tls.Certificate, error) {
	cert, key := strings.TrimSpace(c.ClientCert), strings.TrimSpace(c.ClientKey)
	if (cert == "") != (key == "") {
		return nil, errAdminClientPair
	}
	if cert == "" {
		return nil, nil
	}
	pair, err := tls.X509KeyPair([]byte(cert), []byte(key))
	if err != nil {
		return nil, err
	}
	return []tls.Certificate{pair}, nil
}

func OpenAdmin(cfg AdminConfig) (*sql.DB, error) {
	tlsConfig, err := newTLSConfig([]byte(cfg.CACert), cfg.Address, cfg.clientCerts)
	if err != nil {
		return nil, err
	}
	if err := mysql.RegisterTLSConfig(adminTLSConfigName, tlsConfig); err != nil {
		return nil, err
	}

	mc := mysql.NewConfig()
	mc.Net = "tcp"
	mc.Addr = cfg.Address
	mc.User = cfg.Username
	mc.Passwd = cfg.Password
	mc.TLSConfig = adminTLSConfigName
	mc.InterpolateParams = true
	mc.Timeout = adminDialTimeout
	mc.ReadTimeout = readTimeout
	mc.WriteTimeout = writeTimeout

	connector, err := newInstrumentedConnector(mc)
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(connector)
	pool.SetMaxOpenConns(1)
	return pool, nil
}
