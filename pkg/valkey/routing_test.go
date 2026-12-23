// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"testing"

	"github.com/stretchr/testify/assert"
	valkey_go "github.com/valkey-io/valkey-go"
)

type routedPair struct {
	primary *recordingValkeyClient
	local   *recordingValkeyClient
	routed  *Client
}

func newRoutedPair() routedPair {
	pair := routedPair{primary: &recordingValkeyClient{}, local: &recordingValkeyClient{}}
	pair.routed = &Client{Client: pair.primary, local: pair.local}
	return pair
}

func (p routedPair) observed() []string {
	var calls []string
	for target, recorded := range map[string]*recordingValkeyClient{"primary": p.primary, "local": p.local} {
		for range recorded.commands {
			calls = append(calls, target)
		}
		for _, batch := range recorded.batches {
			for range batch {
				calls = append(calls, target)
			}
		}
	}
	return calls
}

func readCommand() valkey_go.Completed {
	return (valkey_go.Builder{}).Arbitrary("GET", "key").ReadOnly()
}

func TestViewsRouteReads(t *testing.T) {
	bare := func(c valkey_go.Client) valkey_go.Client { return c }
	routed := func(p routedPair) valkey_go.Client { return p.routed }
	foreign := func(p routedPair) valkey_go.Client { return p.primary }
	read := func(c valkey_go.Client) { c.Do(t.Context(), readCommand()) }
	write := func(c valkey_go.Client) { c.Do(t.Context(), valkey_go.Completed{}) }
	batch := func(c valkey_go.Client) { c.DoMulti(t.Context(), valkey_go.Completed{}, valkey_go.Completed{}) }

	for _, tc := range []struct {
		name string
		base func(routedPair) valkey_go.Client
		view func(valkey_go.Client) valkey_go.Client
		act  func(valkey_go.Client)
		want []string
	}{
		{"a bare client reads from the node-local pool", routed, bare, read, []string{"local"}},
		{"a bare client writes to the primary", routed, bare, write, []string{"primary"}},
		{"a primary view reads from the primary", routed, Primary, read, []string{"primary"}},
		{"a primary view writes batches to the primary", routed, Primary, batch, []string{"primary", "primary"}},
		{"a primary view over a foreign client passes through", foreign, Primary, read, []string{"primary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pair := newRoutedPair()

			tc.act(tc.view(tc.base(pair)))

			assert.Equal(t, tc.want, pair.observed())
		})
	}
}

func TestClosingAViewLeavesItsSourceOpen(t *testing.T) {
	source := &recordingValkeyClient{}

	Primary(Primary(source)).Close()

	assert.Zero(t, source.closes.Load(), "a borrowed view must not close its source")
}

func TestIsPrimaryReportsTheReadRouteOfAView(t *testing.T) {
	client := &recordingValkeyClient{}

	for _, tc := range []struct {
		name string
		view valkey_go.Client
		want bool
	}{
		{"a bare client reads wherever its own policy sends it", client, false},
		{"a primary view is primary", Primary(client), true},
		{"wrapping a primary view keeps it primary", Primary(Primary(client)), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsPrimary(tc.view))
		})
	}
}
