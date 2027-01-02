// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"strings"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
)

type displayName string

func (d displayName) storable() displayName {
	if validate.DisplayName(string(d)) != nil {
		return ""
	}
	return d
}

func (d displayName) changes(existing *ent.User, username string) bool {
	if existing.Username != username {
		return true
	}
	return d != "" && existing.DisplayName != string(d)
}

func (d displayName) apply(upd *ent.UserUpdateOne) *ent.UserUpdateOne {
	if d == "" {
		return upd
	}
	return upd.SetDisplayName(string(d))
}

type identityChange struct {
	row     *ent.User
	prior   string
	changed bool
}

// A public identity lookup must never register a new account.
func (r *Users) SyncIdentity(ctx context.Context, id uint64, username, rawDisplayName string) (string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if err := validateIdentity(id, username); err != nil {
		return "", err
	}
	name := displayName(rawDisplayName).storable()
	change, err := db.WithQuery(ctx, func(ctx context.Context) (identityChange, error) {
		return r.applyIdentity(ctx, id, username, name)
	})
	if err != nil || !change.changed {
		return "", err
	}
	return change.prior, r.publishUserView(ctx, userView(change.row))
}

func validateIdentity(id uint64, username string) error {
	if err := validate.UserID(id); err != nil {
		return err
	}
	return validate.Username(username)
}

func (r *Users) applyIdentity(ctx context.Context, id uint64, username string, name displayName) (identityChange, error) {
	row, err := r.changedUserQuery(id).Only(ctx)
	if err != nil || !name.changes(row, username) {
		return identityChange{row: row}, err
	}
	change := identityChange{changed: true}
	if row.Username != username {
		change.prior = row.Username
	}
	change.row, err = name.apply(row.Update().SetUsername(username)).
		Select(user.FieldID, changedUserFields...).Save(ctx)
	return change, err
}
