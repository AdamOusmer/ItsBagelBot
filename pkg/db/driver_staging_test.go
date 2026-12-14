// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func IsolateStaging(t *testing.T) string {
	t.Helper()
	require.Equal(t, "/state", stagingStateDir)
	stagingStateDir = t.TempDir()
	t.Cleanup(func() { stagingStateDir = "/state" })
	return stagingStateDir
}

func TestStagingRejectsOtherDatabases(t *testing.T) {
	dir := IsolateStaging(t)
	for _, cfg := range []Config{
		{},
		{Schema: "billing"},
		{Schema: "../users"},
		{Schema: "users?mode=memory"},
		{Schema: "users", Address: "localhost:3306"},
		{Schema: "users", Username: "owner"},
		{Schema: "users", Password: "ignored"},
	} {
		driver, err := NewDriver(cfg)
		require.Error(t, err)
		require.Nil(t, driver)
	}
	_, err := OpenAdmin(AdminConfig{})
	require.Error(t, err)
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, files)
}

func TestStagingRejectsRedirectedDatabaseFiles(t *testing.T) {
	dir := IsolateStaging(t)
	outside := filepath.Join(t.TempDir(), "outside")
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "commands.sqlite")))
	_, err := NewDriver(Config{Schema: "commands"})
	require.Error(t, err)
	require.NoFileExists(t, outside)
}
