// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"crypto/tls"
	"log"
	"net"
	"os"
	"sync/atomic"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

const (
	connWriteTimeout  = 5 * time.Second
	keepAliveInterval = 10 * time.Second

	pipelineMultiplex = 2
	pipelineRingScale = 8
	// Pipelines at least this long use the side pool, so bulk work never queues ahead of a chat read.
	bulkPipeline = 8

	sidePoolSize     = 64
	sidePoolIdleTime = 30 * time.Second

	primaryBufferSize = 32 << 10
	localBufferSize   = 8 << 10

	localDialTimeout     = 300 * time.Millisecond
	localFailureCooldown = 2 * time.Second
)

func BuildClientOption(address, password string) valkey_go.ClientOption {
	return buildOption(address, password, nil)
}

func withPipelining(opts valkey_go.ClientOption) valkey_go.ClientOption {
	opts.ConnWriteTimeout = connWriteTimeout
	opts.Dialer.KeepAlive = keepAliveInterval
	opts.PipelineMultiplex = pipelineMultiplex
	opts.RingScaleEachConn = pipelineRingScale
	opts.BlockingPipeline = bulkPipeline
	opts.BlockingPoolSize = sidePoolSize
	opts.BlockingPoolCleanup = sidePoolIdleTime
	return opts
}

// No replica reads: this route serves writes, Primary views and keyspace subscriptions.
func buildOption(address, password string, tlsConfig *tls.Config) valkey_go.ClientOption {
	opts := valkey_go.ClientOption{
		InitAddress:         []string{address},
		ReadBufferEachConn:  primaryBufferSize,
		WriteBufferEachConn: primaryBufferSize,
		Password:            password,
		DisableCache:        true,
		TLSConfig:           cloneTLSConfig(tlsConfig),
	}
	if tlsConfig != nil {
		opts.DialCtxFn = nativeTLSDial
	}

	if isSentinelAddress(address) {
		opts.Sentinel = valkey_go.SentinelOption{
			MasterSet: "myprimary",
			Password:  password,
			TLSConfig: cloneTLSConfig(tlsConfig),
		}
	}
	return withPipelining(opts)
}

type Client struct {
	valkey_go.Client
	local          valkey_go.Client
	pubsub         *lazyValkeyClient
	localSkipUntil atomic.Int64
}

func NewClient(address, password string) (valkey_go.Client, error) {
	return newClient(address, password, valkey_go.NewClient)
}

func newClient(address, password string, open valkeyClientFactory) (valkey_go.Client, error) {
	tlsConfig, err := clientTLSConfig()
	if err != nil {
		return nil, err
	}
	address = secureAddress(address, tlsConfig != nil)
	master, err := open(buildOption(address, password, tlsConfig))
	if err != nil {
		return nil, err
	}

	if !isSentinelAddress(address) {
		return &Client{Client: master}, nil
	}

	wrapped := &Client{
		Client: master,
		pubsub: newLazyValkeyClient(
			buildOption(address, password, tlsConfig),
			valkey_go.NewClient,
		),
	}

	nodeIP, configured := os.Getenv("NODE_IP"), os.Getenv("VALKEY_LOCAL_ADDR")
	if nodeIP == "" && configured == "" {
		return wrapped, nil
	}

	localAddress := (localEndpoint{
		nodeIP:     nodeIP,
		configured: configured,
		tlsEnabled: tlsConfig != nil,
	}).address()
	local, err := open((localReadConfig{
		address:   localAddress,
		password:  password,
		tlsConfig: tlsConfig,
	}).option())
	if err != nil {
		log.Printf("valkey: node-local read client unavailable (%v); reading via Sentinel", err)
		return wrapped, nil
	}

	log.Printf("valkey: reading from node-local instance %s", localAddress)
	wrapped.local = local
	return wrapped, nil
}

type localReadConfig struct {
	address   string
	password  string
	tlsConfig *tls.Config
}

func (c localReadConfig) option() valkey_go.ClientOption {
	return withPipelining(valkey_go.ClientOption{
		InitAddress:         []string{c.address},
		Password:            c.password,
		DisableCache:        true,
		TLSConfig:           cloneTLSConfig(c.tlsConfig),
		ReadBufferEachConn:  localBufferSize,
		WriteBufferEachConn: localBufferSize,
		Dialer:              net.Dialer{Timeout: localDialTimeout},
		DisableRetry:        true,
	})
}

type localEndpoint struct {
	nodeIP     string
	configured string
	tlsEnabled bool
}

func (e localEndpoint) address() string {
	if e.configured != "" {
		return secureAddress(e.configured, e.tlsEnabled)
	}
	port := plainDataPort
	if e.tlsEnabled {
		port = tlsDataPort
	}
	return net.JoinHostPort(e.nodeIP, port)
}
