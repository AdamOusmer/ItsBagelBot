// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/dbtest"
	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/enttest"
	"ItsBagelBot/app/db/users/ent/premiumgrant"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/internal/domain/event/data"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	billingrpc "ItsBagelBot/internal/domain/rpc/billing"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/env/conf"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestGiveawayPoolUsesAuthoritativeRules(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	for id, name := range map[uint64]string{1: "eligible", 2: "inactive", 3: "staff", 4: "former", 5: "test", 6: "vip", 7: "banned", 8: "onboarding"} {
		require.NoError(t, repo.Register(ctx, repository.Registration{ID: id, Username: name, DisplayName: name, Email: name + "@example.com"}))
	}
	require.NoError(t, repo.SetOnboarded(ctx, 1, true))
	require.NoError(t, repo.SetOnboarded(ctx, 2, true))
	require.NoError(t, repo.SetActive(ctx, 2, false))
	require.NoError(t, repo.SetOnboarded(ctx, 3, true))
	require.NoError(t, repo.SetOnboarded(ctx, 4, true))
	require.NoError(t, repo.SetOnboarded(ctx, 5, true))
	require.NoError(t, repo.SetOnboarded(ctx, 6, true))
	require.NoError(t, repo.SetOnboarded(ctx, 7, true))
	require.NoError(t, repo.SetOnboarded(ctx, 8, false))
	require.NoError(t, client.User.UpdateOneID(3).SetStatus(user.StatusFree).Exec(ctx))
	require.NoError(t, client.User.UpdateOneID(4).SetStatus(user.StatusFree).Exec(ctx))
	require.NoError(t, client.User.UpdateOneID(5).SetTestAccount(true).Exec(ctx))
	require.NoError(t, client.User.UpdateOneID(6).SetStatus(user.StatusVip).Exec(ctx))
	require.NoError(t, repo.SetBanned(ctx, 7, true))
	staffService(t, repo, []usersrpc.AdminAcctView{{ID: 3, Active: true, Role: "admin", Login: "staff"}, {ID: 4, Active: false, Role: "admin", Login: "former"}})

	p, err := repo.GiveawayPoolSnapshot(ctx, nil)
	require.NoError(t, err)
	require.Len(t, p.Candidates, 2)
	assert.Equal(t, []uint64{1, 4}, []uint64{p.Candidates[0].UserID, p.Candidates[1].UserID})
	assert.Equal(t, repository.GiveawayPoolCounts{Total: 8, Eligible: 2, Inactive: 1, NotOnboarded: 1, TestAccount: 1, VIP: 1, Banned: 1, CurrentStaff: 1}, p.Counts)
	excluded := map[uint64]string{}
	for _, c := range p.Excluded {
		excluded[c.UserID] = c.ExclusionReason
	}
	assert.Equal(t, map[uint64]string{2: "inactive", 3: "current_staff", 5: "test_account", 6: "vip", 7: "banned", 8: "not_onboarded"}, excluded)
	assert.Equal(t, "", p.Candidates[0].ExclusionReason)
}

func TestSetTestAccountRequiresAdminAndAudits(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 10, Username: "target", DisplayName: "target", Email: "target@example.com"}))
	audit := staffService(t, repo, []usersrpc.AdminAcctView{{ID: 11, Role: "moderator", Active: true, Login: "mod"}, {ID: 12, Role: "admin", Active: true, Login: "admin"}})
	assert.Error(t, repo.SetTestAccount(ctx, 10, true, 11))
	require.NoError(t, repo.SetTestAccount(ctx, 10, true, 12))
	assert.True(t, client.User.GetX(ctx, 10).TestAccount)
	select {
	case got := <-audit.audit:
		assert.Equal(t, "set_test_account", got.Action)
	default:
		t.Fatal("Admin service did not receive an audit entry")
	}
}

type auditFixture struct {
	actors      []usersrpc.AdminAcctView
	unavailable atomic.Bool
	revoked     atomic.Bool
	applied     sync.Map
	audit       chan usersrpc.AuthRequest
}

