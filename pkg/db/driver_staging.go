// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package db

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
)

var stagingStateDir = "/state"

func NewDriver(cfg Config) (*entsql.Driver, error) {
	if cfg.Address != "" || cfg.Username != "" {
		return nil, errors.New("db: staging accepts only local storage")
	}
	if cfg.Password != "" {
		return nil, errors.New("db: staging does not accept database credentials")
	}
	location, err := stagingFile(cfg.Schema)
	if err != nil {
		return nil, err
	}
	driver, err := entsql.Open(dialect.SQLite, location.String())
	if err != nil {
		return nil, err
	}
	driver.DB().SetMaxOpenConns(1)
	return driver, nil
}

func stagingFile(owner string) (url.URL, error) {
	switch owner {
	case "commands", "modules", "loyalty", "users":
	default:
		return url.URL{}, errors.New("db: unsupported staging owner")
	}
	dir, err := os.Lstat(stagingStateDir)
	if err != nil {
		return url.URL{}, err
	}
	if !dir.IsDir() {
		return url.URL{}, errors.New("db: staging requires a state directory")
	}
	path := filepath.Join(stagingStateDir, owner+".sqlite")
	for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
		if err := checkStateFile(path + suffix); err != nil {
			return url.URL{}, err
		}
	}
	return url.URL{Scheme: "file", Path: path, RawQuery: "_fk=1&_busy_timeout=5000"}, nil
}

func checkStateFile(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("db: expected regular staging file %s", path)
	}
	return nil
}

func OpenAdmin(AdminConfig) (*sql.DB, error) {
	return nil, errors.New("db: administrative connections disabled in staging")
}
