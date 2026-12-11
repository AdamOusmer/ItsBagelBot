// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"

	valkey_go "github.com/valkey-io/valkey-go"
)

const (
	consoleRevokedPrefix    = "session-revoked:"
	consoleRevokedAllPrefix = "session-revoked-all:"
)

type Revocation struct {
	SessionRevoked bool
	AllRevokedAt   string
}

func optionalString(res valkey_go.ValkeyResult) (string, bool, error) {
	value, err := res.ToString()
	if valkey_go.IsValkeyNil(err) {
		return "", false, nil
	}
	return value, err == nil, err
}

func RevokeConsoleSession(ctx context.Context, client valkey_go.Client, sid string, ttlSeconds int64) error {
	return Exec1(ctx, client, SetExSecondsCmd(client, StringWrite{Key: consoleRevokedPrefix + sid, Value: "1"}, max(1, ttlSeconds))).Error()
}

type UserRevocation struct {
	UserID        string
	AtUnixSeconds string
	TTLSeconds    int64
}

func RevokeConsoleUser(ctx context.Context, client valkey_go.Client, revocation UserRevocation) error {
	write := StringWrite{Key: consoleRevokedAllPrefix + revocation.UserID, Value: revocation.AtUnixSeconds}
	return Exec1(ctx, client, SetExSecondsCmd(client, write, max(1, revocation.TTLSeconds))).Error()
}

func ReadConsoleRevocation(ctx context.Context, client valkey_go.Client, sid, userID string) (Revocation, error) {
	cmds := []valkey_go.Completed{GetCmd(client, consoleRevokedAllPrefix+userID)}
	if sid != "" {
		cmds = append(cmds, GetCmd(client, consoleRevokedPrefix+sid))
	}
	results := ExecMulti(ctx, client, cmds...)
	allAt, _, err := optionalString(results[0])
	if err != nil {
		return Revocation{}, err
	}
	if len(results) == 1 {
		return Revocation{AllRevokedAt: allAt}, nil
	}
	_, hit, err := optionalString(results[1])
	return Revocation{SessionRevoked: hit, AllRevokedAt: allAt}, err
}
