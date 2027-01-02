// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"ItsBagelBot/app/db/transactions/ent"
	"ItsBagelBot/app/db/transactions/ent/giveawayaward"
	"ItsBagelBot/app/db/transactions/repository"
	"ItsBagelBot/app/db/transactions/tebex"
	"ItsBagelBot/internal/domain/account"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	giveaways "ItsBagelBot/internal/domain/rpc/giveaways"
	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/monitor"
)

type checkoutRPC struct {
	tebex          *tebex.Client
	nc             *nats.Conn
	userGetSubject string
	log            *zap.Logger
	guard          *CheckoutGuard
	history        BillingHistory
}

type CheckoutConfig struct {
	Prefix         string
	UserGetSubject string
	Guard          *CheckoutGuard
	History        BillingHistory
}

type BillingHistory interface {
	HasBillingHistory(context.Context, uint64) (bool, error)
}

type CoverageReader interface {
	Coverage(context.Context, uint64) (usersrpc.PremiumCoverage, error)
}
type AwardReader interface {
	HasUndeliveredAward(context.Context, uint64) (bool, error)
}
type CheckoutLease interface {
	AcquireUserLease(context.Context, uint64) (func(), error)
}

type CheckoutGuard struct {
	Coverage   CoverageReader
	Awards     AwardReader
	Lease      CheckoutLease
	Agreements tebex.RecurringProvider
}

func NewCheckoutGuard(db *ent.Client, coverage CoverageReader, agreements tebex.RecurringProvider) *CheckoutGuard {
	return &CheckoutGuard{Coverage: coverage, Awards: entAwardReader{db: db}, Lease: entCheckoutLease{db: db}, Agreements: agreements}
}

func (g *CheckoutGuard) Allow(ctx context.Context, userID uint64) error {
	release, err := g.Begin(ctx, userID)
	if err != nil {
		return err
	}
	release()
	return nil
}

func (g *CheckoutGuard) Begin(ctx context.Context, userID uint64) (func(), error) {
	if !g.ready() {
		return nil, errors.New("premium coverage guard unavailable")
	}
	release := func() {}
	if g.Lease != nil {
		var err error
		release, err = g.Lease.AcquireUserLease(ctx, userID)
		if errors.Is(err, errCheckoutInProgress) {
			return nil, errCheckoutInProgress
		}
		if err != nil {
			return nil, errors.New("could not serialize premium coverage check")
		}
	}
	if err := g.check(ctx, userID); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func (g *CheckoutGuard) check(ctx context.Context, userID uint64) error {
	if err := g.checkAward(ctx, userID); err != nil {
		return err
	}
	coverage, err := g.Coverage.Coverage(ctx, userID)
	if err != nil || coverage.BillingUncertain {
		return errors.New("could not verify premium coverage")
	}
	if blockedAccount(coverage) {
		return errAlreadyPremium
	}
	if hasFutureCoverage(coverage, time.Now().UTC()) {
		return errAlreadyPremium
	}
	return g.checkAgreement(ctx, coverage.RecurringReference)
}

func (g *CheckoutGuard) checkAgreement(ctx context.Context, reference *string) error {
	if reference == nil || g.Agreements == nil {
		return nil
	}
	agreement, err := g.Agreements.GetRecurring(ctx, *reference)
	if errors.Is(err, tebex.ErrAgreementNotFound) {
		return nil
	}
	if err != nil {
		return errors.New("could not verify premium coverage")
	}
	if agreement.Renews() {
		return errAlreadyPremium
	}
	return nil
}

func blockedAccount(coverage usersrpc.PremiumCoverage) bool {
	return coverage.Banned || strings.EqualFold(coverage.Status, string(account.VIP))
}

func (g *CheckoutGuard) ready() bool {
	return g != nil && g.Coverage != nil && g.Awards != nil
}

func (g *CheckoutGuard) checkAward(ctx context.Context, userID uint64) error {
	owed, err := g.Awards.HasUndeliveredAward(ctx, userID)
	if err != nil {
		return errors.New("could not verify premium coverage")
	}
	if owed {
		return errAlreadyPremium
	}
	return nil
}

func hasFutureCoverage(coverage usersrpc.PremiumCoverage, now time.Time) bool {
	if coverage.PaidThrough != nil && coverage.PaidThrough.After(now) {
		return true
	}
	for _, grant := range coverage.Grants {
		if grant.EndAt.After(now) {
			return true
		}
	}
	return false
}

type entAwardReader struct{ db *ent.Client }

type entCheckoutLease struct{ db *ent.Client }

var errCheckoutInProgress = errors.New("user checkout already in progress")

func (r entCheckoutLease) AcquireUserLease(ctx context.Context, userID uint64) (func(), error) {
	if userID == 0 {
		return nil, errors.New("invalid user id")
	}
	lease := repository.UserLease{TTL: 30 * time.Second, Busy: errCheckoutInProgress, Now: time.Now}
	return lease.Acquire(ctx, r.db, userID)
}

func (r entAwardReader) HasUndeliveredAward(ctx context.Context, userID uint64) (bool, error) {
	return r.db.GiveawayAward.Query().Where(giveawayaward.UserIDEQ(userID), giveawayaward.StateIn(giveaways.UndeliveredAwardStates()...)).Exist(ctx)
}

const basketBudget = 15 * time.Second

func SubscribeCheckout(w bus.RPCWiring, client *tebex.Client, cfg CheckoutConfig) error {
	c := &checkoutRPC{tebex: client, nc: w.NC, userGetSubject: cfg.UserGetSubject, log: w.Log, guard: cfg.Guard, history: cfg.History}

	if err := bus.Serve(w, cfg.Prefix+"."+transactionsrpc.VerbTrialOffer, c.trialOffer); err != nil {
		return err
	}
	return bus.Serve(w.Within(basketBudget), cfg.Prefix+".basket_create", c.basketCreate)
}

func (c *checkoutRPC) trialOffer(ctx context.Context, req transactionsrpc.TrialOfferRequest) transactionsrpc.TrialOfferReply {
	userID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return transactionsrpc.TrialOfferReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, bus.ErrInvalidUserID.Error())}
	}
	eligible, err := c.trialEligible(ctx, userID)
	if err != nil {
		monitor.TxnLogger(ctx, c.log).Warn("trial eligibility lookup failed", zap.Uint64("user_id", userID), zap.Error(err))
		return transactionsrpc.TrialOfferReply{Refusal: domainrpc.Refused(domainrpc.CodeUnavailable, "trial eligibility is unavailable right now")}
	}
	if !eligible {
		return transactionsrpc.TrialOfferReply{}
	}
	return transactionsrpc.TrialOfferReply{TrialDays: transactionsrpc.TrialDays}
}

