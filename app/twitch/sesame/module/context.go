// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package module

import (
	"context"
	"strings"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/lane"
	livekey "ItsBagelBot/internal/domain/live"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

type ModuleName string

type TriggerName string

// Pooled by the engine: modules must not retain it past the call.
type Context struct {
	EffectScope      string
	EffectOrdinal    int
	EffectContext    context.Context
	Failure          error
	Env              lane.Envelope
	Regress          Regress
	Alpha            bool
	BroadcasterID    uint64
	AccountCreatedAt int64
	Log              *zap.Logger

	Locale string
	// LocaleLoaded records even default-language and failed lookups.
	LocaleLoaded bool
	// LocaleLookup is supplied once by the engine. Chat handlers resolve it
	// only when a matched reply requires the broadcaster's language.
	LocaleLookup func(context.Context, uint64) (string, error)

	ModuleLookup          func(name string) bool
	TriggerDisabledLookup func(moduleName ModuleName, trigger TriggerName) bool

	Config codec.RawMessage

	Num string

	Command          string
	CommandState     any
	AutomationIndex  *automation.TriggerIndex
	AutomationLoaded bool
	foldedText       string
	originalText     string
	// Engaged means an admitted command or enabled feature handled real activity.
	// Parsing an unknown command and background stream bookkeeping do not qualify.
	Engaged         bool
	Emitted         int
	CommandAnswered bool

	role    Role
	roleSet bool

	eventVersion int64
}

// EnsureLocale resolves the broadcaster's language at most once per message.
// Trial provenance already establishes the default language without an account
// lookup. A missing lookup (standalone module tests) preserves an explicit Locale.
func (c *Context) EnsureLocale(ctx context.Context) {
	if c.LocaleLoaded {
		return
	}
	c.LocaleLoaded = true
	if c.Env.Origin == "trial" {
		c.Locale = ""
		return
	}
	if c.Locale != "" || c.LocaleLookup == nil {
		return
	}
	if locale, err := c.LocaleLookup(ctx, c.BroadcasterID); err == nil {
		c.Locale = locale
	}
}

func (c *Context) FoldedChat() string {
	if c.Env.Text != c.originalText {
		c.originalText = c.Env.Text
		c.foldedText = strings.ToLower(strings.TrimSpace(c.originalText))
	}
	return c.foldedText
}

func (c *Context) ModuleOn(name string) bool {
	return c.ModuleLookup != nil && c.ModuleLookup(name)
}

func (c *Context) TriggerDisabled(mod ModuleName, trigger TriggerName) bool {
	return c.TriggerDisabledLookup != nil && c.TriggerDisabledLookup(mod, trigger)
}

func (c *Context) Chatter() Role {
	if !c.roleSet {
		c.role = ParseRole(c.Env)
		c.roleSet = true
	}
	return c.role
}

// EventVersion falls back to one clock reading per event, shared by every
// handler, so their versioned live and watch-time writes agree.
func (c *Context) EventVersion() int64 {
	if c.eventVersion == 0 {
		c.eventVersion = c.Env.EventVersion()
	}
	if c.eventVersion == 0 {
		c.eventVersion = livekey.VersionNow()
	}
	return c.eventVersion
}

func (c *Context) Decode(out any) error {
	if len(c.Config) == 0 {
		return nil
	}
	return codec.Unmarshal(c.Config, out)
}

func (c *Context) Reset() {
	c.EffectScope, c.EffectOrdinal, c.EffectContext, c.Failure = "", 0, nil, nil
	c.Env = lane.Envelope{}
	c.Regress = RegressStandard
	c.Alpha = false
	c.BroadcasterID = 0
	c.AccountCreatedAt = 0
	c.Locale = ""
	c.LocaleLoaded = false
	c.LocaleLookup = nil
	c.ModuleLookup = nil
	c.TriggerDisabledLookup = nil
	c.Config = nil
	c.Num = ""
	c.Command = ""
	c.CommandState = nil
	c.AutomationIndex, c.AutomationLoaded = nil, false
	c.foldedText, c.originalText = "", ""
	c.Engaged = false
	c.Emitted = 0
	c.CommandAnswered = false
	c.role = RoleEveryone
	c.roleSet = false
	c.eventVersion = 0
}

func (c *Context) BID() zap.Field { return BIDField(c.BroadcasterID) }

func (c *Context) Palette(namespace Namespace, kv ...string) Palette {
	return KV(kv...).WithLocale(Locale(c.Locale)).WithNamespace(namespace)
}

func BIDField(id uint64) zap.Field { return zap.Uint64("broadcaster_id", id) }
