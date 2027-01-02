// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"testing"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/projection"

	"github.com/stretchr/testify/require"
)

type chatPlanReader struct {
	fakeReader
	snapshot *projection.ModuleSnapshot
	requests [][2]bool
}

func (r *chatPlanReader) LoadChannelSnapshot(_ context.Context, _ uint64, modules, user bool) (*projection.ModuleSnapshot, projection.User, error) {
	r.requests = append(r.requests, [2]bool{modules, user})
	return r.snapshot, projection.User{}, nil
}

func (r *chatPlanReader) replace(revision int, enabled bool, config string) {
	r.snapshot = &projection.ModuleSnapshot{Views: map[string]projection.ModuleView{
		"planned": {Name: "planned", Revision: revision, IsEnabled: enabled, Configs: []byte(config)},
	}}
}

func TestChatPlanFollowsSnapshotAndChecksLanePerMessage(t *testing.T) {
	reader := &chatPlanReader{}
	var configs []string
	m := module.NewModule("planned", module.KindOptIn).Beta()
	m.On(eventsub.ChatMessage, func(_ context.Context, c *module.Context, _ module.Emit) error {
		configs = append(configs, string(c.Config))
		return nil
	})
	p := newPipelineWith(&fakePublisher{}, reader, m.Build())
	t.Cleanup(p.Close)
	reader.replace(1, true, `{"x":1}`)
	require.NoError(t, p.Process(chatMsg(t, "standard", "hello")))
	require.NoError(t, p.Process(chatMsg(t, "premium", "hello")))
	reader.replace(2, false, "{}")
	require.NoError(t, p.Process(chatMsg(t, "premium", "hello")))
	reader.replace(3, true, `{"x":2}`)
	require.NoError(t, p.Process(chatMsg(t, "premium", "hello")))
	require.Equal(t, []string{`{"x":1}`, `{"x":2}`}, configs)
	for _, request := range reader.requests {
		require.Equal(t, [2]bool{true, false}, request)
	}
}

func TestChatPlanKeepsHandlersLocalToRegistry(t *testing.T) {
	reader := &chatPlanReader{}
	reader.replace(1, true, "{}")
	var handled []int
	for i := range 2 {
		m := module.NewModule("planned", module.KindOptIn)
		m.On(eventsub.ChatMessage, func(context.Context, *module.Context, module.Emit) error {
			handled = append(handled, i)
			return nil
		})
		p := newPipelineWith(&fakePublisher{}, reader, m.Build())
		t.Cleanup(p.Close)
		require.NoError(t, p.Process(chatMsg(t, "standard", "hello")))
	}
	require.Equal(t, []int{0, 1}, handled)
}

func TestChatPlanInvalidatesDisabledTriggers(t *testing.T) {
	reader := &chatPlanReader{}
	runs := 0
	m := module.NewModule("planned", module.KindDefault)
	m.Command("ping").Run(func(context.Context, *module.Context, string, module.Emit) error {
		runs++
		return nil
	})
	p := newPipelineWith(&fakePublisher{}, reader, m.Build())
	t.Cleanup(p.Close)
	reader.replace(1, true, `{"disabledTriggers":"other, !PiNg "}`)
	require.NoError(t, p.Process(commandMsg(t, "disabled", "!ping")))
	require.Zero(t, runs)
	reader.replace(2, true, "{}")
	require.NoError(t, p.Process(commandMsg(t, "enabled", "!PING")))
	require.Equal(t, 1, runs)
}

func TestChatAutomationIndexSharedOnlyWithinMessage(t *testing.T) {
	rig := newPremiumRig(t, betaAutoModule, true, projection.Command{})
	t.Cleanup(rig.p.Close)
	require.NoError(t, rig.p.Process(cohortMsg(t, 3, "!skip", map[string]any{"lane": "premium"})))
	require.Zero(t, rig.src.loads.Load())
	for i, text := range []string{"!unknown", "ordinary chat"} {
		require.NoError(t, rig.p.Process(chatMsg(t, "premium", text)))
		require.Equal(t, int64(i+1), rig.src.loads.Load())
	}
}
