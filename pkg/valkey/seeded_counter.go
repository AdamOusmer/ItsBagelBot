// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strconv"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

var (
	seededCounterKeyScript = valkey_go.NewLuaScript(`
if redis.call('EXISTS', KEYS[1]) == 0 then
  if ARGV[1] == '' then return false end
  redis.call('SET', KEYS[1], ARGV[1])
end
local value = redis.call('INCRBY', KEYS[1], ARGV[2])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return value`)
	seededCounterFieldScript = valkey_go.NewLuaScript(`
if redis.call('HEXISTS', KEYS[1], ARGV[1]) == 0 then
  if ARGV[2] == '' then return false end
  redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
end
local value = redis.call('HINCRBY', KEYS[1], ARGV[1], ARGV[3])
redis.call('EXPIRE', KEYS[1], ARGV[4])
return value`)
)

// SeededCounter increments a counter that seeds itself from an external source of truth the first time it is touched.
// Field empty means a plain key counter; Field set means one field of a hash counter.
type SeededCounter struct {
	Key   string
	Field string
	TTL   time.Duration
}

// Bump increments the counter by delta, seeding it with seed() only when it must create the counter.
func (c SeededCounter) Bump(ctx context.Context, client valkey_go.Client, delta int64, seed func() (int64, error)) (int64, error) {
	value, err := c.bump(ctx, client, delta, "")
	if !valkey_go.IsValkeyNil(err) {
		return value, err
	}
	initial, err := seed()
	if err != nil {
		return 0, err
	}
	return c.bump(ctx, client, delta, strconv.FormatInt(initial, 10))
}

func (c SeededCounter) bump(ctx context.Context, client valkey_go.Client, delta int64, seed string) (int64, error) {
	script, args := seededCounterKeyScript, make([]string, 0, 4)
	if c.Field != "" {
		script, args = seededCounterFieldScript, append(args, c.Field)
	}
	args = append(args, seed, strconv.FormatInt(delta, 10), strconv.FormatInt(int64(c.TTL.Seconds()), 10))
	return script.Exec(ctx, client, []string{c.Key}, args).AsInt64()
}
