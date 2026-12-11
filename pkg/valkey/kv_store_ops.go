// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"errors"
	"strconv"

	valkey_go "github.com/valkey-io/valkey-go"
)

var ErrNotInteger = errors.New("valkey: value is not an integer")

const (
	incrementAbsent     = 0
	incrementApplied    = 1
	incrementNotInteger = 2

	incrementExistingBody = `
if redis.call('exists', KEYS[1]) == 0 then
	return {0, 0}
end
local reply = redis.pcall('incrby', KEYS[1], ARGV[1])
if type(reply) == 'table' then
	return {2, 0}
end
return {1, reply}`
)

var incrementExistingScript = NewScript(incrementExistingBody)

func IncrementExisting(ctx context.Context, client valkey_go.Client, key string, by int64) (int64, bool, error) {
	reply, err := incrementExistingScript.Exec(ctx, client, []string{key}, []string{strconv.FormatInt(by, 10)}).AsIntSlice()
	if err != nil || len(reply) != 2 {
		return 0, false, err
	}
	switch reply[0] {
	case incrementApplied:
		return reply[1], true, nil
	case incrementNotInteger:
		return 0, false, ErrNotInteger
	}
	return 0, false, nil
}