func staffService(t *testing.T, repo *repository.Users, actors []usersrpc.AdminAcctView) *auditFixture {
	t.Helper()
	nc := testnats.Connect(t)
	wiring := bus.RPCWiring{NC: nc, Log: zap.NewNop()}
	fixture := &auditFixture{actors: actors, audit: make(chan usersrpc.AuthRequest, 1)}
	require.NoError(t, bus.Serve(wiring, conf.AdminAuthPrefix.Default()+".check", fixture.check))
	require.NoError(t, bus.Serve(wiring, conf.AdminActiveStaffSubject.Default(), func(context.Context, usersrpc.AuthRequest) usersrpc.AuthReply {
		return usersrpc.AuthReply{Admins: actors}
	}))
	require.NoError(t, bus.Serve(wiring, conf.AdminAuditAppendSubject.Default(), fixture.deliver))
	repo.SetAdminAuth(adminauth.New(nc, adminauth.Config{}))
	return fixture
}

func (f *auditFixture) check(_ context.Context, req usersrpc.AuthRequest) usersrpc.AuthReply {
	for _, actor := range f.actors {
		if fmt.Sprint(actor.ID) == req.UserID {
			return usersrpc.AuthReply{Admin: actor.Active && !f.revoked.Load(), Role: actor.Role, Login: actor.Login}
		}
	}
	return usersrpc.AuthReply{}
}

func (f *auditFixture) deliver(_ context.Context, req usersrpc.AuthRequest) usersrpc.AuthReply {
	if f.unavailable.Load() {
		return usersrpc.AuthReply{Refusal: domainrpc.Refused(domainrpc.CodeUnavailable, "audit store unavailable")}
	}
	if _, exists := f.applied.LoadOrStore(req.AuditID, req); !exists {
		f.audit <- req
	}
	return usersrpc.AuthReply{}
}

func TestPremiumGrantPreparationIsIdempotentAndConcurrent(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 20, Username: "winner", DisplayName: "winner", Email: "winner@example.com"}))
	req := usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-1", AwardID: "a-1", UserID: 20,
		StartAt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), EndAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), IntervalRuleVersion: "tebex-monthly-v1"}
	rows := concurrentPrepares(t, ctx, repo, req)
	var first usersrpc.PremiumGrant
	for _, row := range rows {
		if first.ID == 0 {
			first = row
		}
		assert.Equal(t, first.ID, row.ID)
	}
	assert.Equal(t, 1, first.ID)

	committed, err := repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-1", AwardID: "a-1", UserID: 20})
	require.NoError(t, err)
	assert.Equal(t, "committed", committed.State)
	again, err := repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-1", AwardID: "a-1", UserID: 20})
	require.NoError(t, err)
	assert.Equal(t, committed.ID, again.ID)
}

func concurrentPrepares(t *testing.T, ctx context.Context, repo *repository.Users, req usersrpc.PreparePremiumGrantRequest) []usersrpc.PremiumGrant {
	t.Helper()
	const n = 6
	rows := make(chan usersrpc.PremiumGrant, n)
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			row, err := prepareWithSQLiteRetry(ctx, repo, req)
			if err != nil {
				errs <- err
				return
			}
			rows <- row
		}()
	}
	wg.Wait()
	close(rows)
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	result := make([]usersrpc.PremiumGrant, 0, n)
	for row := range rows {
		result = append(result, row)
	}
	return result
}

func prepareWithSQLiteRetry(ctx context.Context, repo *repository.Users, req usersrpc.PreparePremiumGrantRequest) (usersrpc.PremiumGrant, error) {
	var row usersrpc.PremiumGrant
	var err error
	for attempt := 0; attempt < 20; attempt++ {
		row, err = repo.PreparePremiumGrant(ctx, req)
		if err == nil || !strings.Contains(err.Error(), "locked") {
			return row, err
		}
		time.Sleep(5 * time.Millisecond)
	}
	return row, err
}

