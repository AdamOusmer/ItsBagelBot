// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"ItsBagelBot/app/db/transactions/agreements"
	"ItsBagelBot/app/db/transactions/ent"
	// Without the ent runtime import every write fails.
	_ "ItsBagelBot/app/db/transactions/ent/runtime"
	giveawayengine "ItsBagelBot/app/db/transactions/giveaway"
	"ItsBagelBot/app/db/transactions/kofi"
	"ItsBagelBot/app/db/transactions/mail"
	"ItsBagelBot/app/db/transactions/repository"
	"ItsBagelBot/app/db/transactions/rpc"
	"ItsBagelBot/app/db/transactions/tebex"
	"ItsBagelBot/app/db/transactions/web"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/email"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"
	"ItsBagelBot/pkg/tlsenv"

	"github.com/nats-io/nats.go"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
)

const (
	serviceName = "transactions"
	queueGroup  = "transactions-rpc"
)

func main() {
	core, done := svcboot.NewCore(serviceName)
	defer done()
	log := core.Log

	client, store := databoot.MustOpen(core, ent.NewClient, ent.Driver, func(ctx context.Context, client *ent.Client, _ string) error {
		return client.Schema.Create(ctx)
	})
	defer store.Close()

	repo := repository.NewTransactions(client)

	nc := svcboot.MustRPCConn(core, bus.RPCURL(core.NATSURL))
	defer nc.Close()

	dashboardOrigin := env.Get("DASHBOARD_ORIGIN", "https://dashboard.itsbagelbot.com")
	webhookSecret := env.Get("TEBEX_WEBHOOK_SECRET", "")
	giveawayConfig := giveawayengine.ConfigFromEnv()
	giveawayProvider, providerAvailable := newGiveawayProvider(giveawayConfig, log.Named("giveaways"))
	if !providerAvailable {
		giveawayConfig.ProviderMutations = false
	}
	checkoutConfigured, checkoutAuth := setupCheckout(checkoutRuntime{webhookSecret: webhookSecret, nc: nc, db: client, nrApp: core.NR, dashboardOrigin: dashboardOrigin, agreements: giveawayProvider, log: log})

	sendSubject := conf.AdminNotifications.Get() + ".send"
	mailer := newMailer(dashboardOrigin, log)

	emailSubject := conf.UsersEmailSubject.Get()
	notifier := rpc.NewGiftNotifier(bus.RPCWiring{NC: nc, Log: log.Named("gift")}, rpc.GiftNotifierConfig{SendSubject: sendSubject, EmailSubject: emailSubject, UserGetSubject: conf.UsersGetSubject.Get(), Mailer: mailer})
	billingSubject := conf.BillingApplySubject.Get()
	billing := rpc.NewBillingApplier(nc, billingSubject)

	usersGiveaways := rpc.NewUsersGiveawayClient(nc)
	giveawayStore := giveawayengine.NewStore(client)
	giveawayEngine := newGiveawayEngine(giveawayRuntimeConfig{Store: giveawayStore, Users: usersGiveaways, Mailer: mailer, Provider: giveawayProvider, Config: giveawayConfig})
	giveawayRPC := rpc.NewGiveawayRPC(rpc.GiveawayRPCConfig{Store: giveawayStore, DB: client, Users: usersGiveaways, Config: giveawayConfig, RulesVersion: env.Get("GIVEAWAYS_RULES_VERSION", "premium-giveaway-v1"), Log: log.Named("giveaways")})
	if err := rpc.SubscribeGiveaways(bus.RPCWiring{NC: nc, App: core.NR, Queue: queueGroup, Log: log.Named("giveaways")}, giveawayRPC); err != nil {
		log.Fatal("failed to subscribe giveaways rpc", zap.Error(err))
	}
	donations := repository.NewDonations(client)
	subscribeAdminRPCs(adminRPCs{nc: nc, nrApp: core.NR, log: log, users: usersGiveaways, mailer: mailer, ledger: donations})
	go func() {
		if err := giveawayEngine.Run(core.Ctx); err != nil && core.Ctx.Err() == nil {
			log.Warn("giveaway engine stopped", zap.Error(err))
		}
	}()

	startAgreementSweep(core.Ctx, agreements.Sweeper{Ledger: repo, Accounts: usersGiveaways, Provider: giveawayProvider, Log: log.Named("agreements")})

	healthSet := store.NewHealthSet(nc, queueGroup)

	handler := web.New(repo, web.Config{
		WebhookSecret: webhookSecret,
		Health:        healthSet,
		NotifyGift:    notifier.Notify,
		ApplyBilling:  billing.Apply,
		RecordBillingIncident: func(ctx context.Context, incident web.BillingIncident) error {
			return recordGiveawayBillingIncident(ctx, client, incident)
		},
		KofiToken: kofi.Token(env.Get("KOFI_VERIFICATION_TOKEN", "")),
		Donations: donations,
		App:       core.NR,
	}, log.Named("http"))

	httpServer := &http.Server{
		Addr:         core.ListenAddr,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: web.WriteTimeout,
	}

	tlsPair, err := tlsenv.PairFromEnv("TLS_CERT_FILE", "TLS_KEY_FILE")
	if err != nil {
		log.Fatal("transactions tls misconfigured", zap.Error(err))
	}

	httpServer.TLSConfig, err = tlsPair.ServerConfig()
	if err != nil {
		log.Fatal("transactions tls cert unusable", zap.Error(err))
	}

	logReady(log, readiness{webhookConfigured: webhookSecret != "", listenAddr: core.ListenAddr, tls: tlsPair.Configured(), checkout: checkoutConfigured, checkoutAuth: checkoutAuth, giveaways: giveawayConfig})

	serveHTTP(core.Ctx, listener{srv: httpServer}, log)
}

