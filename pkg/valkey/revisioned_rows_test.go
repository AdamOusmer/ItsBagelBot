// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
)

func TestRevisionedRowsKeepTheNewestRowAndDeleteForGood(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := t.Context()
	rows := RevisionedRows{Key: "test:revisionedrows:" + testUniqueKey(t), TTL: time.Minute}

	for _, step := range []struct {
		name string
		row  RevisionedRow
		want string
	}{
		{"first save", RevisionedRow{Field: "row", Body: `{"revision":2}`, Revision: 2}, `{"revision":2}`},
		{"older save", RevisionedRow{Field: "row", Body: `{"revision":1}`, Revision: 1}, `{"revision":2}`},
		{"same revision", RevisionedRow{Field: "row", Body: `{"revision":2,"again":true}`, Revision: 2}, `{"revision":2,"again":true}`},
		{"newer save", RevisionedRow{Field: "row", Body: `{"revision":3}`, Revision: 3}, `{"revision":3}`},
		{"deletion", RevisionedRow{Field: "row"}, ""},
		{"save after deletion", RevisionedRow{Field: "row", Body: `{"revision":4}`, Revision: 4}, ""},
	} {
		require.NoError(t, rows.Write(ctx, client, step.row), step.name)
		got, err := client.Do(ctx, HGetCmd(client, rows.Key, "row")).ToString()
		require.NoError(t, err, step.name)
		require.Equal(t, step.want, got, step.name)
	}

	ttl, err := client.Do(ctx, client.B().Ttl().Key(rows.Key).Build()).AsInt64()
	require.NoError(t, err)
	require.Positive(t, ttl)
}
