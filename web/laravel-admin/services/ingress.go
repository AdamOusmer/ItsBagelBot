// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus"
)

type Ingress struct {
	Hub   *bus.Hub
	lanes *laneBoard
	feed  *feedHub
}

func newIngress(hub *bus.Hub, log *zap.Logger, statusPrefix string) *Ingress {
	return &Ingress{Hub: hub, lanes: newLaneBoard(hub, log), feed: newFeedHub(hub, log, statusPrefix)}
}
