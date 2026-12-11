// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package servetls_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/servetls"
)

func writeSelfSignedPair(t *testing.T) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile := filepath.Join(dir, "tls.crt")
	keyFile := filepath.Join(dir, "tls.key")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}

func bootTestServer(t *testing.T, ticks *atomic.Int32) (string, context.CancelFunc, <-chan error) {
	t.Helper()
	var appRef *laravel.App
	addrCh := make(chan string, 1)
	cmd := &servetls.Command{
		Handler:  func() http.Handler { return appRef },
		OnListen: func(addr net.Addr) { addrCh <- addr.String() },
	}
	opts := laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/healthz", func(*web.Request) *web.Response {
					return web.Text("ok").WithHeader("Cache-Control", "no-store")
				})
			},
		},
		Commands: []laravel.Command{cmd},
		Ticks: []laravel.Tick{{
			Name:        "test-tick",
			Every:       10 * time.Millisecond,
			Immediately: true,
			When:        servetls.IsServerHost,
			Run: func(context.Context) error {
				ticks.Add(1)
				return nil
			},
		}},
	}
	app, err := laravel.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	appRef = app

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- app.Call(ctx, console.New(nil, io.Discard, io.Discard), servetls.CommandName, "--addr", "127.0.0.1:0")
	}()
	return <-addrCh, cancel, done
}

func assertHTTPSHealthz(t *testing.T, addr string) {
	t.Helper()
	client := &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	resp, err := client.Get("https://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("GET /healthz = %d %q", resp.StatusCode, string(body))
	}
}

func waitForTick(t *testing.T, ticks *atomic.Int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for ticks.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if ticks.Load() == 0 {
		t.Fatal("expected at least one tick to run under serve:tls")
	}
}

func TestServeTLSBootsWithSelfSignedPairAndRunsTicks(t *testing.T) {
	certFile, keyFile := writeSelfSignedPair(t)
	t.Setenv("APP_ENV", "testing")
	t.Setenv("CACHE_STORE", "memory")
	t.Setenv("SESSION_DRIVER", "memory")
	t.Setenv("OTEL_SDK_DISABLED", "true")
	t.Setenv("TLS_CERT_FILE", certFile)
	t.Setenv("TLS_KEY_FILE", keyFile)

	var ticks atomic.Int32
	addr, cancel, done := bootTestServer(t, &ticks)
	defer cancel()

	assertHTTPSHealthz(t, addr)
	waitForTick(t, &ticks)

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve:tls exit error: %v", err)
	}
}
