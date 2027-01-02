// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"ItsBagelBot/app/twitch/sesame/confcache"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
)

type chatFlags struct {
	gated   bool
	offline bool
}

func (f chatFlags) active() bool { return f.gated || f.offline }

type timerChatConfig struct {
	flags chatFlags
	valid bool
}

var timerChatConfigs = confcache.New[timerChatConfig]()

func projectedChatFlags(views map[string]projection.ModuleView) timerChatConfig {
	if views == nil || views[catalog.ModAutomations].IsEnabled {
		return timerChatConfig{}
	}
	view := views[catalog.ModTimers]
	if !view.IsEnabled || len(view.Configs) == 0 {
		return timerChatConfig{valid: true}
	}
	return timerChatConfigs.Get(view.Configs, parseTimerChatFlags)
}

func parseTimerChatFlags(raw []byte) timerChatConfig {
	var cfg timersConfig
	if codec.Unmarshal(raw, &cfg) != nil {
		return timerChatConfig{}
	}
	return timerChatConfig{flags: flagsOf(cfg.Timers), valid: true}
}
