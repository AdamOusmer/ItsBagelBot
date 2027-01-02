// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/delegation"
	"ItsBagelBot/app/db/users/ent/predicate"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/entutil"

	"entgo.io/ent/dialect/sql"
)

type DelegationView struct {
	Token         string   `json:"token"`
	OwnerID       uint64   `json:"owner_id"`
	OwnerLogin    string   `json:"owner_login"`
	Sections      []string `json:"sections"`
	DelegateID    uint64   `json:"delegate_id"`
	DelegateLogin string   `json:"delegate_login"`
	Consumed      bool     `json:"consumed"`
}

type DelegationLink struct {
	Token      string
	OwnerID    uint64
	OwnerLogin string
	Sections   []string
	ExpiresAt  *time.Time
}

var ErrDelegationNotFound = errors.New("not found")

type delegationIdentity struct {
	id    uint64
	login string
}

func toDelegationView(d *ent.Delegation) DelegationView {
	return DelegationView{
		Token:         d.Token,
		OwnerID:       d.OwnerID,
		OwnerLogin:    d.OwnerLogin,
		Sections:      d.Sections,
		DelegateID:    d.DelegateID,
		DelegateLogin: d.DelegateLogin,
		Consumed:      d.ConsumedAt != nil,
	}
}

func (r *Users) CreateDelegation(ctx context.Context, link DelegationLink) error {
	return db.WithExec(ctx, func(ctx context.Context) error {
		c := r.client.Delegation.Create().
			SetToken(link.Token).
			SetOwnerID(link.OwnerID).
			SetOwnerLogin(link.OwnerLogin).
			SetSections(link.Sections).
			SetNillableExpiresAt(link.ExpiresAt)
		_, err := c.Save(ctx)
		return err
	})
}

func (r *Users) GetDelegation(ctx context.Context, token string) (DelegationView, error) {
	d, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(delegation.TokenEQ(token)).
			Only(ctx)
	})
	if err != nil {
		return DelegationView{}, err
	}
	return toDelegationView(d), nil
}

func (r *Users) ConsumeDelegation(ctx context.Context, token string, delegateID uint64, delegateLogin string) (DelegationView, error) {
	now := time.Now()

	d, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(delegation.TokenEQ(token)).
			Only(ctx)
	})
	if err != nil {
		return DelegationView{}, err
	}
	if d.OwnerID == delegateID {
		return DelegationView{}, errors.New("cannot delegate to yourself")
	}
	if d.ConsumedAt != nil {
		return DelegationView{}, errors.New("link already used")
	}
	if d.ExpiresAt != nil && now.After(*d.ExpiresAt) {
		return DelegationView{}, errors.New("link already used")
	}

	delegate := delegationIdentity{delegateID, delegateLogin}
	held, err := r.heldGrant(ctx, d.OwnerID, delegateID)
	if err != nil {
		return DelegationView{}, err
	}
	if held != nil {
		return r.replaceSections(ctx, held, d)
	}
	return r.bindDelegation(ctx, d, delegate, now)
}

func (r *Users) heldGrant(ctx context.Context, ownerID, delegateID uint64) (*ent.Delegation, error) {
	grant, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(
				delegation.OwnerIDEQ(ownerID),
				delegation.DelegateIDEQ(delegateID),
				delegation.ConsumedAtNotNil(),
			).
			First(ctx)
	})
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return grant, err
}

func (r *Users) replaceSections(ctx context.Context, held, link *ent.Delegation) (DelegationView, error) {
	updated, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Delegation, error) {
		return db.WithTxResult(ctx, r.client, func(tx *ent.Tx) (*ent.Delegation, error) {
			return moveSections(ctx, tx, held, link)
		})
	})
	if err != nil {
		return DelegationView{}, err
	}
	return toDelegationView(updated), nil
}

func moveSections(ctx context.Context, tx *ent.Tx, held, link *ent.Delegation) (*ent.Delegation, error) {
	used, err := tx.Delegation.Delete().Where(delegation.TokenEQ(link.Token), delegation.ConsumedAtIsNil()).Exec(ctx)
	if err != nil {
		return nil, err
	}
	if used == 0 {
		return nil, errors.New("link already used")
	}
	return tx.Delegation.UpdateOneID(held.ID).SetSections(link.Sections).Save(ctx)
}

// Must stay gated on consumed_at IS NULL so concurrent racers cannot both win.
func (r *Users) bindDelegation(ctx context.Context, d *ent.Delegation, delegate delegationIdentity, now time.Time) (DelegationView, error) {
	n, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		return r.client.Delegation.Update().
			Where(
				delegation.TokenEQ(d.Token),
				delegation.ConsumedAtIsNil(),
			).
			SetDelegateID(delegate.id).
			SetDelegateLogin(delegate.login).
			SetConsumedAt(now).
			Save(ctx)
	})
	if err != nil {
		return DelegationView{}, err
	}
	if n == 0 {
		return DelegationView{}, errors.New("link already used")
	}

	d.DelegateID = delegate.id
	d.DelegateLogin = delegate.login
	d.ConsumedAt = &now
	return toDelegationView(d), nil
}

