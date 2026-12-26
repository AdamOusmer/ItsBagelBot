// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/db/users/repository"
	giveaways "ItsBagelBot/internal/domain/rpc/giveaways"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"
)

func SubscribeGiveaways(w Wiring) error {
	rpc := giveawayRPC{w: w}
	budgeted := w.Within(giveawayBudget)
	if err := bus.Serve(budgeted, giveaways.UsersPoolSubject, rpc.pool); err != nil {
		return err
	}
	if err := bus.Serve(budgeted, giveaways.UsersCoverageSubject, rpc.coverage); err != nil {
		return err
	}
	if err := bus.Serve(budgeted, giveaways.UsersPrepareSubject, rpc.prepare); err != nil {
		return err
	}
	if err := bus.Serve(budgeted, giveaways.UsersCommitSubject, rpc.commit); err != nil {
		return err
	}
	return bus.Serve(budgeted, giveaways.UsersCancelSubject, rpc.cancel)
}

type giveawayRPC struct {
	w Wiring
}

func (g giveawayRPC) pool(ctx context.Context, req usersrpc.GiveawayPoolRequest) usersrpc.GiveawayPoolReply {
	snapshot, err := g.w.Repo.GiveawayPoolSnapshot(ctx, req.CreatedBefore)
	if err != nil {
		return usersrpc.GiveawayPoolReply{Refusal: refusal(err)}
	}
	return usersrpc.GiveawayPoolReply{Candidates: snapshot.Candidates, Excluded: snapshot.Excluded, SnapshotAt: snapshot.SnapshotAt,
		RuleVersion: snapshot.RuleVersion, Counts: giveawayCounts(snapshot.Counts)}
}

func giveawayCounts(c repository.GiveawayPoolCounts) usersrpc.GiveawayPoolCounts {
	return usersrpc.GiveawayPoolCounts{Total: c.Total, Eligible: c.Eligible, Banned: c.Banned,
		Inactive: c.Inactive, NotOnboarded: c.NotOnboarded, TestAccount: c.TestAccount,
		VIP: c.VIP, CurrentStaff: c.CurrentStaff}
}

func (g giveawayRPC) coverage(ctx context.Context, req usersrpc.GiveawayCoverageRequest) usersrpc.GiveawayCoverageReply {
	id, err := bus.UserID(req.UserID)
	if err != nil {
		return usersrpc.GiveawayCoverageReply{Refusal: refusal(err)}
	}
	now := req.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	view, err := g.w.Repo.PremiumCoverage(ctx, id, now)
	if errors.Is(err, repository.ErrUserNotFound) {
		return g.missingAccount(ctx, id, req.ErasedSince)
	}
	if err != nil {
		return usersrpc.GiveawayCoverageReply{Refusal: refusal(err)}
	}
	return usersrpc.GiveawayCoverageReply{Coverage: &view}
}

func (g giveawayRPC) missingAccount(ctx context.Context, id uint64, since time.Time) usersrpc.GiveawayCoverageReply {
	erased, err := g.w.Repo.ErasedSince(ctx, id, since)
	if err != nil {
		return usersrpc.GiveawayCoverageReply{Refusal: refusal(err)}
	}
	if !erased {
		return usersrpc.GiveawayCoverageReply{Refusal: refusal(repository.ErrUserNotFound)}
	}
	return usersrpc.GiveawayCoverageReply{Erased: true}
}

func (g giveawayRPC) prepare(ctx context.Context, req usersrpc.PreparePremiumGrantRequest) usersrpc.PreparePremiumGrantReply {
	grant, err := g.w.Repo.PreparePremiumGrant(ctx, req)
	if err != nil {
		return usersrpc.PreparePremiumGrantReply{Refusal: refusal(err)}
	}
	return usersrpc.PreparePremiumGrantReply{Grant: &grant}
}

func (g giveawayRPC) commit(ctx context.Context, req usersrpc.CommitPremiumGrantRequest) usersrpc.CommitPremiumGrantReply {
	grant, err := g.w.Repo.CommitPremiumGrant(ctx, req)
	if err != nil {
		return usersrpc.CommitPremiumGrantReply{Refusal: refusal(err)}
	}
	return usersrpc.CommitPremiumGrantReply{Grant: &grant}
}

func (g giveawayRPC) cancel(ctx context.Context, req usersrpc.CommitPremiumGrantRequest) usersrpc.GiveawayCancelReply {
	return usersrpc.GiveawayCancelReply{Refusal: refusal(g.w.Repo.CancelPremiumGrant(ctx, req))}
}
