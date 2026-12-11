// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package slcb

import (
	"context"
	"database/sql"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	boundedRunLimit   = 20 * time.Second
	boundedAllocLimit = 1 << 30
)

var slowCellExpr = strings.TrimSuffix(strings.Repeat(`length(hex(zeroblob(500000 + length(name)))) + `, 20), " + ")

func craftedDB(t *testing.T, responseExpr string, rows int) []byte {
	t.Helper()
	return serializeDB(t, []string{`CREATE TABLE commands (name TEXT)`}, func(conn *sql.Conn) {
		mustExec(t, conn, `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?) INSERT INTO commands (name) SELECT 'c' || i FROM n`, rows)
		mustExec(t, conn, `ALTER TABLE commands ADD COLUMN response BLOB GENERATED ALWAYS AS (`+responseExpr+`) VIRTUAL`)
	})
}

func TestCraftedDatabasesStayBounded(t *testing.T) {
	cases := []struct {
		name         string
		responseExpr string
		rows         int
		deadline     time.Duration
		wantErr      bool
		wantWarn     string
	}{
		{"cell past the length limit is refused", `zeroblob(900000000)`, 1, time.Minute, false, "could not read"},
		{"slow cells hit the deadline", slowCellExpr, 20000, time.Second, true, ""},
		{"text budget stops the scan", `hex(zeroblob(5000 + length(name)))`, 20000, time.Minute, false, "holds too much text"},
		{"cells within the limit are cut before copying", `hex(zeroblob(2000 + length(name)))`, 3, time.Minute, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := craftedDB(t, tc.responseExpr, tc.rows)
			ctx, cancel := context.WithTimeout(context.Background(), tc.deadline)
			defer cancel()

			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			res, err := Parse(ctx, data)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)

			if elapsed > boundedRunLimit {
				t.Errorf("parse took %v, want under %v", elapsed, boundedRunLimit)
			}
			if grown := after.TotalAlloc - before.TotalAlloc; grown > boundedAllocLimit {
				t.Errorf("parse allocated %d bytes, want under %d", grown, boundedAllocLimit)
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error = %v", err, tc.wantErr)
			}
			if tc.wantWarn != "" && !hasMessageContaining(res.Diagnostics, tc.wantWarn) {
				t.Errorf("diagnostics = %+v, want one mentioning %q", res.Diagnostics, tc.wantWarn)
			}
		})
	}
}

func TestLongCellsAreCutToTheCellLimit(t *testing.T) {
	data := serializeDB(t, []string{`CREATE TABLE commands (name TEXT, response TEXT)`}, func(conn *sql.Conn) {
		mustExec(t, conn, `INSERT INTO commands VALUES ('hello', printf('%.*c', 9000, 'a'))`)
	})
	res := mustParse(t, data)
	if len(res.Manifest.Commands) != 1 {
		t.Fatalf("commands = %+v", res.Manifest.Commands)
	}
	if got := len(res.Manifest.Commands[0].Responses[0]); got > maxCellLen {
		t.Errorf("response is %d bytes, want at most %d", got, maxCellLen)
	}
}
