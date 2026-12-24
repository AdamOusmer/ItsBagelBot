// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import "slices"

func cloneEach[T any](items []T, clone func(T) T) []T {
	out := slices.Clone(items)
	for i := range out {
		out[i] = clone(out[i])
	}
	return out
}

func (d ModuleDef) clone() ModuleDef {
	d.Replies = cloneEach(d.Replies, Reply.clone)
	d.Commands = cloneEach(d.Commands, CommandInfo.clone)
	d.Settings = cloneEach(d.Settings, Field.clone)
	d.DelegateSections = slices.Clone(d.DelegateSections)
	return d
}

func (r Reply) clone() Reply {
	r.Tokens = slices.Clone(r.Tokens)
	return r
}

func (c CommandInfo) clone() CommandInfo {
	c.Aliases = slices.Clone(c.Aliases)
	return c
}

func (f Field) clone() Field {
	f.Options = slices.Clone(f.Options)
	return f
}

func (b BuiltinCommand) clone() BuiltinCommand {
	b.Usage = slices.Clone(b.Usage)
	b.Tokens = slices.Clone(b.Tokens)
	b.Aliases = slices.Clone(b.Aliases)
	return b
}

func (m RuntimeModule) clone() RuntimeModule {
	m.Commands = cloneEach(m.Commands, RuntimeCommand.clone)
	return m
}

func (c RuntimeCommand) clone() RuntimeCommand {
	c.Aliases = slices.Clone(c.Aliases)
	return c
}
