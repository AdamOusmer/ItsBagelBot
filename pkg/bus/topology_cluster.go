// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package bus

import "github.com/nats-io/nats.go"

const (
	streamReplicas          = 3
	systemOutgressStorage   = nats.FileStorage
	defaultIngressPartition = "off"
)

func streamBytes(n int64) int64 { return n }