func TestPremiumGrantCancellationExpiryAndCoverageStack(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 30, Username: "stacked", DisplayName: "stacked", Email: "stacked@example.com"}))
	start := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 7)
	makeGrant := func(award string, from, to time.Time) usersrpc.PremiumGrant {
		g, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-2", AwardID: award, UserID: 30, StartAt: from, EndAt: to, IntervalRuleVersion: "tebex-monthly-v1"})
		require.NoError(t, err)
		g, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-2", AwardID: award, UserID: 30})
		require.NoError(t, err)
		return g
	}
	makeGrant("a-1", start, start.AddDate(0, 1, 0))
	makeGrant("a-2", start.AddDate(0, 1, 0), start.AddDate(0, 2, 0))
	prepared, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-2", AwardID: "a-cancel", UserID: 30, StartAt: start.AddDate(0, 2, 0), EndAt: start.AddDate(0, 2, 0).Add(time.Hour), IntervalRuleVersion: "tebex-monthly-v1"})
	require.NoError(t, err)
	require.NoError(t, repo.CancelPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: prepared.GiveawayID, AwardID: prepared.AwardID, UserID: prepared.UserID}))
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: prepared.GiveawayID, AwardID: prepared.AwardID, UserID: prepared.UserID})
	assert.Error(t, err)

	coverage, err := repo.PremiumCoverage(ctx, 30, start.Add(24*time.Hour))
	require.NoError(t, err)
	assert.Len(t, coverage.Grants, 2)
	count, err := repo.ExpirePremiumGrants(ctx, start.AddDate(0, 2, 0))
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	coverage, err = repo.PremiumCoverage(ctx, 30, start.AddDate(0, 2, 0))
	require.NoError(t, err)
	assert.Empty(t, coverage.Grants)
}

func TestPremiumGrantBoundarySweepAdvancesProjectionPhase(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 31, Username: "boundary", DisplayName: "boundary", Email: "boundary@example.com"}))
	start := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 7)
	end := start.AddDate(0, 1, 0)
	_, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-boundary", AwardID: "a-boundary", UserID: 31, StartAt: start, EndAt: end, IntervalRuleVersion: "tebex-monthly-v1"})
	require.NoError(t, err)
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-boundary", AwardID: "a-boundary", UserID: 31})
	require.NoError(t, err)
	assert.Equal(t, user.StatusFree, client.User.GetX(ctx, 31).Status, "future interval is not paid until it covers now")
	count, err := repo.ExpirePremiumGrants(ctx, start)
	require.NoError(t, err)
	assert.Zero(t, count)
	grant := client.PremiumGrant.Query().OnlyX(ctx)
	assert.Equal(t, "active", string(grant.ProjectionPhase))
	assert.Equal(t, user.StatusPaid, client.User.GetX(ctx, 31).Status)
	assert.Equal(t, "giveaway", client.User.GetX(ctx, 31).SubscriptionSource)
	assert.NotEmpty(t, pub.On(data.SubjectUserChanged))
	count, err = repo.ExpirePremiumGrants(ctx, end)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	grant = client.PremiumGrant.Query().OnlyX(ctx)
	assert.Equal(t, "expired", string(grant.ProjectionPhase))
	assert.Equal(t, user.StatusFree, client.User.GetX(ctx, 31).Status)
	assert.Equal(t, "", client.User.GetX(ctx, 31).SubscriptionSource)
}

type rejectInvalidateStatus struct {
	inner *bustest.Publisher
}

func (p *rejectInvalidateStatus) PublishOwned(ctx context.Context, subject string, payload []byte) error {
	if strings.Contains(subject, "cache.invalidate") && strings.HasSuffix(subject, ".status") {
		return errors.New(`bus: no stream matches subject "cache.invalidate.status"`)
	}
	return p.inner.PublishOwned(ctx, subject, payload)
}

func (p *rejectInvalidateStatus) PublishOwnedWithID(ctx context.Context, subject, _ string, payload []byte) error {
	return p.PublishOwned(ctx, subject, payload)
}

func (p *rejectInvalidateStatus) Flush(ctx context.Context) error { return p.inner.Flush(ctx) }
func (p *rejectInvalidateStatus) Close() error                    { return p.inner.Close() }

