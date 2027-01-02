// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/app/gossip/internal/providers/mcsr"
	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	"ItsBagelBot/pkg/env"
)

func (w jobsWiring) startRanked(active []provider.Provider) {
	if env.Get("GOSSIP_JOBS_BUS_JWT", "") == "" {
		return
	}
	for _, p := range active {
		if ranked, ok := p.(*mcsr.Ranked); ok {
			out := &overlayPages[feed.RankedFrame]{template: overlays.TemplateMCSR, queue: "gossip-mcsr"}
			watch := ranked.BindWatch(w.store, out.publish)
			out.onPresence = watch.Presence
			go watch.Run(w.ctx)
			go out.connect(w)
		}
	}
}
