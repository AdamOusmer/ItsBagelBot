// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strconv"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

var revisionedRowScript = NewScript(`
local current = redis.call('HGET', KEYS[1], ARGV[1])
if current == '' then return 0 end
if current and ARGV[2] ~= '' and cjson.decode(current).revision > tonumber(ARGV[3]) then return 0 end
redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
redis.call('EXPIRE', KEYS[1], ARGV[4], 'NX')
redis.call('EXPIRE', KEYS[1], ARGV[4], 'GT')
return 1`)

type RevisionedRow struct {
	Field    string
	Body     string
	Revision int64
}

type RevisionedRows struct {
	Key string
	TTL time.Duration
}

func (r RevisionedRows) Write(ctx context.Context, client valkey_go.Client, rows ...RevisionedRow) error {
	ttl := strconv.FormatInt(int64(r.TTL/time.Second), 10)
	calls := make([]ScriptCall, len(rows))
	for i, row := range rows {
		calls[i] = ScriptCall{
			Script: revisionedRowScript,
			Key:    r.Key,
			Args:   []string{row.Field, row.Body, strconv.FormatInt(row.Revision, 10), ttl},
		}
	}
	return firstError(RunScripts(ctx, client, calls))
}
