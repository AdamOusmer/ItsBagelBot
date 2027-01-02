//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"context"
	"log"
	"maps"
	"net"
	"strings"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	valkey_go "github.com/valkey-io/valkey-go"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	lsession "go.laravel.com/session"
	"go.laravel.com/web"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/logger"
	"ItsBagelBot/pkg/playqueue"
	"ItsBagelBot/pkg/songqueue"
	uitemplates "ItsBagelBot/ui/templates"

	"ItsBagelBot/web/console/kit"
	bagelsession "ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/console/platform/store"
	"ItsBagelBot/web/dashboard/services"
)

const (
	natsReadyTimeout = 5 * time.Second
	valkeyDialLimit  = 100 * time.Millisecond
)

var sessions = lsession.NewMemoryStore(bagelsession.TTL)

func Build(env *config.Env, app *laravel.App) *services.Services {
	cfg := withDefaults(services.LoadConfig(env), env)
	catalog, err := kit.LoadCatalog(cfg.LocalesDir)
	if err != nil {
		log.Fatalf("dev runtime: locales: %T", err)
	}
	client, live := connectValkey(cfg.ValkeyAddr, cfg.ValkeyPassword)
	if live {
		seedValkey(client)
	} else {
		client = unreachableValkey()
	}
	rt := newRuntime(cfg)
	store := songqueue.NewValkeySongQueueStore(client, time.Hour, nil)
	rt.routes[cfg.Subjects.Gossip+"."+gossiprpc.SpotifyUnqueue] = func(body object) any {
		req := gossiprpc.SpotifyUnqueueRequest{ChannelID: text(body, "channel_id")}
		ids, _ := body["request_ids"].([]any)
		for _, id := range ids {
			value, _ := id.(string)
			req.IDs = append(req.IDs, value)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		return store.Unqueue(ctx, req)
	}
	maps.Copy(rt.routes, rt.queueRoutes(playqueue.NewStore(client)))
	built, err := services.Assemble(app, cfg, logger.New("development"), services.Backends{NATS: startFixtureBus(rt), Valkey: client, Catalog: catalog})
	if err != nil {
		log.Fatalf("dev runtime: services: %T", err)
	}
	return built
}

func withDefaults(cfg services.Config, env *config.Env) services.Config {
	if cfg.Origin == "" {
		cfg.Origin = strings.TrimRight(env.String("APP_URL", "http://localhost:8000"), "/")
	}
	if cfg.SpotifyRedirectURI == "" {
		cfg.SpotifyRedirectURI = cfg.Origin + "/spotify/callback"
	}
	return cfg
}

func startFixtureBus(rt *runtime) *nats.Conn {
	server, err := natsserver.NewServer(&natsserver.Options{Host: "127.0.0.1", Port: -1, NoLog: true, NoSigs: true})
	if err != nil {
		log.Fatalf("dev runtime: nats: %T", err)
	}
	server.Start()
	if !server.ReadyForConnections(natsReadyTimeout) {
		log.Fatal("dev runtime: nats did not start")
	}
	conn, err := nats.Connect(server.ClientURL())
	if err != nil {
		log.Fatalf("dev runtime: nats connect: %T", err)
	}
	_, err = conn.Subscribe(">", func(msg *nats.Msg) {
		if !answerable(msg) {
			return
		}
		_ = msg.Respond(rt.reply(msg.Subject, msg.Data))
	})
	if err != nil {
		log.Fatalf("dev runtime: nats subscribe: %T", err)
	}
	return conn
}

func answerable(msg *nats.Msg) bool {
	return msg.Reply != "" && !isInternalSubject(msg.Subject)
}

func isInternalSubject(subject string) bool {
	return strings.HasPrefix(subject, "_INBOX.") || strings.HasPrefix(subject, "$")
}

func unreachableValkey() valkey_go.Client {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("dev runtime: valkey placeholder: %T", err)
	}
	address := listener.Addr().String()
	_ = listener.Close()
	client, _ := valkey_go.NewClient(valkey_go.ClientOption{
		InitAddress: []string{address}, ForceSingleClient: true, DisableRetry: true, DisableCache: true,
		Dialer: net.Dialer{Timeout: valkeyDialLimit},
	})
	return client
}

func Apply(opts *laravel.Options) {
	base := opts.Middleware
	opts.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
		base(m, cfg)
		m.Web = withFixtureSignIn(m.Web)
	}
	opts.Register = func(app *laravel.Registrar) error {
		app.Views("ui", uitemplates.FS)
		app.SessionStore(store.Driver, sessions)
		app.CacheStore(store.Driver, cache.NewMemoryStore())
		return nil
	}
}

func withFixtureSignIn(stack web.Stack) web.Stack {
	out := web.Stack{}
	for _, handler := range stack {
		out = append(out, handler)
		if _, ok := handler.(lmiddleware.StartSession); ok {
			out = append(out, fixtureSignIn())
		}
	}
	return out
}

func fixtureSignIn() web.Middleware {
	start := lmiddleware.StartSession{Store: sessions}
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if r.HasSession() {
			return next(signedIn(r))
		}
		return start.Handle(r, func(r *web.Request) *web.Response { return next(signedIn(r)) })
	})
}

func signedIn(r *web.Request) *web.Request {
	if bagelsession.Current(r) == nil {
		scopes := kit.TwitchScopes(services.From(r.Context()).Config.LoginScopes)
		bagelsession.Put(r, bagelsession.New(bagelsession.Session{
			UserID: ownerID, Login: ownerLogin, DisplayName: ownerDisplay, Role: bagelsession.RoleStreamer, SID: "demo-session", Scopes: scopes,
		}, bagelsession.TTL))
	}
	return r
}
