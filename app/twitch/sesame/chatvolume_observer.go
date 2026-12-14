// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/internal/chatvolume"
)

type chatVolumeObserver struct {
	store *chatvolume.Store
}

func (o chatVolumeObserver) Observe(ev engine.ObservedEvent) {
	o.store.Observe(volumeEvent(ev))
}

func (o chatVolumeObserver) ObserveBatch(events []engine.ObservedEvent) {
	batch := make([]chatvolume.Event, len(events))
	for i, event := range events {
		batch[i] = volumeEvent(event)
	}
	o.store.ObserveBatch(batch)
}

func volumeEvent(ev engine.ObservedEvent) chatvolume.Event {
	return chatvolume.Event{
		BroadcasterID: ev.BroadcasterID,
		Type:          ev.Type,
		At:            ev.At,
		Handled:       ev.Handled,
	}
}
