// Copyright (c) 2026 Adam Ousmer. All rights reserved.

package rpc

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/nats-io/nats.go"

	"ItsBagelBot/internal/adminauth"
	giveaways "ItsBagelBot/internal/domain/rpc/giveaways"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/env/conf"
)

var errEmptyCoverage = errors.New("users returned empty coverage")

type UsersGiveawayClient struct {
	nc                              *nats.Conn
	pool, coverage, prepare, commit string
}

func NewUsersGiveawayClient(nc *nats.Conn) *UsersGiveawayClient {
	return &UsersGiveawayClient{nc: nc, pool: giveaways.UsersPoolSubject, coverage: giveaways.UsersCoverageSubject,
		prepare: giveaways.UsersPrepareSubject, commit: giveaways.UsersCommitSubject}
}

func (c *UsersGiveawayClient) Pool(ctx context.Context, before *time.Time) (usersrpc.GiveawayPoolReply, error) {
	r, err := bus.RequestJSONTimeout[usersrpc.GiveawayPoolReply](ctx, c.nc, c.pool, usersrpc.GiveawayPoolRequest{CreatedBefore: before}, 5*time.Second)
	if err != nil {
		return r, err
	}
	if r.Error != "" {
		return r, errors.New(r.Error)
	}
	return r, nil
}

func (c *UsersGiveawayClient) ClosedSince(ctx context.Context, id uint64, since time.Time) (bool, error) {
	r, err := c.requestCoverage(ctx, usersrpc.GiveawayCoverageRequest{UserID: strconv.FormatUint(id, 10), ErasedSince: since})
	if err != nil || r.Erased {
		return r.Erased, err
	}
	if r.Coverage == nil {
		return false, errEmptyCoverage
	}
	return r.Coverage.Banned, nil
}

func (c *UsersGiveawayClient) requestCoverage(ctx context.Context, req usersrpc.GiveawayCoverageRequest) (usersrpc.GiveawayCoverageReply, error) {
	req.Now = time.Now().UTC()
	return bus.RequestJSONTimeout[usersrpc.GiveawayCoverageReply](ctx, c.nc, c.coverage, req, 5*time.Second)
}

func (c *UsersGiveawayClient) Coverage(ctx context.Context, id uint64) (usersrpc.PremiumCoverage, error) {
	r, err := c.requestCoverage(ctx, usersrpc.GiveawayCoverageRequest{UserID: strconv.FormatUint(id, 10)})
	if err != nil {
		return usersrpc.PremiumCoverage{}, err
	}
	if r.Error != "" {
		return usersrpc.PremiumCoverage{}, errors.New(r.Error)
	}
	if r.Coverage == nil {
		return usersrpc.PremiumCoverage{}, errEmptyCoverage
	}
	return *r.Coverage, nil
}

func (c *UsersGiveawayClient) Prepare(ctx context.Context, req usersrpc.PreparePremiumGrantRequest) (usersrpc.PremiumGrant, error) {
	return c.grant(ctx, c.prepare, req)
}

func (c *UsersGiveawayClient) Commit(ctx context.Context, req usersrpc.CommitPremiumGrantRequest) (usersrpc.PremiumGrant, error) {
	return c.grant(ctx, giveaways.UsersCommitSubject, req)
}

func (c *UsersGiveawayClient) grant(ctx context.Context, subject string, payload any) (usersrpc.PremiumGrant, error) {
	r, err := bus.RequestJSONTimeout[struct {
		Grant *usersrpc.PremiumGrant `json:"grant,omitempty"`
		Error string                 `json:"error,omitempty"`
	}](ctx, c.nc, subject, payload, 5*time.Second)
	if err != nil {
		return usersrpc.PremiumGrant{}, err
	}
	if r.Error != "" {
		return usersrpc.PremiumGrant{}, errors.New(r.Error)
	}
	if r.Grant == nil {
		return usersrpc.PremiumGrant{}, errors.New("users returned empty grant")
	}
	return *r.Grant, nil
}

func (c *UsersGiveawayClient) Email(ctx context.Context, id uint64) (string, error) {
	r, err := c.Contact(ctx, id)
	return r.Email, err
}

func (c *UsersGiveawayClient) Contact(ctx context.Context, id uint64) (usersrpc.EmailGetReply, error) {
	r, err := bus.RequestJSONTimeout[usersrpc.EmailGetReply](ctx, c.nc, conf.UsersEmailSubject.Get(), usersrpc.EmailGetRequest{UserID: strconv.FormatUint(id, 10)}, 5*time.Second)
	if err != nil {
		return usersrpc.EmailGetReply{}, err
	}
	if r.Error != "" {
		return usersrpc.EmailGetReply{}, errors.New(r.Error)
	}
	return r, nil
}

func (c *UsersGiveawayClient) Authorize(ctx context.Context, actor string) (uint64, error) {
	id, err := bus.UserID(actor)
	if err != nil {
		return 0, err
	}
	_, err = adminauth.New(c.nc, adminauth.Config{}).Authorize(ctx, actor, adminauth.Admin)
	return id, err
}
