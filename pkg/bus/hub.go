// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"sync"

	"github.com/nats-io/nats.go"
	jsapi "github.com/nats-io/nats.go/jetstream"
)

const defaultAliasReplicas = 3

type Hub struct {
	nc *nats.Conn
	js jsapi.JetStream

	aliasReplicas int
	aliasMu       sync.Mutex
	aliases       jsapi.KeyValue
}

func ConnectHub(url, name string) (*Hub, error) {
	nc, err := nats.Connect(busURL(endpoint(url)), busOptions(clientName(name))...)
	if err != nil {
		return nil, err
	}
	return newHub(nc)
}

func newHub(nc *nats.Conn) (*Hub, error) {
	js, err := jsapi.NewWithDomain(nc, JSDomain())
	if err != nil {
		return nil, err
	}
	return &Hub{nc: nc, js: js, aliasReplicas: defaultAliasReplicas}, nil
}

func (h *Hub) Close() { h.nc.Close() }
