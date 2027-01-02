// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/idempotency"

	"github.com/google/uuid"
)

func earnedPublications(earn map[earnKey]*earnAgg, joins map[earnKey]*idempotency.Handoff) counterPublications {
	handoffs := map[publicationOwner][]*idempotency.Handoff{}
	perUser := map[publicationOwner][]data.LoyaltyEarnEntry{}
	for key, agg := range earn {
		owner := key.publicationOwner
		if joins != nil {
			handoffs[owner] = append(handoffs[owner], joins[key])
		}
		perUser[owner] = append(perUser[owner], data.LoyaltyEarnEntry{
			ViewerID:     key.viewerID,
			ViewerLogin:  agg.login,
			ViewerName:   agg.name,
			Points:       agg.points,
			WatchSeconds: agg.watchSeconds,
		})
	}
	return publishPerUser(perUser, handoffs, data.EarnedSubject, func(owner publicationOwner, batchID string, chunk []data.LoyaltyEarnEntry) any {
		return data.LoyaltyEarnedDTO{BatchID: batchID, UserID: owner.broadcasterID, AccountCreatedAt: owner.accountCreatedAt, Entries: chunk}
	})
}

func (r *LoyaltyReporter) bumpPublications(bumps map[counterAgg]*bumpAgg, joins map[counterAgg]*idempotency.Handoff) counterPublications {
	handoffs := map[publicationOwner][]*idempotency.Handoff{}
	perUser := map[publicationOwner][]data.CounterBumpEntry{}
	for key, agg := range bumps {
		owner := publicationOwner{broadcasterID: key.broadcasterID}
		if joins != nil {
			handoffs[owner] = append(handoffs[owner], joins[key])
		}
		perUser[owner] = append(perUser[owner], data.CounterBumpEntry{
			Name:        key.name,
			Scope:       key.scope,
			ViewerID:    key.viewerID,
			ViewerLogin: agg.login,
			ViewerName:  agg.name,
			Command:     key.command,
			Delta:       agg.delta,
		})
	}
	var mixed counterPublications
	if r.partitionCounters && len(perUser) > 1 {
		mixed = partitionStats(perUser, handoffs)
	}
	legacy := publishPerUser(perUser, handoffs, data.CounterSubject, func(owner publicationOwner, batchID string, chunk []data.CounterBumpEntry) any {
		return data.CounterBumpedDTO{BatchID: batchID, UserID: owner.broadcasterID, Bumps: chunk}
	})
	return append(mixed, legacy...)
}

func publishPerUser[E any](perUser map[publicationOwner][]E, handoffs map[publicationOwner][]*idempotency.Handoff, subject func(uint64) string, wrap func(owner publicationOwner, batchID string, chunk []E) any) counterPublications {
	pending := make(counterPublications, 0, len(perUser))
	for owner, entries := range perUser {
		for start := 0; start < len(entries); start += loyaltyChunk {
			chunk := entries[start:min(start+loyaltyChunk, len(entries))]
			batchID := uuid.NewString()
			var listeners []*idempotency.Handoff
			if hs := handoffs[owner]; hs != nil {
				listeners = hs[start : start+len(chunk)]
			}
			pending = append(pending, counterPublication{
				handoffs: listeners, id: batchID, subject: subject(owner.broadcasterID), payload: wrap(owner, batchID, chunk),
				entries: len(chunk),
			})
		}
	}
	return pending
}

type counterChunk struct {
	channels []data.CounterChannel
	entries  int
	handoffs []*idempotency.Handoff
}

func partitionStats(perUser map[publicationOwner][]data.CounterBumpEntry, handoffs map[publicationOwner][]*idempotency.Handoff) counterPublications {
	var pending counterPublications
	var chunk counterChunk
	for owner, bumps := range perUser {
		channel := data.CounterChannel{UserID: owner.broadcasterID, Bumps: bumps}
		if !channel.Partitionable() {
			continue
		}
		if chunk.entries+len(bumps) > loyaltyChunk {
			pending = append(pending, chunk.publication())
			chunk = counterChunk{}
		}
		chunk.channels = append(chunk.channels, channel)
		chunk.entries += len(bumps)
		chunk.handoffs = append(chunk.handoffs, handoffs[owner]...)
		delete(perUser, owner)
	}
	if chunk.entries > 0 {
		pending = append(pending, chunk.publication())
	}
	return pending
}

func (c counterChunk) publication() counterPublication {
	id := uuid.NewString()
	first := c.channels[0]
	dto := data.CounterBumpedDTO{BatchID: id, Channels: c.channels}
	if len(c.channels) == 1 {
		dto = data.CounterBumpedDTO{BatchID: id, UserID: first.UserID, Bumps: first.Bumps}
	}
	return counterPublication{id: id, subject: data.CounterSubject(first.UserID), payload: dto, entries: c.entries, handoffs: c.handoffs}
}
