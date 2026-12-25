// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"strings"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"

	"github.com/stretchr/testify/assert"
)

func TestCompareOrdered(t *testing.T) {
	cases := []struct {
		op   string
		a, b int
		want bool
	}{
		{"eq", 2, 2, true}, {"ne", 2, 2, false}, {"gt", 3, 2, true}, {"gte", 2, 2, true},
		{"lt", 2, 3, true}, {"lte", 3, 2, false}, {"bogus", 1, 1, false},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, CompareOrdered(tc.op, tc.a, tc.b), "%s %d %d", tc.op, tc.a, tc.b)
	}
}

func TestListPasses(t *testing.T) {
	cases := []struct {
		name        string
		value       string
		allow, deny []string
		want        bool
	}{
		{"open list", "Chess", nil, nil, true},
		{"allowed", "chess", []string{"Chess"}, nil, true},
		{"not allowed", "Music", []string{"Chess"}, nil, false},
		{"denied wins", "Chess", []string{"Chess"}, []string{"chess"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assert.Equal(t, tc.want, ListPasses(tc.value, tc.allow, tc.deny)) })
	}
}

func TestUserPasses(t *testing.T) {
	cases := []struct {
		name string
		cond domain.UsersCondition
		want bool
	}{
		{"empty lists allow everyone", domain.UsersCondition{}, true},
		{"deny by login", domain.UsersCondition{Deny: []string{"ALICE"}}, false},
		{"allow by id", domain.UsersCondition{AllowIDs: []string{"42"}, AllowUserIDs: []uint64{42}}, true},
		{"allow ids exclude others", domain.UsersCondition{AllowIDs: []string{"7"}, AllowUserIDs: []uint64{7}}, false},
		{"allow list excludes others", domain.UsersCondition{Allow: []string{"bob"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assert.Equal(t, tc.want, UserPasses("alice", 42, &tc.cond)) })
	}
}

func TestFiltersPass(t *testing.T) {
	kind, found := domain.LookupEventKind("channel.cheer")
	assert.True(t, found)
	cases := []struct {
		name    string
		filters map[string]string
		event   map[string]string
		want    bool
	}{
		{"no filters", nil, nil, true},
		{"numeric threshold met", map[string]string{"amount": "100"}, map[string]string{"amount": "150"}, true},
		{"numeric threshold missed", map[string]string{"amount": "100"}, map[string]string{"amount": "99"}, false},
		{"unknown field never passes", map[string]string{"nope": "x"}, map[string]string{"nope": "x"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, FiltersPass(kind, tc.filters, tc.event))
		})
	}
}

func TestFilterMissFollowsAuthoredOrder(t *testing.T) {
	def := Definition{Version: 1, Trigger: domain.Trigger{Type: "event",
		Params: codec.RawMessage(`{"kind":"channel.cheer","filters":{"message":"nope","anonymous":"maybe"}}`)}}
	off := false
	prep := PrepareRehearsal(def, Scenario{Message: "hi", Anonymous: &off})
	assert.False(t, prep.Starts)
	assert.Equal(t, "message", prep.Reason.Values["field"])
}

func TestSanitizeVar(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain", "plain"}, {"/timeout x", "timeout x"}, {"  / spaced", "spaced"}, {"a\x00b\x7fc\nd", "abcd"}, {"", ""},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, SanitizeVar(tc.in), tc.in)
	}
}

func TestChainRenderKeepsSlashVerbsForTheOwner(t *testing.T) {
	chain := Chain{Pure{}, AutomationScope{Args: "/pin x", Event: map[string]string{"message": "one\n/pin x"}}}
	cases := []struct{ template, want string }{
		{"/pin {args}", "/pin pin x"},
		{"{event.message}", "one/pin x"},
		{"{repeat:2:/pin x}", "pin x /pin x"},
		{"{choice:/pin x}", "/pin x"},
		{"{if:args=pin x:/pin yes:no}", "/pin yes"},
		{"{arg:missing|/pin x}", "/pin x"},
		{"{arg:missing}/pin x", "/pin x"},
		{"{arg:missing}/{args}", "pin x"},
	}
	for _, tc := range cases {
		toks := tmpl.Lex(tc.template)
		got := chain.Render(nil, toks, chain.Plan(t.Context(), toks, nil))
		assert.Equal(t, tc.want, string(got), tc.template)
	}
}

func TestWords(t *testing.T) {
	words := Words{"one", "two", "three"}
	assert.Equal(t, "two", words.At(2))
	assert.Empty(t, words.At(4))
	assert.Equal(t, "two three", words.From(2))
	assert.Equal(t, "one two", words.Range(1, 2))
	assert.Empty(t, words.Range(5, 6))
}

func TestMessagePositionalTokens(t *testing.T) {
	words := make([]string, 31)
	for i := range words {
		words[i] = fmt.Sprint("w", i+1)
	}
	message := Message{Words: words}
	cases := []struct {
		name, want string
		owned      bool
	}{{"1", "w1", true}, {"30", "w30", true}, {"31", "", false}, {"0", "", false}, {"01", "", false}, {"a", "", false}, {"100", "", false}}
	for _, tc := range cases {
		token := Var{Name: tc.name}
		assert.Equal(t, tc.owned, message.Owns(token), tc.name)
		got, _ := message.Get(token)
		assert.Equal(t, tc.want, got, tc.name)
	}
}

func TestPureUtilTokens(t *testing.T) {
	cases := []struct{ util, payload, want string }{
		{"repeat", "3:ha", "ha ha ha"}, {"repeat", "0:ha", ""}, {"repeat", "21:ha", ""}, {"repeat", "2:", ""}, {"repeat", "x:ha", ""},
		{"repeat", "20:" + strings.Repeat("a", 30), ""},
		{"math", "1+2*3", "7"}, {"math", "(1+2)*3", "9"}, {"math", "10/4", "2"}, {"math", "1/0", ""}, {"math", "2 +", ""},
		{"math", strings.Repeat("1+", 40) + "1", ""},
	}
	for _, tc := range cases {
		got, ok := Pure{}.Get(Var{Name: tc.util, Payload: tc.payload, HasPayload: true})
		assert.True(t, ok, tc.payload)
		assert.Equal(t, tc.want, got, tc.payload)
	}
}
