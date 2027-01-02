// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package module

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"ItsBagelBot/pkg/catalog"
)

type Builder struct {
	protectReplay bool
	name          string
	kind          Kind
	beta          bool
	alpha         bool
	trial         bool
	events        map[string]EventHandler
	cmds          []*Command
	spec          *catalog.RuntimeModule
}

func NewModule(name string, kind Kind) *Builder {
	return &Builder{name: name, kind: kind}
}

var catalogKinds = map[catalog.RuntimeKind]Kind{
	catalog.RuntimeCore:    KindCore,
	catalog.RuntimeDefault: KindDefault,
	catalog.RuntimeOptIn:   KindOptIn,
}

func FromCatalog(key string) *Builder {
	spec, ok := catalog.RuntimeModuleByKey(key)
	if !ok {
		panic("sesame/module: no catalog module " + key)
	}
	kind, ok := catalogKinds[spec.Kind]
	if !ok {
		panic("sesame/module: unknown catalog kind " + string(spec.Kind))
	}
	return &Builder{
		name:          spec.Name,
		kind:          kind,
		beta:          spec.Beta,
		alpha:         spec.Alpha,
		trial:         spec.Trial,
		protectReplay: spec.ProtectReplay,
		spec:          &spec,
	}
}

func (b *Builder) Beta() *Builder {
	b.beta = true
	return b
}

func (b *Builder) Alpha() *Builder {
	b.alpha = true
	return b
}

func (b *Builder) Trial() *Builder {
	b.trial = true
	return b
}

func (b *Builder) ProtectReplay() *Builder {
	b.protectReplay = true
	return b
}

func (b *Builder) On(eventType string, fn EventHandler) *Builder {
	if b.events == nil {
		b.events = make(map[string]EventHandler)
	}
	b.events[eventType] = fn
	return b
}

func (b *Builder) Command(name string) *CmdBuilder {
	c := &Command{Name: strings.ToLower(name), Perm: RoleEveryone}
	if b.spec != nil {
		c = b.specCommand(c.Name)
	}
	b.cmds = append(b.cmds, c)
	return &CmdBuilder{b: b, cmd: c}
}

func (b *Builder) specCommand(name string) *Command {
	spec, ok := b.spec.Command(name)
	if !ok {
		panic("sesame/module: catalog module " + b.spec.Key + " has no command " + name)
	}
	required, _ := ParsePerm(string(spec.Perm))
	return &Command{
		Name:          spec.Name,
		Aliases:       slices.Clone(spec.Aliases),
		Perm:          required,
		Cooldown:      spec.Cooldown,
		UserCooldown:  spec.UserCooldown,
		LiveOnly:      spec.LiveOnly,
		NumericSuffix: spec.NumericSuffix,
		Yield:         spec.Yield,
		TrialReadOnly: spec.TrialReadOnly,
	}
}

func (b *Builder) Build() Module {
	if err := b.Validate(); err != nil {
		panic("sesame/module: " + err.Error())
	}

	cmds := make([]Command, len(b.cmds))
	for i, c := range b.cmds {
		cmds[i] = *c
	}

	var events map[string]EventHandler
	if len(b.events) > 0 {
		events = make(map[string]EventHandler, len(b.events))
		for k, v := range b.events {
			events[k] = v
		}
	}

	return Module{
		ProtectReplay: b.protectReplay,
		Name:          b.name,
		Kind:          b.kind,
		Beta:          b.beta,
		Alpha:         b.alpha,
		Trial:         b.trial,
		Events:        events,
		Commands:      cmds,
	}
}

func (b *Builder) Validate() error {
	if err := b.validateKindName(); err != nil {
		return err
	}
	if err := b.validateTrial(); err != nil {
		return err
	}
	if err := b.validateSpecCovered(); err != nil {
		return err
	}
	return b.validateCommands()
}

func (b *Builder) validateSpecCovered() error {
	if b.spec == nil {
		return nil
	}
	for _, spec := range b.spec.Commands {
		if !slices.ContainsFunc(b.cmds, func(c *Command) bool { return c.Name == spec.Name }) {
			return fmt.Errorf("catalog command %q of module %q has no handler", spec.Name, b.spec.Key)
		}
	}
	return nil
}

func (b *Builder) validateTrial() error {
	if !b.trial {
		return nil
	}
	if b.kind != KindCore {
		return fmt.Errorf("trial module %q must be core: nothing but the trial origin gates it", b.name)
	}
	if b.beta {
		return fmt.Errorf("trial module %q cannot be beta", b.name)
	}
	return nil
}

func (b *Builder) validateKindName() error {
	switch b.kind {
	case KindCore:
		if b.beta {
			return fmt.Errorf("core module %q cannot be beta: it has no ModuleView to gate", b.name)
		}
	case KindDefault, KindOptIn:
		if b.name == "" {
			return fmt.Errorf("%s module must have a non-empty name", b.kind)
		}
	default:
		return fmt.Errorf("unknown module kind %d", int(b.kind))
	}
	return nil
}

func (b *Builder) validateCommands() error {
	claimed := make(map[string]struct{}, len(b.cmds))
	for _, c := range b.cmds {
		if err := validateCommand(claimed, c); err != nil {
			return err
		}
	}
	return nil
}

func validateCommand(claimed map[string]struct{}, c *Command) error {
	if c.Name == "" {
		return errors.New("command with an empty name")
	}
	if c.Run == nil {
		return fmt.Errorf("command %q has no Run (chain .Run to finish it)", c.Name)
	}
	if err := claim(claimed, c.Name, c); err != nil {
		return err
	}
	for _, a := range c.Aliases {
		if a == "" {
			return fmt.Errorf("command %q has an empty alias", c.Name)
		}
		if err := claim(claimed, a, c); err != nil {
			return err
		}
	}
	return nil
}

func claim(claimed map[string]struct{}, trigger string, c *Command) error {
	if _, dup := claimed[trigger]; dup {
		return fmt.Errorf("duplicate command trigger %q in module (command %q)", trigger, c.Name)
	}
	claimed[trigger] = struct{}{}
	return nil
}

type CmdBuilder struct {
	b   *Builder
	cmd *Command
}

func (c *CmdBuilder) Perm(role Role) *CmdBuilder { c.cmd.Perm = role; return c }

func (c *CmdBuilder) Cooldown(d time.Duration) *CmdBuilder { c.cmd.Cooldown = d; return c }

func (c *CmdBuilder) LiveOnly() *CmdBuilder { c.cmd.LiveOnly = true; return c }

func (c *CmdBuilder) NumericSuffix() *CmdBuilder { c.cmd.NumericSuffix = true; return c }

func (c *CmdBuilder) When(fn ClaimFunc) *CmdBuilder { c.cmd.When = fn; return c }

func (c *CmdBuilder) AllowUser(id string) *CmdBuilder { c.cmd.AllowedUserID = id; return c }

func (c *CmdBuilder) Aliases(a ...string) *CmdBuilder {
	for _, alias := range a {
		c.cmd.Aliases = append(c.cmd.Aliases, strings.ToLower(alias))
	}
	return c
}

func (c *CmdBuilder) Run(fn RunFunc) { c.cmd.Run = fn }
