// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package directory_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/public/directory"
)

var english = directory.Locale{Code: "en", T: func(key string) string { return key }}

func module(name string, configs string) projection.ModuleView {
	return projection.ModuleView{Name: name, IsEnabled: true, Configs: json.RawMessage(configs)}
}

type shown struct {
	Label   string
	Aliases []string
}

func commandsOf(rows []projection.ModuleView, id string) []shown {
	for _, entry := range directory.Modules(rows, english) {
		if entry.ID != id {
			continue
		}
		out := make([]shown, len(entry.Commands))
		for i, command := range entry.Commands {
			out[i] = shown{command.Label, command.Aliases}
		}
		return out
	}
	return nil
}

type listing struct {
	Commands []directory.Command
	Modules  []directory.Module
}

func numberedCommands(count int) []projection.CommandView {
	rows := make([]projection.CommandView, count)
	for i := range rows {
		rows[i] = projection.CommandView{Name: fmt.Sprintf("shout%03d", i), Response: "Hi", IsActive: true}
	}
	return rows
}

func enabledModules() []projection.ModuleView {
	rows := []projection.ModuleView{}
	for _, def := range catalog.Modules() {
		rows = append(rows, module(def.ID, `{}`))
	}
	return rows
}

func TestSimultaneousVisitorsSeeTheSameOrder(t *testing.T) {
	ordered, modules := numberedCommands(400), enabledModules()
	reversed := slices.Clone(ordered)
	slices.Reverse(reversed)
	want := listing{directory.Commands(ordered, english), directory.Modules(modules, english)}
	seen := make([]listing, 16)
	var visits sync.WaitGroup
	for i := range seen {
		visits.Go(func() {
			seen[i] = listing{directory.Commands(reversed, english), directory.Modules(modules, english)}
		})
	}
	visits.Wait()
	for i, got := range seen {
		if !reflect.DeepEqual(got, want) {
			t.Errorf("visitor %d saw a different order", i)
		}
	}
}

func TestCommandsKeepMaxInt64UsesAndSkipBuiltins(t *testing.T) {
	rows := []projection.CommandView{
		{Name: "hello", Response: "Hello", IsActive: true, Uses: 9223372036854775807, Perm: "sub", Cooldown: 5, UserCooldown: 60},
		{Name: "accountage", Response: "x", IsActive: true},
		{Name: "off", Response: "x", IsActive: false},
	}
	got := directory.Commands(rows, english)
	want := []directory.Command{{
		Trigger: "!hello", Aliases: []string{}, Response: "Hello", Perm: "Subscribers",
		Cooldown: 5, UserCooldown: 60, Uses: "9,223,372,036,854,775,807",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDisabledTriggers(t *testing.T) {
	tests := []struct {
		name, id, disabled string
		want               []shown
	}{
		{"one alias dropped", "quotes", "quotes", []shown{
			{"!quote", nil}, {"!quote <number>", nil}, {"!quote <word>", nil}, {"!addquote <text>", []string{"!quoteadd"}},
			{"!quote edit <number> <text>", nil}, {"!quote remove <number>", nil},
		}},
		{"primary promotes the first alias", "quotes", "addquote", []shown{
			{"!quote", []string{"!quotes"}}, {"!quote <number>", nil}, {"!quote <word>", nil}, {"!quoteadd <text>", nil},
			{"!quote edit <number> <text>", nil}, {"!quote remove <number>", nil},
		}},
		{"all triggers hide the command and its subcommands", "quotes", "quote,quotes", []shown{{"!addquote <text>", []string{"!quoteadd"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := commandsOf([]projection.ModuleView{module(tt.id, `{"disabledTriggers":"`+tt.disabled+`"}`)}, tt.id)
			same := func(a, b shown) bool { return a.Label == b.Label && slices.Equal(a.Aliases, b.Aliases) }
			if !slices.EqualFunc(got, tt.want, same) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestEachTriggerListedOnce(t *testing.T) {
	for _, id := range []string{"raffle", "queue"} {
		seen := map[string]int{}
		for _, row := range commandsOf([]projection.ModuleView{module(id, `{}`)}, id) {
			seen[row.Label]++
		}
		for label, count := range seen {
			if count != 1 {
				t.Errorf("%s lists %q %d times", id, label, count)
			}
		}
	}
}

func TestBuiltinCarriesSavedLevel(t *testing.T) {
	var found directory.ModuleCommand
	for _, entry := range directory.Modules([]projection.ModuleView{module("accountage", `{"permission":"sub"}`)}, english) {
		if entry.ID == "accountage" {
			found = entry.Commands[0]
		}
	}
	if found.Label != "!accountage" || found.Perm != "Subscribers" {
		t.Fatalf("got %+v", found)
	}
}

func TestUsesFollowICUMinimumGrouping(t *testing.T) {
	cases := []struct {
		locale string
		uses   int64
		want   string
	}{
		{"es", 1234, "1234"}, {"es", 9999, "9999"}, {"es", 12345, "12.345"},
		{"en", 1234, "1,234"}, {"de", 1234, "1.234"},
	}
	for _, c := range cases {
		locale := directory.Locale{Code: c.locale, T: english.T}
		rows := []projection.CommandView{{Name: "hello", Response: "Hi", IsActive: true, Uses: c.uses}}
		if got := directory.Commands(rows, locale)[0].Uses; got != c.want {
			t.Errorf("%s %d = %q, want %q", c.locale, c.uses, got, c.want)
		}
	}
}