func (c *checkoutRPC) trialEligible(ctx context.Context, userID uint64) (bool, error) {
	if !c.tebex.OffersTrial() {
		return false, nil
	}
	billed, err := c.history.HasBillingHistory(ctx, userID)
	return err == nil && !billed, err
}

func (c *checkoutRPC) createBasket(ctx context.Context, spec tebex.BasketSpec) (tebex.Basket, error) {
	if spec.PackageType == "subscription" {
		eligible, err := c.trialEligible(ctx, spec.UserID)
		if err != nil {
			return tebex.Basket{}, err
		}
		spec.Trial = eligible
	}
	return c.tebex.CreateBasket(ctx, spec)
}

func checkoutRefusal(err error, code domainrpc.Code) transactionsrpc.BasketCreateReply {
	switch {
	case errors.Is(err, errRecipientLookup):
		code = domainrpc.CodeUnavailable
	case errors.Is(err, errAlreadyPremium), errors.Is(err, errRecipientAlreadyPremium), errors.Is(err, errCheckoutInProgress):
		code = domainrpc.CodeConflict
	}
	return transactionsrpc.BasketCreateReply{Refusal: domainrpc.Refused(code, err.Error())}
}

func (c *checkoutRPC) basketCreate(ctx context.Context, req transactionsrpc.BasketCreateRequest) transactionsrpc.BasketCreateReply {
	log := monitor.TxnLogger(ctx, c.log)
	spec, recipientLogin, err := c.buildBasket(ctx, req)
	if err != nil {
		return checkoutRefusal(err, domainrpc.CodeInvalid)
	}
	release, err := c.guard.Begin(ctx, spec.UserID)
	if err != nil {
		return checkoutRefusal(err, domainrpc.CodeUnavailable)
	}
	defer release()

	basket, err := c.createBasket(ctx, spec)
	if err != nil {
		log.Warn("tebex basket create failed",
			zap.Uint64("user_id", spec.UserID), zap.Uint64("gifted_by", spec.GiftedByID), zap.Error(err))
		return transactionsrpc.BasketCreateReply{Refusal: domainrpc.Refused(domainrpc.CodeUnavailable, "checkout is unavailable right now")}
	}

	return transactionsrpc.BasketCreateReply{
		Ident:          basket.Ident,
		CheckoutURL:    basket.CheckoutURL,
		RecipientLogin: recipientLogin,
	}
}

