// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import "slices"

type nameSet map[string]struct{}

func newNameSet(names []string) nameSet {
	set := make(nameSet, len(names))
	for _, n := range names {
		set[NormalizeName(n)] = struct{}{}
	}
	return set
}

func (s nameSet) has(name string) bool {
	_, hit := s[NormalizeName(name)]
	return hit
}

func (s nameSet) collides(c ManifestCommand) bool {
	return s.has(c.Name) || slices.ContainsFunc(c.Aliases, s.has)
}

func FindCollisions(existingNames []string, m *Manifest) []CollisionRef {
	out := []CollisionRef{}
	if m == nil || len(existingNames) == 0 {
		return out
	}
	existing := newNameSet(existingNames)
	out = append(out, existing.commandCollisions(m.Commands)...)
	return append(out, existing.fetchCollisions(m.Fetches)...)
}

func (s nameSet) commandCollisions(commands []ManifestCommand) []CollisionRef {
	var out []CollisionRef
	for _, c := range commands {
		if s.collides(c) {
			out = append(out, collisionRef("command", c.Name))
		}
	}
	return out
}

func (s nameSet) fetchCollisions(fetches []ManifestFetch) []CollisionRef {
	var out []CollisionRef
	for _, f := range fetches {
		if s.has(f.Name) {
			out = append(out, collisionRef("fetch", f.Name))
		}
	}
	return out
}

func collisionRef(kind, name string) CollisionRef {
	return CollisionRef{Kind: kind, Name: NormalizeName(name)}
}
