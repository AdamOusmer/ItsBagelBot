// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"testing"

	"ItsBagelBot/internal/valkeytest"
	pkg_valkey "ItsBagelBot/pkg/valkey"
	"github.com/stretchr/testify/require"
)

func TestCommandLookupPreservesDirectNamesAndRejectsStaleAliases(t *testing.T) {
	client := valkeytest.Spawn(t)
	store := NewStore(client)
	applyCommand(t, store, commandDTO(42, "hello", "greeting", "hello2", "Hi"))
	applyCommand(t, store, commandDTO(42, "hello2", "direct"))
	seed := pkg_valkey.HSetCmd(client, "settings:42",
		pkg_valkey.HashFieldValue{Field: "cmdalias:stale", Value: "hello"},
		pkg_valkey.HashFieldValue{Field: "cmdalias:broken", Value: "unknown"},
	)
	require.NoError(t, client.Do(t.Context(), seed).Error())
	for name, want := range map[string]string{"HELLO2": "direct", "hi": "greeting", "stale": "", "broken": ""} {
		row, found, known, err := store.GetCommand(t.Context(), 42, name)
		require.NoError(t, err)
		require.Equal(t, want, row.Response)
		require.Equal(t, [2]bool{want != "", want != ""}, [2]bool{found, known})
	}
}

func TestCommandLookupReadOnlyCompatibility(t *testing.T) {
	for _, tc := range []struct {
		failure string
		wantErr bool
	}{
		{"NOPERM cannot execute EVAL_RO", false},
		{"unknown command 'EVAL_RO'", false},
		{"transport failure", true},
	} {
		store, f := newTestStore(t)
		f.seed("settings:81", fakeField{"cmdalias:hi", "hello"})
		f.seed("settings:81", fakeField{"command:hello", `{"name":"hello","aliases":["Hi"]}`})
		f.Fail(valkeytest.Failure{Cmd: "EVAL_RO", Message: tc.failure})
		row, found, _, err := store.GetCommand(t.Context(), 81, "hi")
		if tc.wantErr {
			require.Error(t, err)
			require.Zero(t, countOps(f, "HMGET"))
			continue
		}
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, "hello", row.Name)
	}
}
