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

	"github.com/valkey-io/valkey-go"
)

const (
	commandFieldPrefix = "command:"
	aliasFieldPrefix   = "cmdalias:"
)

const commandsMarkerField = "commands:projected"

var commandsSection = sectionRead{prefix: commandFieldPrefix, marker: commandsMarkerField}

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

func (v *Store) SetCommand(ctx context.Context, dto data.CommandChangedDTO) error {
	defer segment(ctx, "HSET")()

	key := cache.UserKey(settingsKeyPrefix, dto.UserID)
	var body []byte
	usesOnly := dto.CommandID > 0 && dto.ChangeID == 0
	if !dto.Deleted && !usesOnly {
		var err error
		body, err = codec.Marshal(commandViewFromEvent(dto))
		if err != nil {
			return err
		}
	}
	args := []string{strconv.Itoa(dto.CommandID), strconv.Itoa(dto.Revision), strings.ToLower(dto.Name), strings.ToLower(dto.PreviousName), string(body), strconv.FormatInt(dto.Uses, 10), strconv.Itoa(int(DefaultTTL / time.Second)), strconv.Itoa(dto.ChangeID), strconv.FormatInt(dto.AccountCreatedAt, 10), strconv.FormatInt(dto.CreatedAt, 10)}
	return pkg_valkey.FoldCommand.Exec(ctx, v.primary, []string{key, watchtime.AdmissionKey(dto.UserID)}, args).Error()
}

func (v *Store) GetCommand(ctx context.Context, userID uint64, name string) (view CommandView, found bool, projected bool, err error) {
	defer segment(ctx, "HGET")()

	key := cache.UserKey(settingsKeyPrefix, userID)
	lname := strings.ToLower(name)

	res := pkg_valkey.ExecMulti(ctx, v.client,
		pkg_valkey.HGetCmd(v.client, key, commandFieldPrefix+lname),
		pkg_valkey.HGetCmd(v.client, key, aliasFieldPrefix+lname),
		pkg_valkey.HGetCmd(v.client, key, commandsMarkerField),
	)

	projected, err = markerProjected(res[2])
	if err != nil {
		return CommandView{}, false, false, err
	}

	view, found, err = decodeJSONField[CommandView](res[0])
	if err != nil {
		return CommandView{}, false, projected, err
	}
	if found {
		return view, true, true, nil
	}

	view, found, err = v.resolveAlias(ctx, key, res[1])
	if found && slices.ContainsFunc(view.Aliases, func(alias string) bool { return strings.EqualFold(alias, lname) }) {
		return view, true, true, nil
	}
	return CommandView{}, false, projected, err
}

func (v *Store) resolveAlias(ctx context.Context, key string, aliasRes valkey.ValkeyResult) (CommandView, bool, error) {
	primary, err := aliasRes.ToString()
	if err != nil {
		if valkey.IsValkeyNil(err) {
			return CommandView{}, false, nil
		}
		return CommandView{}, false, err
	}
	if primary == "" {
		return CommandView{}, false, nil
	}

	return decodeJSONField[CommandView](pkg_valkey.Exec1(ctx, v.client, pkg_valkey.HGetCmd(v.client, key, commandFieldPrefix+primary)))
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
	return getSection[CommandView](ctx, v.primary, userID, commandsSection)
}
