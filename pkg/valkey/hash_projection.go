// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strings"

	valkey_go "github.com/valkey-io/valkey-go"
)

type HashProjection struct {
	RowPrefix   string
	AliasPrefix string
	Marker      string
}

type ProjectionRow struct {
	Body        string
	AliasTarget string
	Projected   bool
}

var lookupAlias = valkey_go.NewLuaScriptReadOnly(`
local key = KEYS[1]
local row,alias,projected = unpack(redis.call('HMGET',key,ARGV[1],ARGV[2],ARGV[3]))
local target = false
if alias and alias ~= '' then
  target = redis.call('HGET',key,ARGV[4] .. alias)
end
return {row,target,projected}`)

func (h HashProjection) Read(ctx context.Context, client valkey_go.Client, ref HashField) (ProjectionRow, error) {
	if h.AliasPrefix == "" {
		return h.readDirect(ctx, client, ref)
	}

	row := h.RowPrefix + ref.Field
	args := []string{row, h.AliasPrefix + ref.Field, h.Marker, h.RowPrefix}
	fields, err := lookupAlias.Exec(ctx, client, []string{ref.Key}, args).AsStrSlice()
	if ReadScriptUnavailable(err) {
		fields, err = readAliasFields(ctx, client, ref.Key, args)
	}
	if err != nil {
		return ProjectionRow{}, err
	}
	return ProjectionRow{Body: fields[0], AliasTarget: fields[1], Projected: fields[2] == "1"}, nil
}

func (h HashProjection) readDirect(ctx context.Context, client valkey_go.Client, ref HashField) (ProjectionRow, error) {
	fields, err := client.Do(ctx, HMGetCmd(client, ref.Key, h.RowPrefix+ref.Field, h.Marker)).AsStrSlice()
	if err != nil {
		return ProjectionRow{}, err
	}
	return ProjectionRow{Body: fields[0], Projected: fields[1] == "1"}, nil
}

func readAliasFields(ctx context.Context, client valkey_go.Client, key string, args []string) ([]string, error) {
	fields, err := client.Do(ctx, HMGetCmd(client, key, args[:3]...)).AsStrSlice()
	if err != nil || fields[1] == "" {
		return fields, err
	}
	fields[1], err = client.Do(ctx, HGetCmd(client, key, args[3]+fields[1])).ToString()
	if valkey_go.IsValkeyNil(err) {
		return fields, nil
	}
	return fields, err
}

func ReadScriptUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if strings.Contains(err.Error(), "unknown command") {
		return true
	}
	return strings.Contains(err.Error(), "NOPERM")
}
