// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/app/twitch/sesame/engine/eligibility"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEligibilityPreservesFollowersScopeFailure(t *testing.T) {
	nc := bustest.NATS(t)
	served := bustest.Respond(t, nc, "test.followage.get", `{"missing_scope":true}`)
	require.NoError(t, nc.Flush())
	checker := NewEligibility(nil, NewFollowageRPC(nc, "test"), nil, nil)
	t.Cleanup(checker.Close)
	round := draw.Round{Channel: 2, Terms: draw.Terms{Kind: draw.KindGiveaway, Rules: codec.RawMessage(`{"followers_only":true}`)}}
	verdict, err := checker.Verify(t.Context(), draw.Check{Round: round, Viewer: "7"})
	require.NoError(t, err)
	require.Equal(t, draw.Verdict{Reason: string(eligibility.ReasonScope)}, verdict)
	require.EqualValues(t, 1, served.Load())
}

func TestRPCLookupsCacheSuccessfulReplies(t *testing.T) {
	retryAt := time.Now().Add(time.Minute).Truncate(time.Millisecond)
	cases := []struct {
		name      string
		throttled bool
		lookup    func(calls *atomic.Int32) (func(context.Context) (bool, error), func())
	}{
		{
			name: "followage", throttled: true,
			lookup: func(calls *atomic.Int32) (func(context.Context) (bool, error), func()) {
				results := cache.New[FollowageResult](100, time.Minute)
				f := &FollowageRPC{rpc: newCachedRPC(results,
					func(_ context.Context, req outgressrpc.FollowageRequest) (outgressrpc.FollowageReply, error) {
						if calls.Add(1) == 1 {
							return outgressrpc.FollowageReply{Error: "lookup failed", RetryAtUnixMilli: retryAt.UnixMilli()}, nil
						}
						return outgressrpc.FollowageReply{TargetID: req.TargetID, UserFound: true, Following: true}, nil
					}, decodeFollowage)}
				return func(ctx context.Context) (bool, error) {
					result, err := f.Lookup(ctx, FollowageQuery{BroadcasterID: "channel", TargetID: "viewer"})
					return result.Following, err
				}, results.Close
			},
		},
		{
			name: "account age", throttled: true,
			lookup: func(calls *atomic.Int32) (func(context.Context) (bool, error), func()) {
				results := cache.New[AccountAgeResult](100, time.Minute)
				a := &AccountAgeRPC{rpc: newCachedRPC(results,
					func(_ context.Context, req outgressrpc.AccountAgeRequest) (outgressrpc.AccountAgeReply, error) {
						if calls.Add(1) == 1 {
							return outgressrpc.AccountAgeReply{Error: "lookup failed", RetryAtUnixMilli: retryAt.UnixMilli()}, nil
						}
						return outgressrpc.AccountAgeReply{TargetID: req.TargetID, UserFound: true}, nil
					}, decodeAccountAge)}
				return func(ctx context.Context) (bool, error) {
					result, err := a.Lookup(ctx, "viewer", "")
					return result.UserFound, err
				}, results.Close
			},
		},
		{
			name: "uptime",
			lookup: func(calls *atomic.Int32) (func(context.Context) (bool, error), func()) {
				results := cache.New[UptimeResult](100, 30*time.Second)
				u := &UptimeRPC{rpc: newCachedRPC(results,
					func(context.Context, outgressrpc.UptimeRequest) (outgressrpc.UptimeReply, error) {
						calls.Add(1)
						return outgressrpc.UptimeReply{Live: true, StartedAt: time.Now()}, nil
					}, decodeUptime)}
				return func(ctx context.Context) (bool, error) {
					result, err := u.Lookup(ctx, "channel")
					return result.Live, err
				}, results.Close
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			lookup, closeCache := tc.lookup(&calls)
			defer closeCache()

			var wantCalls int32 = 1
			if tc.throttled {
				requireLookupRetry(t, lookup, retryAt)
				wantCalls++
			}
			for range 2 {
				found, err := lookup(context.Background())
				require.NoError(t, err)
				assert.True(t, found)
			}

			assert.Equal(t, wantCalls, calls.Load(), "only successful lookups should be cached")
		})
	}
}

