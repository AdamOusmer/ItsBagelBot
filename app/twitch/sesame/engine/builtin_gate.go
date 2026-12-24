// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/perm"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
)

// The built-ins on the commands page store their access override alongside
// their toggle and reply in the module row. Resolve it before the common gate,
// including for aliases, so a restricted command never claims a cooldown or
// reaches its handler for an unauthorized chatter.
func (p *Pipeline) builtinGate(ctx context.Context, c *module.Context, cmd module.Command) (gateRule, error) {
	rule := gateRule{
		name: cmd.Name, allowedUserID: cmd.AllowedUserID, perm: cmd.Perm,
		liveOnly: cmd.LiveOnly, cooldown: cmd.Cooldown, userCooldown: cmd.UserCooldown,
	}
	if !catalog.IsBuiltinName(cmd.Name) || p.proj == nil {
		return rule, nil
	}
	view, found, err := p.proj.Module(ctx, c.BroadcasterID, cmd.Name)
	if err != nil || !found {
		return rule, err
	}
	if cmd.Name == voiceplan.ChatCommand {
		c.Config = view.Configs
	}
	return rule, parseBuiltinGate(&rule, view.Configs)
}

type builtinOverrides struct {
	Permission   string           `json:"permission"`
	Cooldown     codec.RawMessage `json:"cooldown"`
	UserCooldown codec.RawMessage `json:"userCooldown"`
}

func parseBuiltinGate(rule *gateRule, raw codec.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var config builtinOverrides
	if err := codec.Unmarshal(raw, &config); err != nil {
		return err
	}
	if err := rule.overridePermission(config.Permission); err != nil {
		return err
	}
	if rule.name != voiceplan.ChatCommand {
		return nil
	}
	if err := overrideCooldown(config.Cooldown, &rule.cooldown); err != nil {
		return err
	}
	return overrideCooldown(config.UserCooldown, &rule.userCooldown)
}

func (r *gateRule) overridePermission(permission string) error {
	if permission == "" {
		return nil
	}
	// A corrupt override must not quietly become the Everyone tier.
	if _, known := perm.Parse(permission); !known {
		return fmt.Errorf("invalid built-in permission for %s", r.name)
	}
	r.perm, _ = module.ParsePerm(permission)
	return nil
}

func overrideCooldown(raw codec.RawMessage, window *time.Duration) error {
	if len(raw) == 0 {
		return nil
	}
	var seconds string
	if err := codec.Unmarshal(raw, &seconds); err != nil {
		return err
	}
	value, err := strconv.ParseUint(seconds, 10, 32)
	if err != nil || validate.Cooldown(uint(value)) != nil {
		return validate.ErrCooldownInvalid
	}
	*window = time.Duration(value) * time.Second
	return nil
}
