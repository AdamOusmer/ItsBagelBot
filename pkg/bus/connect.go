// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"crypto/tls"
	"crypto/x509"
	"math/rand/v2"
	"regexp"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/tlsenv"
)

func JSDomain() string { return env.Get("NATS_JS_DOMAIN", "hub") }

type clientName string

type endpoint string

func serverList(override endpoint) string {
	leaf := env.Get("NATS_LEAF_URL", "")
	if leaf != "" {
		return leaf
	}
	return string(override)
}

type connectionIdentity struct {
	name     string
	jwt      string
	nkeySeed string
}

func baseOptions(identity connectionIdentity) []nats.Option {
	opts := []nats.Option{
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2 * time.Second),
		nats.ReconnectBufSize(32 * 1024 * 1024),
		nats.WriteBufferSize(writeBufferSize()),

		nats.PingInterval(20 * time.Second),
		nats.MaxPingsOutstanding(3),
		nats.Timeout(15 * time.Second),
		nats.RetryOnFailedConnect(true),
		nats.IgnoreAuthErrorAbort(),
		nats.ErrorHandler(logAsyncError),
		// Discovered hub pod IPs bypass Service readiness; dialing them piled 222 of 227 BUS clients on one hub (2026-10-11).
		nats.IgnoreDiscoveredServers(),
	}

	if option := tlsSecureOption(); option != nil {
		opts = append(opts, option)
	}

	if identity.name != "" {
		opts = append(opts, nats.Name(identity.name))
	}

	if identity.jwt != "" && identity.nkeySeed != "" {
		opts = append(opts, nats.UserJWTAndSeed(identity.jwt, identity.nkeySeed))
	}

	return opts
}

var violatedSubjectPattern = regexp.MustCompile(`"([^"]+)"`)

func logAsyncError(_ *nats.Conn, sub *nats.Subscription, err error) {
	subject := ""
	if sub != nil {
		subject = sub.Subject
	}
	if subject == "" && err != nil {
		if match := violatedSubjectPattern.FindStringSubmatch(err.Error()); len(match) == 2 {
			subject = match[1]
		}
	}
	zap.L().Error("nats asynchronous error",
		zap.String("subject", subject),
		zap.Error(err))
}

func failedTLSOption(err error) nats.Option {
	return func(*nats.Options) error { return err }
}

func natsCAPool() *x509.CertPool {
	caPEM := env.Get("NATS_CA_PEM", "")
	if caPEM == "" {
		return nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(caPEM)) {
		return nil
	}
	return pool
}

func tlsSecureOption() nats.Option {
	pool := natsCAPool()
	if pool == nil {
		return nil
	}

	cfg := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS13, CurvePreferences: tlsenv.PostQuantumCurves()}
	pair, err := tlsenv.PairFromEnv("NATS_CLIENT_CERT_FILE", "NATS_CLIENT_KEY_FILE")
	if err != nil {
		return failedTLSOption(err)
	}
	if pair.Configured() {
		cfg.GetClientCertificate = pair.GetClientCertificate
	}
	return nats.Secure(cfg)
}

func rpcOptions(name clientName) []nats.Option {
	opts := baseOptions(connectionIdentity{
		name:     string(name),
		jwt:      env.Get("NATS_RPC_JWT", env.Get("NATS_JWT", "")),
		nkeySeed: env.Get("NATS_RPC_NKEY_SEED", env.Get("NATS_NKEY_SEED", "")),
	})
	// Ordered on the RPC plane only: leaf first, hub second. Unshuffled BUS pools ended 0/5/222 across nats-0/1/2 after a hub roll (2026-10-11).
	opts = append(opts, nats.DontRandomize())
	if option := leafFailbackOption(); option != nil {
		opts = append(opts, option)
	}
	return opts
}

func busReconnectDelay(attempt int) time.Duration {
	base := min(125*time.Millisecond<<min(attempt-1, 4), 2*time.Second)
	return base + rand.N(base/2)
}

func busOptions(name clientName) []nats.Option {
	identity := connectionIdentity{
		name:     string(name),
		jwt:      env.Get("NATS_JWT", ""),
		nkeySeed: env.Get("NATS_NKEY_SEED", ""),
	}
	opts := append(baseOptions(identity), nats.CustomReconnectDelay(busReconnectDelay))
	if option := hubFailbackOption(identity); option != nil {
		opts = append(opts, option)
	}
	return opts
}

func Connect(url string, name string) (*nats.Conn, error) {
	return nats.Connect(serverList(endpoint(url)), rpcOptions(clientName(name))...)
}

func jsDomainOption() []nats.JSOpt {
	return []nats.JSOpt{nats.Domain(JSDomain())}
}

func RPCURL(busURL string) string {
	return env.Get("NATS_RPC_URL", busURL)
}

func busURL(url endpoint) string {
	if hub := env.Get("NATS_HUB_URL", ""); hub != "" {
		return hub
	}
	return serverList(url)
}

func busPublishURL(url endpoint) string {
	if publish := env.Get("NATS_HUB_PUBLISH_URL", ""); publish != "" {
		return publish
	}
	return busURL(url)
}

func writeBufferSize() int {
	return max(env.GetInt("NATS_WRITE_BUFFER_SIZE", 32*1024), 32*1024)
}
