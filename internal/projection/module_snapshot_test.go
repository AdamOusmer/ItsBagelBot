// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotPlanLifetime(t *testing.T) {
	f := newFakeValkey(t)
	seedChannel(f)
	c, evict := invalidatedClient(t, NewStore(f.Client()))
	snapshot, _, err := c.LoadChannelSnapshot(t.Context(), 81, true, false)
	require.NoError(t, err)
	var builds atomic.Int32
	type plan struct{ revision int }
	derive := func(views map[string]ModuleView) *plan {
		builds.Add(1)
		return &plan{views["timers"].Revision}
	}
	var wg sync.WaitGroup
	var results [32]*plan
	for i := range results {
		wg.Go(func() { results[i] = DeriveModules(snapshot, derive) })
	}
	wg.Wait()
	for _, result := range results {
		assert.Same(t, results[0], result)
	}
	require.EqualValues(t, 1, builds.Load())
	f.seed("settings:81", fakeField{"module:timers:revision", "8"})
	evict("modules", 81)
	require.Eventually(t, func() bool {
		current, _, err := c.LoadChannelSnapshot(t.Context(), 81, true, false)
		return err == nil && DeriveModules(current, derive).revision == 8
	}, 2*time.Second, 5*time.Millisecond)
	assert.Equal(t, 7, DeriveModules(snapshot, derive).revision)
	assert.EqualValues(t, 2, builds.Load())
}

func TestSelectiveChannelReads(t *testing.T) {
	c, reads, _ := channelTestClient(t)
	for _, tc := range []struct {
		modules, user bool
		want          int64
	}{{false, false, 0}, {true, false, 1}, {false, true, 2}, {true, true, 2}} {
		snapshot, user, err := c.LoadChannelSnapshot(t.Context(), 81, tc.modules, tc.user)
		require.NoError(t, err)
		assert.Equal(t, [2]bool{tc.modules, tc.user}, [2]bool{snapshot != nil, user.Premium()})
		assert.Equal(t, tc.want, reads.reads.Load())
	}
}

func TestFilteredSnapshotWireResponse(t *testing.T) {
	client := valkeytest.Spawn(t)
	cmd := pkg_valkey.HSetCmd(client, "settings:81",
		pkg_valkey.HashFieldValue{Field: "locale", Value: "fr"},
		pkg_valkey.HashFieldValue{Field: "status", Value: "premium"},
		pkg_valkey.HashFieldValue{Field: "command:hello", Value: "private"},
		pkg_valkey.HashFieldValue{Field: modulesMarkerField, Value: "1"},
		pkg_valkey.HashFieldValue{Field: "module:timers:revision", Value: "7"},
	)
	require.NoError(t, client.Do(t.Context(), cmd).Error())
	fields, err := pkg_valkey.RunHashSnapshotRead(t.Context(), client, "settings:81", "locale").AsStrMap()
	require.NoError(t, err)
	require.Equal(t, map[string]string{"locale": "fr", modulesMarkerField: "1", "module:timers:revision": "7"}, fields)
}
