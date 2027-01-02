// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation_test

import (
	"testing"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
)

func TestCommandNamesCompareAsStored(t *testing.T) {
	def := automation.Definition{Trigger: automation.Trigger{
		Type:   automation.TriggerCommand,
		Params: codec.RawMessage(`{"name":"! Foo","aliases":["!!bar"]}`),
	}}
	assert.Equal(t, []string{"foo", "!bar"}, automation.TriggerCommandNames(def))
}
