// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"
)

const (
	commandFieldPrefix = "command:"
	aliasFieldPrefix   = "cmdalias:"
)

const commandsMarkerField = "commands:projected"

type CommandFold struct {
	Keys    []string
	Refresh bool
}

type CommandView = contract.CommandView

func commandViewFromEvent(dto data.CommandChangedDTO) CommandView {
	allowed := ""
	if dto.AllowedUserID != 0 {
		allowed = strconv.FormatUint(dto.AllowedUserID, 10)
	}
	return CommandView{
		AccountCreatedAt: dto.AccountCreatedAt, CommandID: dto.CommandID, Revision: dto.Revision,
		Name:             dto.Name,
		Aliases:          dto.Aliases,
		Response:         dto.Response,
		IsActive:         dto.IsActive,
		StreamOnlineOnly: dto.StreamOnlineOnly,
		Perm:             dto.Perm,
		Cooldown:         dto.Cooldown,
		UserCooldown:     dto.UserCooldown,
		AllowedUserID:    allowed,
		Uses:             dto.Uses,
		BumpCounter:      dto.BumpCounter,
		CreatedAt:        dto.CreatedAt,
	}
}

func (v *Store) SetCommand(ctx context.Context, dto data.CommandChangedDTO) (CommandFold, error) {
	defer segment(ctx, "HSET")()

	key := cache.UserKey(settingsKeyPrefix, dto.UserID)
	var body []byte
	usesOnly := dto.CommandID > 0 && dto.ChangeID == 0
	if !dto.Deleted && !usesOnly {
		var err error
		body, err = codec.Marshal(commandViewFromEvent(dto))
		if err != nil {
			return CommandFold{}, err
		}
	}
	args := []string{strconv.Itoa(dto.CommandID), strconv.Itoa(dto.Revision), strings.ToLower(dto.Name), strings.ToLower(dto.PreviousName), string(body), strconv.FormatInt(dto.Uses, 10), strconv.Itoa(int(DefaultTTL / time.Second)), strconv.Itoa(dto.ChangeID), strconv.FormatInt(dto.AccountCreatedAt, 10), strconv.FormatInt(dto.CreatedAt, 10)}
	result, err := pkg_valkey.FoldCommand.Exec(ctx, v.primary, []string{key, watchtime.AdmissionKey(dto.UserID)}, args).ToMessage()
	if err != nil {
		return CommandFold{}, err
	}
	if result.IsArray() {
		keys, err := result.AsStrSlice()
		return CommandFold{Keys: keys}, err
	}
	if usesOnly {
		return CommandFold{Keys: append([]string{dto.Name}, dto.Aliases...)}, nil
	}
	const refreshAfterChurn = 2
	outcome, err := result.AsInt64()
	return CommandFold{Refresh: outcome == refreshAfterChurn}, err
}

func (v *Store) GetCommand(ctx context.Context, userID uint64, name string) (CommandView, bool, bool, error) {
	defer segment(ctx, "EVAL_RO")()
	ref := pkg_valkey.HashField{Key: cache.UserKey(settingsKeyPrefix, userID), Field: strings.ToLower(name)}
	section := pkg_valkey.HashProjection{RowPrefix: commandFieldPrefix, AliasPrefix: aliasFieldPrefix, Marker: commandsMarkerField}
	row, err := section.Read(ctx, v.client, ref)
	if err != nil {
		return CommandView{}, false, false, err
	}
	if view, found := decodeRow[CommandView](row.Body); found {
		return view, true, true, nil
	}
	alias, found := decodeRow[CommandView](row.AliasTarget)
	if found && slices.ContainsFunc(alias.Aliases, func(name string) bool { return strings.EqualFold(name, ref.Field) }) {
		return alias, true, true, nil
	}
	return CommandView{}, false, row.Projected, nil
}

func (v *Store) SetCommandsWithTTL(ctx context.Context, userID uint64, snapshot contract.CommandsReply, ttl time.Duration) error {
	defer segment(ctx, "HSET")()
	args := make([]string, 2, 2+2*len(snapshot.Commands))
	args[0] = strconv.Itoa(snapshot.ChangeID)
	args[1] = strconv.FormatInt(max(1, int64(ttl/time.Second)), 10)
	for _, cmd := range snapshot.Commands {
		body, err := codec.Marshal(cmd)
		if err != nil {
			return err
		}
		args = append(args, strings.ToLower(cmd.Name), string(body))
	}
	key := cache.UserKey(settingsKeyPrefix, userID)
	return pkg_valkey.SeedCommands.Exec(ctx, v.primary, []string{key, watchtime.AdmissionKey(userID)}, args).Error()
}

func (v *Store) GetCommandsPrimary(ctx context.Context, userID uint64) ([]CommandView, bool, error) {
	defer segment(ctx, "HSCAN")()
	key := cache.UserKey(settingsKeyPrefix, userID)
	values, err := pkg_valkey.ReadCommands.Exec(ctx, v.primary, []string{key}, nil).AsStrSlice()
	if err != nil {
		return nil, false, err
	}
	rows := make([]CommandView, 0, len(values)-1)
	for _, value := range values[1:] {
		var row CommandView
		if codec.Unmarshal([]byte(value), &row) == nil {
			rows = append(rows, row)
		}
	}
	return rows, values[0] == "1", nil
}