func (r *Users) ListDelegationsByOwner(ctx context.Context, ownerID uint64) ([]DelegationView, error) {
	return r.listDelegations(ctx, delegation.OwnerIDEQ(ownerID))
}

func (r *Users) ListAccessByDelegate(ctx context.Context, delegateID uint64) ([]DelegationView, error) {
	return r.listDelegations(ctx, delegation.And(delegation.DelegateIDEQ(delegateID), delegation.ConsumedAtNotNil()))
}

func (r *Users) listDelegations(ctx context.Context, filter predicate.Delegation) ([]DelegationView, error) {
	rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(filter).
			Order(ent.Desc(delegation.FieldCreatedAt)).
			All(ctx)
	})
	if err != nil {
		return nil, err
	}
	out := make([]DelegationView, 0, len(rows))
	for _, d := range rows {
		out = append(out, toDelegationView(d))
	}
	return out, nil
}

func eraseDelegations(ctx context.Context, tx *ent.Tx, id uint64) ([]*ent.Delegation, error) {
	involved := delegation.Or(delegation.OwnerIDEQ(id), delegation.DelegateIDEQ(id))
	erased, err := tx.Delegation.Query().Where(involved, entutil.ForUpdate).All(ctx)
	if err != nil {
		return nil, err
	}
	_, err = tx.Delegation.Delete().Where(involved).Exec(ctx)
	return erased, err
}

func (r *Users) CleanupDelegations(ctx context.Context, _ time.Time) (int, error) {
	orphaned, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(delegation.Or(
				withoutAccount(delegation.FieldOwnerID),
				delegation.And(delegation.DelegateIDNEQ(0), withoutAccount(delegation.FieldDelegateID)),
			)).
			All(ctx)
	})
	if err != nil || len(orphaned) == 0 {
		return 0, err
	}
	ids := make([]int, 0, len(orphaned))
	for _, d := range orphaned {
		ids = append(ids, d.ID)
	}
	deleted, err := db.WithQuery(ctx, r.client.Delegation.Delete().Where(delegation.IDIn(ids...)).Exec)
	if err != nil {
		return 0, err
	}
	r.invalidateDelegations(0, orphaned)
	return deleted, nil
}

func withoutAccount(idColumn string) predicate.Delegation {
	return func(s *sql.Selector) {
		accounts := sql.Table(user.Table)
		s.Where(sql.NotExists(sql.Select(accounts.C(user.FieldID)).From(accounts).
			Where(sql.ColumnsEQ(accounts.C(user.FieldID), s.C(idColumn)))))
	}
}

func (r *Users) invalidateDelegations(id uint64, erased []*ent.Delegation) {
	affected := map[uint64]struct{}{id: {}}
	for _, d := range erased {
		affected[d.OwnerID] = struct{}{}
		affected[d.DelegateID] = struct{}{}
	}
	delete(affected, 0)
	for userID := range affected {
		r.invalidations.Publish(invalidate.ScopeDelegation, userID)
	}
}

func (r *Users) UpdateDelegationSections(ctx context.Context, token string, ownerID uint64, sections []string) (uint64, error) {
	return r.changeDelegation(ctx, delegationChange{token: token, ownerID: ownerID, sections: sections})
}

func (r *Users) RevokeDelegation(ctx context.Context, token string, ownerID uint64) (uint64, error) {
	return r.changeDelegation(ctx, delegationChange{token: token, ownerID: ownerID, revoke: true})
}

type delegationChange struct {
	token    string
	ownerID  uint64
	sections []string
	revoke   bool
}

func (r *Users) changeDelegation(ctx context.Context, change delegationChange) (uint64, error) {
	d, err := db.WithQuery(ctx, func(ctx context.Context) (*ent.Delegation, error) {
		return r.client.Delegation.Query().
			Where(
				delegation.TokenEQ(change.token),
				delegation.OwnerIDEQ(change.ownerID),
			).
			Only(ctx)
	})
	if ent.IsNotFound(err) {
		return 0, ErrDelegationNotFound
	}
	if err != nil {
		return 0, err
	}
	var delegateID uint64
	if d.ConsumedAt != nil {
		delegateID = d.DelegateID
	}
	err = db.WithExec(ctx, func(ctx context.Context) error {
		if change.revoke {
			return r.client.Delegation.DeleteOne(d).Exec(ctx)
		}
		return d.Update().SetSections(change.sections).Exec(ctx)
	})
	if err != nil {
		return 0, err
	}

	return delegateID, nil
}

func (r *Users) OptOutDelegation(ctx context.Context, ownerID uint64, delegateID uint64) error {
	n, err := db.WithQuery(ctx, func(ctx context.Context) (int, error) {
		return r.client.Delegation.Delete().
			Where(
				delegation.OwnerIDEQ(ownerID),
				delegation.DelegateIDEQ(delegateID),
				delegation.ConsumedAtNotNil(),
			).
			Exec(ctx)
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("not found")
	}

	return nil
}
