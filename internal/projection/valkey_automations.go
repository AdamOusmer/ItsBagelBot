// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"
)

const automationFieldPrefix = "automation:"

const automationsMarkerField = "automations:projected"

var automationsSection = pkg_valkey.HashProjection{RowPrefix: automationFieldPrefix, Marker: automationsMarkerField}

func (v *Store) SetAutomations(ctx context.Context, userID uint64, automations []automation.Automation) error {
	defer segment(ctx, "EVALSHA")()
	rows := make([]pkg_valkey.RevisionedRow, 0, len(automations))
	for _, a := range automations {
		body, err := codec.Marshal(a)
		if err != nil {
			return err
		}
		rows = append(rows, pkg_valkey.RevisionedRow{Field: automationFieldPrefix + a.ID, Body: string(body), Revision: a.Revision})
	}
	if err := v.writeAutomations(ctx, userID, rows...); err != nil {
		return err
	}
	key := cache.UserKey(settingsKeyPrefix, userID)
	marker := pkg_valkey.HashFieldValue{Field: automationsMarkerField, Value: "1"}
	return v.pipelineWithTTL(ctx, key, DefaultTTL, pkg_valkey.HSetCmd(v.client, key, marker))
}

func (v *Store) ApplyAutomation(ctx context.Context, dto data.AutomationChangedDTO) error {
	defer segment(ctx, "EVALSHA")()
	row := pkg_valkey.RevisionedRow{Field: automationFieldPrefix + dto.ID}
	if dto.Deleted || dto.Automation == nil {
		return v.writeAutomations(ctx, dto.UserID, row)
	}
	body, err := codec.Marshal(dto.Automation)
	if err != nil {
		return err
	}
	row.Body, row.Revision = string(body), dto.Automation.Revision
	return v.writeAutomations(ctx, dto.UserID, row)
}

func (v *Store) writeAutomations(ctx context.Context, userID uint64, rows ...pkg_valkey.RevisionedRow) error {
	section := pkg_valkey.RevisionedRows{Key: cache.UserKey(settingsKeyPrefix, userID), TTL: DefaultTTL}
	return section.Write(ctx, v.primary, rows...)
}

func (v *Store) GetAutomations(ctx context.Context, userID uint64) ([]automation.Automation, bool, error) {
	return getSection[automation.Automation](ctx, v.client, userID, automationsSection)
}

func (v *Store) AutomationsProjected(ctx context.Context, userID uint64) (bool, error) {
	defer segment(ctx, "HGET")()
	key := cache.UserKey(settingsKeyPrefix, userID)
	return markerProjected(pkg_valkey.Exec1(ctx, v.client, pkg_valkey.HGetCmd(v.client, key, automationsMarkerField)))
}
