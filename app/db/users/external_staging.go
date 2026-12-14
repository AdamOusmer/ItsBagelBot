// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package main

import (
	"context"

	"ItsBagelBot/app/db/users/campaign"
	"ItsBagelBot/app/db/users/repository"
	"go.uber.org/zap"
)

func wireErasure(_ context.Context, _ *repository.Users, log *zap.Logger) {
	log.Info("staging account deletion is local, with external ledger and Twitch revocation disabled")
}

func newCampaignService(*repository.Users, *zap.Logger) *campaign.Service { return nil }
