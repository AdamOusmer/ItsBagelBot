// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strconv"
)

type projectedUser struct {
	Status string
	Active bool
	Banned bool
	Known  bool
}

func (s *Services) projectedUser(ctx context.Context, userID string) (projectedUser, error) {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return projectedUser{}, err
	}
	status, active, banned, _, _, err := s.Projection.GetUser(ctx, id)
	if err != nil {
		return projectedUser{}, err
	}
	return projectedUser{Status: status, Active: active, Banned: banned, Known: status != ""}, nil
}
