// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

type AdminConfig struct {
	Address    string
	Username   string
	Password   string
	CACert     string
	ClientCert string
	ClientKey  string
}
