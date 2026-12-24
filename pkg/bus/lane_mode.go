// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"strings"

	"ItsBagelBot/pkg/bus/subject"
	"ItsBagelBot/pkg/env"
)

func isHotIngressLane(stream, lane string) bool {
	switch stream {
	case TwitchIngressStream.Name, TwitchIngressPremiumStream.Name, TwitchIngressStandardStream.Name:
		return lane == subject.IngressPremium || lane == subject.IngressStandard
	default:
		return false
	}
}

func IsCanaryLane(stream, lane string) bool {
	if env.Get("NATS_CONSUME_CANARY", "off") != "on" {
		return false
	}
	return stream == TwitchIngressRetryStream.Name &&
		strings.HasPrefix(lane, subject.IngressRetryPrefix+"canary.")
}

// Enable only with TWITCH_INGRESS_RETRY provisioned and subscribed, or failed events expire.
func FlowConsumeEnabled() bool {
	return env.Get("NATS_CONSUME_FLOW", "off") == "on"
}

type laneConsumeMode string

const (
	laneModeFlow     laneConsumeMode = "flow"
	laneModePull     laneConsumeMode = "pull"
	laneModePush     laneConsumeMode = "push"
	laneModeExplicit laneConsumeMode = "explicit"
)

func hotLaneMode() laneConsumeMode {
	if env.Get("NATS_HOT_LANE_MODE", string(laneModePull)) == string(laneModePush) {
		return laneModePush
	}
	return laneModePull
}

func HotLaneConsumerName(group, subject string) string {
	if hotLaneMode() == laneModePush {
		return pushConsumerName(group, subject)
	}
	return pullConsumerName(group, subject)
}

func consumeMode() laneConsumeMode {
	if !FlowConsumeEnabled() {
		return laneModeExplicit
	}
	switch laneConsumeMode(env.Get("NATS_CONSUME_MODE", string(laneModePull))) {
	case laneModeFlow:
		return laneModeFlow
	case laneModeExplicit:
		return laneModeExplicit
	default:
		return laneModePull
	}
}