func TestPremiumGrantBoundarySweepIgnoresJetStreamStatusInvalidation(t *testing.T) {
	client := testdb.Open(t, "grantinvalidate", func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
	inner := bustest.NewPublisher()
	repo := repository.NewUsers(repository.UsersConfig{Client: client, Packer: dbtest.NewPacker(t), Pub: &rejectInvalidateStatus{inner: inner}, Log: zap.NewNop()})
	t.Cleanup(func() { repo.Close(context.Background()) })

	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 33, Username: "jsboundary", DisplayName: "jsboundary", Email: "jsboundary@example.com"}))
	start := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 7)
	end := start.AddDate(0, 1, 0)
	_, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{
		GiveawayID: "g-js", AwardID: "a-js", UserID: 33, StartAt: start, EndAt: end, IntervalRuleVersion: "tebex-monthly-v1",
	})
	require.NoError(t, err)
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-js", AwardID: "a-js", UserID: 33})
	require.NoError(t, err)

	count, err := repo.ExpirePremiumGrants(ctx, start)
	require.NoError(t, err)
	assert.Zero(t, count)
	grant := client.PremiumGrant.Query().OnlyX(ctx)
	assert.Equal(t, "active", string(grant.ProjectionPhase))
	assert.NotEmpty(t, inner.On(data.SubjectUserChanged))
	assert.Empty(t, inner.On("cache.invalidate.status"))

	count, err = repo.ExpirePremiumGrants(ctx, end)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	grant = client.PremiumGrant.Query().OnlyX(ctx)
	assert.Equal(t, "expired", string(grant.ProjectionPhase))
}

func TestPremiumGrantNormalizesMicrosecondsForReplay(t *testing.T) {
	_, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 32, Username: "precision", DisplayName: "precision", Email: "precision@example.com"}))
	start := time.Date(2026, 10, 1, 0, 0, 0, 123456789, time.FixedZone("offset", -4*60*60))
	end := start.Add(31 * 24 * time.Hour).Add(987 * time.Nanosecond)
	req := usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-precision", AwardID: "a-precision", UserID: 32, StartAt: start, EndAt: end, IntervalRuleVersion: "verified-tebex-monthly"}
	first, err := repo.PreparePremiumGrant(ctx, req)
	require.NoError(t, err)
	replay, err := repo.PreparePremiumGrant(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, first.ID, replay.ID)
	assert.Equal(t, start.UTC().Truncate(time.Microsecond), first.StartAt)
	assert.Equal(t, end.UTC().Truncate(time.Microsecond), first.EndAt)
}

func TestCommittedGrantOverlaysBillingAndRevokeKeepsPrize(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 40, Username: "subscriber", DisplayName: "subscriber", Email: "subscriber@example.com"}))
	now := time.Now().UTC().Truncate(time.Second)
	paidUntil := now.Add(time.Hour)
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{UserID: 40, EventID: "paid-1", Action: billingrpc.ActionActivate,
		OccurredAt: now, ExpiresAt: &paidUntil, RecurringReference: "tbx-r-40"})
	require.NoError(t, err)
	grant, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{GiveawayID: "g-billing", AwardID: "a-40", UserID: 40,
		StartAt: now.Add(-time.Minute), EndAt: now.Add(2 * time.Hour), IntervalRuleVersion: "verified-tebex-monthly"})
	require.NoError(t, err)
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: grant.GiveawayID, AwardID: grant.AwardID, UserID: grant.UserID})
	require.NoError(t, err)
	view, err := repo.Get(ctx, 40)
	require.NoError(t, err)
	assert.Equal(t, "paid", view.Status)

	_, err = repo.ApplyBilling(ctx, billingrpc.ApplyRequest{UserID: 40, EventID: "paid-revoke", Action: billingrpc.ActionRevoke,
		OccurredAt: now.Add(time.Minute), RecurringReference: "tbx-r-40"})
	require.NoError(t, err)
	stored := client.User.GetX(ctx, 40)
	assert.Equal(t, user.StatusPaid, stored.Status)
	assert.Equal(t, "giveaway", stored.SubscriptionSource)
	view, err = repo.Get(ctx, 40)
	require.NoError(t, err)
	assert.Equal(t, "paid", view.Status)
	coverage, err := repo.PremiumCoverage(ctx, 40, now)
	require.NoError(t, err)
	assert.Nil(t, coverage.RecurringReference)
	assert.Len(t, coverage.Grants, 1)
	assert.Nil(t, stored.SubscriptionRef)

	require.NoError(t, client.PremiumGrant.UpdateOneID(grant.ID).SetEndAt(now.Add(-time.Second)).Exec(ctx))
	count, err := repo.ExpirePremiumGrants(ctx, now)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	stored = client.User.GetX(ctx, 40)
	assert.Equal(t, user.StatusFree, stored.Status)
	assert.Equal(t, "", stored.SubscriptionSource)
	view, err = repo.Get(ctx, 40)
	require.NoError(t, err)
	assert.Equal(t, "free", view.Status)
}

