// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"time"

	"ItsBagelBot/app/db/users/ent"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/db"
)

type Registration struct {
	ID          uint64
	Username    string
	DisplayName string
	Email       string
}

func (reg Registration) validate() error {
	if err := validateIdentity(reg.ID, reg.Username); err != nil {
		return err
	}
	return validate.Email(reg.Email)
}

func (r *Users) Register(ctx context.Context, reg Registration) error {
	if err := reg.validate(); err != nil {
		return err
	}
	name := displayName(reg.DisplayName).storable()
	var created bool
	change, err := db.WithQuery(ctx, func(ctx context.Context) (identityChange, error) {
		change, err := r.applyIdentity(ctx, reg.ID, reg.Username, name)
		if !change.changed && ent.IsNotFound(err) {
			created, err = r.createUser(ctx, reg, name)
		}
		return change, err
	})
	if err != nil {
		return err
	}
	if change.row != nil {
		return r.publishUserView(ctx, userView(change.row))
	}
	if created {
		r.analytics.Count(catalog.Lifecycle, "signup")
	}
	// Read the persisted creation timestamp for the account incarnation.
	return r.publishChanged(ctx, reg.ID)
}

func (r *Users) createUser(ctx context.Context, reg Registration, name displayName) (bool, error) {
	now := time.Now().UTC()
	state := &lifecycle.State{
		Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Active,
		AdmissionGeneration: 1, ChatRestriction: lifecycle.RestrictionNone,
		GrantHealth: lifecycle.GrantHealthy, LastEngagedAt: now,
	}
	delegations, err := db.WithTxResult(ctx, r.client, func(tx *ent.Tx) ([]*ent.Delegation, error) {
		err := tx.User.Create().
			SetID(reg.ID).
			SetUsername(reg.Username).
			SetDisplayName(string(name)).
			SetEmail(reg.Email).
			SetLifecycle(state).
			SetLifecycleState(state.RuntimeState).
			SetDormantAfter(now.Add(lifecycle.DormancyPeriod)).
			Exec(ctx)
		if err != nil {
			return nil, err
		}
		return eraseDelegations(ctx, tx, reg.ID)
	})
	if ent.IsConstraintError(err) {
		err = name.apply(r.client.User.UpdateOneID(reg.ID).SetUsername(reg.Username)).Exec(ctx)
		return false, err
	}
	if err != nil {
		return false, err
	}
	r.invalidateDelegations(reg.ID, delegations)
	return true, nil
}
