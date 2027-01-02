// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/db"
)

var changedUserFields = []string{
	user.FieldUsername, user.FieldDisplayName, user.FieldCreatedAt, user.FieldStateRevision, user.FieldLifecycle,
	user.FieldIsActive, user.FieldBanned, user.FieldStatus, user.FieldSubscriptionSource, user.FieldLocale,
	user.FieldCommandsPageHidden, user.FieldLeaderboardPageHidden, user.FieldSongqueuePageHidden, user.FieldCreatorCode, user.FieldAlpha,
}

func (r *Users) changedUserQuery(id uint64) *ent.UserSelect {
	return r.client.User.Query().Where(user.IDEQ(id)).Select(changedUserFields...)
}

func (r *Users) publishChanged(ctx context.Context, id uint64) error {
	row, err := db.WithRead(ctx, func(ctx context.Context) (*ent.User, error) {
		return r.changedUserQuery(id).Only(ctx)
	})
	if err != nil {
		r.Invalidate(id)
		return err
	}
	return r.publishUserView(ctx, userView(row))
}

func (r *Users) publishUserView(ctx context.Context, view UserView) error {
	err := bus.PublishJSON(ctx, r.pub, data.SubjectUserChanged, changedDTO(view))
	r.invalidations.Publish(invalidate.ScopeStatus, view.ID)
	return err
}

func changedDTO(view UserView) data.UserChangedDTO {
	return data.UserChangedDTO{
		Lifecycle:             view.Lifecycle,
		VoicePlan:             string(voiceplan.PlanFor(view.Status, view.SubscriptionSource, view.IsActive, view.Banned)),
		UserID:                view.ID,
		AccountCreatedAt:      view.AccountCreatedAt,
		StateRevision:         view.StateRevision,
		Username:              view.Username,
		IsActive:              view.IsActive,
		Status:                view.Status,
		Banned:                view.Banned,
		Locale:                view.Locale,
		CommandsPageHidden:    view.CommandsPageHidden,
		LeaderboardPageHidden: view.LeaderboardPageHidden,
		SongQueuePageHidden:   view.SongQueuePageHidden,
		CreatorCode:           view.CreatorCodeText(),
		Alpha:                 view.Alpha,
	}
}

func (r *Users) Reproject(ctx context.Context) error {
	const pageSize = 500
	var afterID uint64
	for {
		rows, err := db.WithQuery(ctx, func(ctx context.Context) ([]*ent.User, error) {
			return r.client.User.Query().
				Where(user.IDGT(afterID)).
				Order(ent.Asc(user.FieldID)).
				Limit(pageSize).
				Select(changedUserFields...).
				All(ctx)
		})
		if err != nil {
			return err
		}

		if err := r.publishReprojectedPage(ctx, rows); err != nil {
			return err
		}

		if len(rows) < pageSize {
			return nil
		}

		afterID = rows[len(rows)-1].ID
	}
}

func (r *Users) publishReprojectedPage(ctx context.Context, rows []*ent.User) error {
	for _, row := range rows {
		view := userView(row)
		if row.Lifecycle == nil {
			view.Lifecycle = nil
			view.CommandsPageHidden, view.LeaderboardPageHidden, view.SongQueuePageHidden = false, false, false
			view.Alpha = false
		}
		if err := bus.PublishJSON(ctx, r.pub, data.SubjectUserChanged, changedDTO(view)); err != nil {
			return err
		}
	}
	return nil
}