type accountStep func(t *testing.T, h correctnessHarness)

func staffSets(status user.Status, until *time.Time) accountStep {
	return func(t *testing.T, h correctnessHarness) {
		require.NoError(t, h.repo.SetAdminStatus(t.Context(), 7102, status, until))
	}
}

func planLapses(at time.Time) accountStep {
	return func(t *testing.T, h correctnessHarness) {
		expired, err := h.repo.ExpireSubscriptions(t.Context(), at, 24*time.Hour)
		require.NoError(t, err)
		require.Equal(t, 1, expired)
	}
}

func tebexSends(event billingrpc.ApplyRequest) accountStep {
	return func(t *testing.T, h correctnessHarness) {
		event.UserID, event.EventID = 7102, fmt.Sprintf("%s-%d", event.Action, event.OccurredAt.Unix())
		_, err := h.repo.ApplyBilling(t.Context(), event)
		require.NoError(t, err)
	}
}

type subscriberCoverage struct {
	Status    string
	Source    string
	Until     *time.Time
	Reference *string
}

type staffStatusCase struct {
	name  string
	steps []accountStep
	want  subscriberCoverage
}

func runningAgreementCases(now time.Time) []staffStatusCase {
	reference, soon, later := "sub", now.Add(time.Minute), now.Add(2*time.Minute)
	week, renewedEnd, year := now.AddDate(0, 0, 7), now.AddDate(0, 2, 0), now.AddDate(1, 0, 0)
	renewal := tebexSends(billingEvent(billingrpc.ActionActivate, reference, later, &renewedEnd))
	earlierRenewal := tebexSends(billingEvent(billingrpc.ActionActivate, reference, now.Add(-time.Minute), &renewedEnd))
	ended := tebexSends(billingEvent(billingrpc.ActionRevoke, reference, soon, &soon))
	refund := billingEvent(billingrpc.ActionRevoke, reference, soon, &renewedEnd)
	refund.AgreementContinues = true
	refunded := tebexSends(refund)
	refund.OccurredAt = now.Add(-30 * time.Second)
	earlierRefund := tebexSends(refund)
	renewed := subscriberCoverage{"paid", "tebex", &renewedEnd, &reference}
	staffYear := subscriberCoverage{"paid", "admin", &year, &reference}
	vip, free := subscriberCoverage{"vip", "", nil, &reference}, subscriberCoverage{"free", "", nil, &reference}

	return []staffStatusCase{
		{"staff plan", []accountStep{staffSets(user.StatusPaid, &year)}, staffYear},
		{"VIP", []accountStep{staffSets(user.StatusVip, nil)}, vip},
		{"free", []accountStep{staffSets(user.StatusFree, nil)}, free},
		{"lapsed staff plan", []accountStep{staffSets(user.StatusPaid, &week), planLapses(week)}, free},
		{"renewal during VIP", []accountStep{staffSets(user.StatusVip, nil), renewal}, vip},
		{"renewal during VIP without a stored agreement", []accountStep{staffSets(user.StatusVip, nil), ended, renewal}, vip},
		{"refund during the staff plan", []accountStep{staffSets(user.StatusPaid, &year), refunded}, staffYear},
		{"refund during VIP", []accountStep{staffSets(user.StatusVip, nil), refunded}, vip},
		{"refund after free", []accountStep{staffSets(user.StatusFree, nil), refunded}, free},
		{"renewal within the staff plan", []accountStep{staffSets(user.StatusPaid, &year), renewal}, staffYear},
		{"renewal outlasting the staff plan", []accountStep{staffSets(user.StatusPaid, &week), renewal}, renewed},
		{"renewal after the staff plan lapsed", []accountStep{staffSets(user.StatusPaid, &week), planLapses(week), renewal}, renewed},
		{"renewal after free", []accountStep{staffSets(user.StatusFree, nil), renewal}, renewed},
		{"earlier renewal reported after free", []accountStep{staffSets(user.StatusFree, nil), earlierRenewal}, renewed},
		{"earlier renewal outlasting the staff plan", []accountStep{staffSets(user.StatusPaid, &week), earlierRenewal}, renewed},
		{"earlier renewal and its refund reported after free", []accountStep{staffSets(user.StatusFree, nil), earlierRenewal, earlierRefund}, free},
		{"end of another agreement", []accountStep{staffSets(user.StatusPaid, &year),
			tebexSends(billingEvent(billingrpc.ActionRevoke, "old", soon, &soon))}, staffYear},
		{"refund older than a recorded renewal", []accountStep{staffSets(user.StatusPaid, &year), renewal, refunded}, staffYear},
		{"renewal within a staff plan without a stored agreement", []accountStep{staffSets(user.StatusPaid, &year), ended, renewal}, staffYear},
	}
}