func requireLookupRetry(t *testing.T, lookup func(context.Context) (bool, error), retryAt time.Time) {
	t.Helper()
	before := time.Until(retryAt)
	_, err := lookup(t.Context())
	after := time.Until(retryAt)
	var retry *RetryAfterError
	require.ErrorAs(t, err, &retry)
	require.GreaterOrEqual(t, retry.After, after)
	require.LessOrEqual(t, retry.After, before)
}

func TestLookupsAskForTheLoginTheyKeepTheAnswerUnder(t *testing.T) {
	var asked []string
	follows := cache.New[FollowageResult](100, time.Minute)
	defer follows.Close()
	followage := &FollowageRPC{rpc: newCachedRPC(follows,
		func(_ context.Context, req outgressrpc.FollowageRequest) (outgressrpc.FollowageReply, error) {
			asked = append(asked, req.TargetLogin)
			return outgressrpc.FollowageReply{UserFound: true}, nil
		}, decodeFollowage)}
	ages := cache.New[AccountAgeResult](100, time.Minute)
	defer ages.Close()
	accountAge := &AccountAgeRPC{rpc: newCachedRPC(ages,
		func(_ context.Context, req outgressrpc.AccountAgeRequest) (outgressrpc.AccountAgeReply, error) {
			asked = append(asked, req.TargetLogin)
			return outgressrpc.AccountAgeReply{UserFound: true}, nil
		}, decodeAccountAge)}

	for name, lookup := range map[string]func(login string) error{
		"followage": func(login string) error {
			_, err := followage.Lookup(t.Context(), FollowageQuery{BroadcasterID: "channel", TargetLogin: login})
			return err
		},
		"account age": func(login string) error {
			_, err := accountAge.Lookup(t.Context(), "", login)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			asked = nil
			for _, login := range []string{"\u212aim", "@Kim", "kim"} {
				require.NoError(t, lookup(login))
			}
			assert.Equal(t, []string{"kim"}, asked)
		})
	}
}

func TestUptimeLookupSurfacesRPCError(t *testing.T) {
	results := cache.New[UptimeResult](100, 30*time.Second)
	u := &UptimeRPC{rpc: newCachedRPC(results,
		func(_ context.Context, _ outgressrpc.UptimeRequest) (outgressrpc.UptimeReply, error) {
			return outgressrpc.UptimeReply{Error: "lookup failed"}, nil
		}, decodeUptime)}
	defer results.Close()

	_, err := u.Lookup(context.Background(), "channel")
	require.Error(t, err)
}

func TestResolveLoginBypassesAccountAgeCache(t *testing.T) {
	var calls int
	results := cache.New[AccountAgeResult](100, time.Minute)
	a := &AccountAgeRPC{rpc: newCachedRPC(results,
		func(_ context.Context, req outgressrpc.AccountAgeRequest) (outgressrpc.AccountAgeReply, error) {
			calls++
			require.Equal(t, "alice", req.TargetLogin)
			if calls == 1 {
				return outgressrpc.AccountAgeReply{TargetID: "8", UserFound: true}, nil
			}
			return outgressrpc.AccountAgeReply{UserFound: false}, nil
		}, decodeAccountAge)}
	defer results.Close()
	cached, err := a.Lookup(context.Background(), "", "alice")
	require.NoError(t, err)
	require.True(t, cached.UserFound)
	id, found, err := a.ResolveLogin(context.Background(), "alice")
	require.NoError(t, err)
	require.False(t, found, "a renamed account must not receive a transfer through its old login")
	require.Empty(t, id)
	require.Equal(t, 2, calls)
}