func startAgreementSweep(ctx context.Context, sweeper agreements.Sweeper) {
	if sweeper.Provider == nil {
		sweeper.Log.Warn("subscriptions of closed accounts are not cancelled: TEBEX_CHECKOUT_PROJECT_ID / TEBEX_CHECKOUT_PRIVATE_KEY not configured")
		return
	}
	go sweeper.Run(ctx)
}

type readiness struct {
	webhookConfigured bool
	listenAddr        string
	tls               bool
	checkout          bool
	checkoutAuth      bool
	giveaways         giveawayengine.Config
}

func logReady(log *zap.Logger, r readiness) {
	log.Info("transactions service ready",
		zap.String("listen_addr", r.listenAddr),
		zap.Bool("tls_enabled", r.tls),
		zap.Bool("tebex_webhook_configured", r.webhookConfigured),
		zap.Bool("kofi_webhook_configured", kofi.Token(env.Get("KOFI_VERIFICATION_TOKEN", "")).Configured()),
		zap.Bool("tebex_checkout_configured", r.checkout),
		zap.Bool("tebex_checkout_auth_configured", r.checkoutAuth),
		zap.Bool("giveaways_new_awards_enabled", r.giveaways.NewAwardsEnabled),
		zap.Bool("giveaways_interval_rule_verified", r.giveaways.IntervalRuleVerified),
		zap.Bool("giveaways_provider_mutations_enabled", r.giveaways.CanMutateProvider()),
	)
}

type adminRPCs struct {
	nc     *nats.Conn
	nrApp  *newrelic.Application
	log    *zap.Logger
	users  *rpc.UsersGiveawayClient
	mailer *mail.Mailer
	ledger *repository.Donations
}

func subscribeAdminRPCs(a adminRPCs) {
	wiring := func(name string) bus.RPCWiring {
		return bus.RPCWiring{NC: a.nc, App: a.nrApp, Queue: queueGroup, Log: a.log.Named(name)}
	}
	if err := rpc.SubscribeGrantEmail(wiring("grant-email"), rpc.GrantEmailConfig{Users: a.users, Mailer: a.mailer}); err != nil {
		a.log.Fatal("failed to subscribe premium grant email rpc", zap.Error(err))
	}
	if err := rpc.SubscribeDonations(wiring("donations"), rpc.DonationsConfig{Users: a.users, Ledger: a.ledger}); err != nil {
		a.log.Fatal("failed to subscribe donations rpc", zap.Error(err))
	}
}