func endedAgreementCases(now time.Time) []staffStatusCase {
	newReference, soon, later := "new", now.Add(time.Minute), now.Add(2*time.Minute)
	beforeStaff, monthEnd, year := now.Add(-time.Minute), now.AddDate(0, 1, 0), now.AddDate(1, 0, 0)
	startedEnd := monthEnd.Add(-5 * time.Second)
	ended := tebexSends(billingEvent(billingrpc.ActionRevoke, "sub", soon, &soon))
	endedEarlier := tebexSends(billingEvent(billingrpc.ActionRevoke, "sub", beforeStaff, &beforeStaff))
	gift := billingEvent(billingrpc.ActionActivate, "", soon, &monthEnd)
	giftRefund := billingEvent(billingrpc.ActionRevoke, "", later, &monthEnd)
	gift.GifterID, giftRefund.GifterID = 7101, 7101
	disputeOpened := billingEvent(billingrpc.ActionRevoke, "sub", beforeStaff, &monthEnd)
	disputeOpened.AgreementContinues = true
	disputeWon := billingEvent(billingrpc.ActionCancelAborted, "sub", later, &monthEnd)
	disputeWon.Reinstates = true
	refund := disputeOpened
	refund.OccurredAt = later
	paidMonthLapses := planLapses(monthEnd.Add(24 * time.Hour))
	free := subscriberCoverage{Status: "free"}

	return []staffStatusCase{
		{"end during the staff plan", []accountStep{staffSets(user.StatusPaid, &year), ended}, subscriberCoverage{"paid", "admin", &year, nil}},
		{"end during VIP", []accountStep{staffSets(user.StatusVip, nil), ended}, subscriberCoverage{Status: "vip"}},
		{"end after free", []accountStep{staffSets(user.StatusFree, nil), ended}, free},
		{"end reported after the staff change", []accountStep{staffSets(user.StatusFree, nil), endedEarlier}, free},
		{"end older than a recorded refund", []accountStep{tebexSends(refund), ended}, free},
		{"end after the paid month lapsed", []accountStep{paidMonthLapses, ended}, free},
		{"end during a dispute that is won before the paid month lapses", []accountStep{
			tebexSends(disputeOpened), ended, tebexSends(disputeWon), paidMonthLapses,
		}, free},
		{"refunded gift bought after free", []accountStep{staffSets(user.StatusFree, nil), tebexSends(gift), tebexSends(giftRefund)}, free},
		{"new subscription bought after free", []accountStep{staffSets(user.StatusFree, nil),
			tebexSends(billingEvent(billingrpc.ActionActivate, "", soon, &monthEnd)),
			tebexSends(billingEvent(billingrpc.ActionActivate, newReference, soon.Add(5*time.Second), &startedEnd)),
		}, subscriberCoverage{"paid", "tebex", &monthEnd, &newReference}},
	}
}

