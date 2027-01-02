// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package trial

const Origin = "trial"

// Shared with app/twitch/ingress/lib/ingress/trials.ex; change both sides together.
const (
	DesiredKey = "trial:desired"
	HistoryKey = "trial:history"

	channelPrefix = "trial:channel:"
)

type BroadcasterID string

func (id BroadcasterID) ChannelKey() string { return channelPrefix + string(id) }

type State string

const (
	StatePending   State = "pending"
	StateReceiving State = "receiving"
	StateFailed    State = "failed"
	StateStopping  State = "stopping"
	StateDisabled  State = "disabled"
	StatePromoted  State = "promoted"
)