func (c *checkoutRPC) buildBasket(ctx context.Context, req transactionsrpc.BasketCreateRequest) (tebex.BasketSpec, string, error) {
	buyerID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return tebex.BasketSpec{}, "", bus.ErrInvalidUserID
	}
	switch req.PackageType {
	case "", "single", "subscription":
	default:
		return tebex.BasketSpec{}, "", errors.New("package_type must be single or subscription")
	}
	spec := tebex.BasketSpec{UserID: buyerID, IPAddress: validIPv4(req.IPAddress), PackageType: req.PackageType}
	if req.RecipientUsername == "" {
		return spec, "", nil
	}
	return c.buildGiftSpec(ctx, req, spec)
}

func (c *checkoutRPC) buildGiftSpec(ctx context.Context, req transactionsrpc.BasketCreateRequest, spec tebex.BasketSpec) (tebex.BasketSpec, string, error) {
	recipient := normalizeLogin(req.RecipientUsername)
	if recipient.empty() || utf8.RuneCountInString(string(recipient)) > twitchLoginMaxLen {
		return tebex.BasketSpec{}, "", errRecipientNotRegistered
	}
	view, err := c.resolveRecipient(ctx, recipient)
	if err != nil {
		return tebex.BasketSpec{}, "", err
	}
	if view.ID == spec.UserID {
		return tebex.BasketSpec{}, "", errors.New("that is your own account — use Subscribe instead")
	}
	spec.GiftMessage = sanitizeGiftMessage(req.GiftMessage)
	if noteHasLink(spec.GiftMessage) {
		return tebex.BasketSpec{}, "", errGiftMessageLink
	}
	spec.GiftedByID = spec.UserID
	spec.UserID = view.ID
	spec.PackageType = "single"
	return spec, view.Username, nil
}

func validIPv4(raw string) string {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil || ip.To4() == nil {
		return ""
	}
	return ip.String()
}

type login string

func (l login) empty() bool { return l == "" }

func (c *checkoutRPC) resolveRecipient(ctx context.Context, l login) (*usersrpc.AdminUserView, error) {
	view, err := c.lookupRecipient(ctx, l)
	if err != nil {
		return nil, err
	}
	return validateRecipient(view)
}

func (c *checkoutRPC) lookupRecipient(ctx context.Context, l login) (*usersrpc.AdminUserView, error) {
	reply, err := bus.RequestJSONTimeout[usersrpc.AdminReply](ctx, c.nc, c.userGetSubject,
		usersrpc.AdminRequest{Username: string(l)}, 3*time.Second)
	if err != nil {
		if bus.NotFoundReply(err) {
			return nil, errRecipientNotRegistered
		}
		c.log.Warn("gift recipient lookup failed", zap.String("login", string(l)), zap.Error(err))
		return nil, errRecipientLookup
	}
	if reply.User == nil {
		return nil, errRecipientNotRegistered
	}
	return reply.User, nil
}

func validateRecipient(view *usersrpc.AdminUserView) (*usersrpc.AdminUserView, error) {
	if view.ID == 0 || view.Banned {
		return nil, errRecipientNotEligible
	}
	if account.Status(strings.ToLower(view.Status)).Premium() {
		return nil, errRecipientAlreadyPremium
	}
	return view, nil
}

var (
	errRecipientNotRegistered  = constError("that user hasn't signed in to ItsBagelBot yet, so premium can't be gifted to them")
	errRecipientNotEligible    = constError("that account can't receive premium")
	errRecipientAlreadyPremium = constError("that user already has premium")
	errAlreadyPremium          = constError("that account already has premium coverage")
	errRecipientLookup         = constError("could not verify the recipient right now — try again in a moment")
	errGiftMessageLink         = constError("gift notes can't contain links or web addresses — please remove it and try again")
)

type constError string

func (e constError) Error() string { return string(e) }

const twitchLoginMaxLen = 25

func normalizeLogin(input string) login {
	return login(validate.NormalizeLogin(input))
}

const giftMessageMaxRunes = 280

func noteHasLink(sanitized string) bool {
	return sanitized != "" && validate.ContainsLink(sanitized)
}

func sanitizeGiftMessage(input string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, input)

	return strings.TrimSpace(utils.TruncateRunes(strings.TrimSpace(cleaned), giftMessageMaxRunes))
}