func TestStaffStatusKeepsASubscribersAgreement(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	monthEnd := now.AddDate(0, 1, 0)
	subscribed := tebexSends(billingEvent(billingrpc.ActionActivate, "sub", now.Add(-time.Hour), &monthEnd))
	for _, tc := range slices.Concat(runningAgreementCases(now), endedAgreementCases(now)) {
		t.Run(tc.name, func(t *testing.T) {
			h := newCorrectnessHarness(t, "sqlite")
			h.registerGiftPair(t)

			for _, step := range slices.Concat([]accountStep{subscribed}, tc.steps) {
				step(t, h)
			}

			coverage, err := h.repo.PremiumCoverage(t.Context(), 7102, now)
			require.NoError(t, err)
			source := h.client.User.GetX(t.Context(), 7102).SubscriptionSource
			assert.Equal(t, tc.want, subscriberCoverage{coverage.Status, source, coverage.PaidThrough, coverage.RecurringReference})
		})
	}
}

func TestGrantSweepWritesPaidForAlreadyActiveCoverage(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	now := time.Now().UTC()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 34, Username: "already", DisplayName: "already", Email: "already@example.com"}))
	client.PremiumGrant.Create().
		SetUserID(34).
		SetGiveawayID("g-already").
		SetAwardID("a-already").
		SetState(premiumgrant.StateCommitted).
		SetProjectionPhase(premiumgrant.ProjectionPhaseActive).
		SetStartAt(now.Add(-time.Hour)).
		SetEndAt(now.AddDate(0, 1, 0)).
		SetIntervalRuleVersion("promotional-calendar-month-v1").
		ExecX(ctx)
	assert.Equal(t, user.StatusFree, client.User.GetX(ctx, 34).Status)

	count, err := repo.ExpirePremiumGrants(ctx, now)
	require.NoError(t, err)
	assert.Zero(t, count)
	row := client.User.GetX(ctx, 34)
	assert.Equal(t, user.StatusPaid, row.Status)
	assert.Equal(t, "giveaway", row.SubscriptionSource)
	counts, err := repo.UserStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, counts.Paid)
	assert.Equal(t, 1, counts.Granted)
}

func TestCommittedGrantDoesNotDemoteVIP(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	now := time.Now().UTC()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 35, Username: "vipgrant", DisplayName: "vipgrant", Email: "vipgrant@example.com"}))
	require.NoError(t, repo.SetStatus(ctx, 35, user.StatusVip))
	_, err := repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{
		GiveawayID: "g-vip", AwardID: "a-vip", UserID: 35, StartAt: now.Add(-time.Minute), EndAt: now.AddDate(0, 1, 0), IntervalRuleVersion: "tebex-monthly-v1",
	})
	require.NoError(t, err)
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-vip", AwardID: "a-vip", UserID: 35})
	require.NoError(t, err)
	assert.Equal(t, user.StatusVip, client.User.GetX(ctx, 35).Status)
}

func TestExpireSubscriptionsKeepsCoveringGrantPaid(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 36, Username: "gracegrant", DisplayName: "gracegrant", Email: "gracegrant@example.com"}))
	expiry, reference := now.Add(-time.Minute), "tbx-r-36"
	_, err := repo.ApplyBilling(ctx, billingrpc.ApplyRequest{
		UserID: 36, EventID: "evt-g", Action: billingrpc.ActionActivate,
		OccurredAt: now.Add(-48 * time.Hour), ExpiresAt: &expiry, RecurringReference: reference,
	})
	require.NoError(t, err)
	_, err = repo.PreparePremiumGrant(ctx, usersrpc.PreparePremiumGrantRequest{
		GiveawayID: "g-grace", AwardID: "a-grace", UserID: 36, StartAt: now.Add(-time.Hour), EndAt: now.AddDate(0, 1, 0), IntervalRuleVersion: "tebex-monthly-v1",
	})
	require.NoError(t, err)
	_, err = repo.CommitPremiumGrant(ctx, usersrpc.CommitPremiumGrantRequest{GiveawayID: "g-grace", AwardID: "a-grace", UserID: 36})
	require.NoError(t, err)

	count, err := repo.ExpireSubscriptions(ctx, now, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	row := client.User.GetX(ctx, 36)
	assert.Equal(t, user.StatusPaid, row.Status)
	assert.Equal(t, "giveaway", row.SubscriptionSource)
	assert.Equal(t, &reference, row.SubscriptionRef)
}
