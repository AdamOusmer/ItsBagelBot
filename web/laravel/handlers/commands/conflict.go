// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

type conflictCode string

const (
	conflictBuiltin   conflictCode = "builtin_name"
	conflictNameTaken conflictCode = "name_taken"
	conflictAlias     conflictCode = "alias_taken"
)

type saveConflict struct {
	Code conflictCode
	Name string
}

type saveIntent struct {
	name         string
	aliases      []string
	isEdit       bool
	originalName string
}

func claimedNames(existing []contract.CommandView, ownName string, recipes map[string]bool) map[string]bool {
	claimed := map[string]bool{}
	for name := range recipes {
		claimed[name] = true
	}
	for _, c := range existing {
		if c.Name == ownName {
			continue
		}
		claimed[c.Name] = true
		for _, a := range c.Aliases {
			claimed[a] = true
		}
	}
	return claimed
}

func ownAliases(existing []contract.CommandView, ownName string) []string {
	if i := slices.IndexFunc(existing, func(c contract.CommandView) bool { return c.Name == ownName }); i >= 0 {
		return existing[i].Aliases
	}
	return nil
}

func (i saveIntent) ownName() string {
	switch {
	case !i.isEdit:
		return ""
	case i.originalName != "":
		return i.originalName
	}
	return i.name
}

func aliasClash(aliases, kept []string, claimed map[string]bool) string {
	for _, a := range aliases {
		if !slices.Contains(kept, a) && takenAlias(a, claimed) {
			return a
		}
	}
	return ""
}

func takenAlias(alias string, claimed map[string]bool) bool {
	return claimed[alias] || catalog.IsBuiltinName(alias)
}

func conflictFor(intent saveIntent, existing []contract.CommandView, recipes map[string]bool) *saveConflict {
	if catalog.IsBuiltinName(intent.name) {
		return &saveConflict{Code: conflictBuiltin, Name: intent.name}
	}
	own := intent.ownName()
	claimed := claimedNames(existing, own, recipes)
	takesNewName := !intent.isEdit || own != intent.name
	if takesNewName && claimed[intent.name] {
		return &saveConflict{Code: conflictNameTaken, Name: intent.name}
	}
	if clash := aliasClash(intent.aliases, ownAliases(existing, own), claimed); clash != "" {
		return &saveConflict{Code: conflictAlias, Name: clash}
	}
	return nil
}

func (c conflictCode) field() string {
	if c == conflictAlias {
		return "aliases"
	}
	return "name"
}
