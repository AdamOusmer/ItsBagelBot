// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package servetls

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"net"
	"net/http"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"ItsBagelBot/pkg/tlsenv"
)

const (
	CommandName = "serve:tls"
	defaultAddr = ":3000"
	idleTimeout = 95 * time.Second
)

type Command struct {
	Handler  func() http.Handler
	Addr     string
	OnListen func(net.Addr)
}

func (c *Command) Name() string        { return CommandName }
func (c *Command) Description() string { return "Serve the application over HTTPS" }
func (c *Command) LongRunning() bool   { return true }
func (c *Command) WithTicks() bool     { return true }

func (c *Command) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.Addr, "addr", defaultAddr, "address to listen on")
}

func IsServerHost(host laravel.Host) bool {
	if host.IsServer() {
		return true
	}
	return host.IsCommand() && host.Command == CommandName
}

func (c *Command) Run(ctx context.Context, out *console.Console) error {
	tlsCfg, err := loadTLSConfig()
	if err != nil {
		return err
	}
	addr := c.Addr
	if addr == "" {
		addr = defaultAddr
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if c.OnListen != nil {
		c.OnListen(ln.Addr())
	}
	srv := &http.Server{
		Handler:           c.Handler(),
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       idleTimeout,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	out.Infof("TLS server listening on %s", ln.Addr())
	return serveUntilDone(ctx, srv, tls.NewListener(ln, tlsCfg))
}

func loadTLSConfig() (*tls.Config, error) {
	pair, err := tlsenv.PairFromEnv("TLS_CERT_FILE", "TLS_KEY_FILE")
	if err != nil {
		return nil, err
	}
	cfg, err := pair.ServerConfig()
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, errors.New("serve:tls: TLS_CERT_FILE and TLS_KEY_FILE must be set")
	}
	return cfg, nil
}

func serveUntilDone(ctx context.Context, srv *http.Server, ln net.Listener) error {
	served := make(chan error, 1)
	go func() {
		served <- srv.Serve(ln)
	}()
	select {
	case err := <-served:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