type checkoutRuntime struct {
	webhookSecret   string
	nc              *nats.Conn
	db              *ent.Client
	nrApp           *newrelic.Application
	dashboardOrigin string
	agreements      tebex.RecurringProvider
	log             *zap.Logger
}

func setupCheckout(runtime checkoutRuntime) (configured, auth bool) {
	nc, db, nrApp, dashboardOrigin, log := runtime.nc, runtime.db, runtime.nrApp, runtime.dashboardOrigin, runtime.log

	webstoreToken := env.Get("TEBEX_WEBSTORE_TOKEN", env.Get("TEBEX_HEADLESS_TOKEN", ""))
	privateKey := env.Get("TEBEX_PRIVATE_KEY", env.Get("TEBEX_SECRET_KEY", env.Get("TEBEX_API_PRIVATE_KEY", "")))
	packageID := env.GetInt("TEBEX_PACKAGE_ID", 0)
	if webstoreToken == "" || packageID <= 0 {
		log.Warn("tebex checkout rpc disabled: TEBEX_WEBSTORE_TOKEN / TEBEX_PACKAGE_ID not configured")
		return false, privateKey != ""
	}

	tebexClient, err := tebex.New(tebex.Config{
		WebhookSecret:  runtime.webhookSecret,
		WebstoreToken:  webstoreToken,
		PrivateKey:     privateKey,
		PackageID:      packageID,
		TrialPackageID: env.GetInt("TEBEX_TRIAL_PACKAGE_ID", 0),
		PackageType:    env.Get("TEBEX_PACKAGE_TYPE", "subscription"),
		CompleteURL:    dashboardOrigin + "/billing?checkout=complete",
		CancelURL:      dashboardOrigin + "/billing?checkout=cancelled",
	})
	if err != nil {
		log.Fatal("failed to build tebex client", zap.Error(err))
	}

	userGetSubject := conf.UsersGetSubject.Get()
	prefix := conf.TransactionsPrefix.Get()
	usersGiveaways := rpc.NewUsersGiveawayClient(nc)
	guard := rpc.NewCheckoutGuard(db, usersGiveaways, runtime.agreements)
	if err := rpc.SubscribeCheckout(
		bus.RPCWiring{NC: nc, App: nrApp, Queue: queueGroup, Log: log},
		tebexClient,
		rpc.CheckoutConfig{Prefix: prefix, UserGetSubject: userGetSubject, Guard: guard, History: repository.NewTransactions(db)},
	); err != nil {
		log.Fatal("failed to subscribe checkout rpc", zap.Error(err))
	}

	return true, privateKey != ""
}

func newMailer(dashboardOrigin string, log *zap.Logger) *mail.Mailer {

	cfg, err := email.FromEnv("RESEND")
	if err != nil {
		log.Warn("gift email disabled: RESEND_API not configured")
		return nil
	}
	if cfg.From == "" {
		cfg.From = "ItsBagelBot <no-reply@itsbagelbot.com>"
	}

	return mail.New(cfg, dashboardOrigin)
}

type listener struct {
	srv *http.Server
}

// Empty file names keep per-handshake cert reloads; naming them snapshots the cert at boot.
func (l listener) serve() error {
	if l.srv.TLSConfig != nil {
		return l.srv.ListenAndServeTLS("", "")
	}
	return l.srv.ListenAndServe()
}

func serveHTTP(ctx context.Context, l listener, log *zap.Logger) {
	srv := l.srv

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- l.serve()
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("transactions http server stopped", zap.Error(err))
		}
	}

	log.Info("transactions service shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Warn("transactions http server shutdown failed", zap.Error(err))
	}
}
