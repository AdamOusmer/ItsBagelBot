// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package data

import (
	"errors"
	"slices"
)

const CounterChunkSize = 1000

type CounterChannel struct {
	UserID uint64             `json:"user_id"`
	Bumps  []CounterBumpEntry `json:"bumps"`
}

func (c CounterChannel) Partitionable() bool {
	if c.UserID == 0 || len(c.Bumps) == 0 {
		return false
	}
	if len(c.Bumps) > len(systemCounterNames) {
		return false
	}
	var seen uint64
	for _, b := range c.Bumps {
		idx := slices.Index(systemCounterNames, b.Name)
		if idx < 0 || !b.channelStat() {
			return false
		}
		bit := uint64(1) << idx
		if seen&bit != 0 {
			return false
		}
		seen |= bit
	}
	return true
}

func (b CounterBumpEntry) channelStat() bool {
	return b == (CounterBumpEntry{Name: b.Name, Scope: CounterScopeChannel, Delta: b.Delta}) && b.Delta > 0
}

var errCounterPartition = errors.New("invalid counter partition")

func (dto CounterBumpedDTO) ValidatePartition(subject string) error {
	if dto.Channels == nil {
		return nil
	}
	if dto.UserID != 0 || dto.Bumps != nil {
		return errCounterPartition
	}
	if dto.BatchID == "" || len(dto.Channels) < 2 {
		return errCounterPartition
	}
	if len(dto.Channels) > CounterChunkSize {
		return errCounterPartition
	}
	return dto.validateChannels(subject)
}

func (dto CounterBumpedDTO) validateChannels(subject string) error {
	seen := make(map[uint64]struct{}, len(dto.Channels))
	total := 0
	for _, channel := range dto.Channels {
		total += len(channel.Bumps)
		if total > CounterChunkSize || !channel.Partitionable() {
			return errCounterPartition
		}
		if _, ok := seen[channel.UserID]; ok || CounterSubject(channel.UserID) != subject {
			return errCounterPartition
		}
		seen[channel.UserID] = struct{}{}
	}
	return nil
}

func (dto CounterBumpedDTO) Owners() []CounterChannel {
	if dto.Channels != nil {
		return dto.Channels
	}
	return []CounterChannel{{UserID: dto.UserID, Bumps: dto.Bumps}}
}
