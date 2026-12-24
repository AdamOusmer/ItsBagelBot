// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fabric_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/swr"
)

func loaded(f *fabric.Fabric, key string) bool {
	var calls atomic.Int32
	_, _ = fabric.ReadKey(context.Background(), f, key, fabric.PolicyEntity, func(context.Context) (string, error) {
		calls.Add(1)
		return "v", nil
	})
	return calls.Load() == 1
}

func seeded(keys ...string) *fabric.Fabric {
	f := fabric.New(100, "cache.invalidate", nil, fabric.DashboardScopes())
	for _, key := range keys {
		f.Cache.Set(key, "v", swr.Policy(fabric.PolicyEntity))
	}
	return f
}

func TestApplyDropsTheScopeKeys(t *testing.T) {
	cases := []struct {
		name string
		msg  bus.InvalidationMessage
		gone []string
		kept []string
	}{
		{"status", bus.InvalidationMessage{Scope: "status", BroadcasterID: "1"}, []string{"state:1", "tier:1", "ban:1"}, []string{"state:2", "commands:1"}},
		{"grant", bus.InvalidationMessage{Scope: "grant", BroadcasterID: "1"}, []string{"grant:1", "state:1"}, []string{"tier:1"}},
		{"modules", bus.InvalidationMessage{Scope: "modules", BroadcasterID: "1"}, []string{"modules:1", "govee-devices:1", "govee-scenes:1", "hue-devices:1", "hue-scenes:1"}, []string{"commands:1"}},
		{"delegation", bus.InvalidationMessage{Scope: "delegation", BroadcasterID: "1"}, []string{"delegations:1:given", "delegation-token:abc"}, []string{"delegations:2"}},
		{"page toggle", bus.InvalidationMessage{Scope: "commands_page", BroadcasterID: "1"}, []string{"state:1"}, []string{"commands:1"}},
		{"unknown scope falls back to the whole user", bus.InvalidationMessage{Scope: "zzz", BroadcasterID: "1"}, []string{"state:1", "commands:1", "ban:1"}, []string{"state:2"}},
		{"star id drops the family", bus.InvalidationMessage{Scope: "status", BroadcasterID: "*"}, []string{"state:1", "state:2", "tier:3"}, []string{"commands:1"}},
		{"no-op scope", bus.InvalidationMessage{Scope: "loyalty", BroadcasterID: "1"}, nil, []string{"state:1"}},
		{"rename drops logins", bus.InvalidationMessage{Scope: "rename", BroadcasterID: "1", Keys: []string{"Old_Name", "bad name!"}}, []string{"state:1", "login:old_name"}, []string{"login:bad name!"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := seeded(append(append([]string{}, c.gone...), c.kept...)...)
			f.Apply(c.msg)
			if survived := slices.DeleteFunc(slices.Clone(c.gone), func(key string) bool { return loaded(f, key) }); len(survived) > 0 {
				t.Errorf("%v survived", survived)
			}
			if dropped := slices.DeleteFunc(slices.Clone(c.kept), func(key string) bool { return !loaded(f, key) }); len(dropped) > 0 {
				t.Errorf("%v was dropped", dropped)
			}
		})
	}
}

func TestApplyRunsRenameAndFreezeHooks(t *testing.T) {
	f := seeded()
	var renamed []string
	var frozen []string
	f.OnRename(func(id string, logins []string) { renamed = append(renamed, id+":"+logins[0]) })
	f.OnLoyaltyFreeze(func(id string) { frozen = append(frozen, id) })

	f.Apply(bus.InvalidationMessage{Scope: "rename", BroadcasterID: "1", Keys: []string{"New"}})
	f.Apply(bus.InvalidationMessage{Scope: "loyalty", BroadcasterID: "2", Keys: []string{invalidate.LoyaltyFreezeMarker}})
	f.Apply(bus.InvalidationMessage{Scope: "loyalty", BroadcasterID: "3"})

	if len(renamed) != 1 || renamed[0] != "1:new" {
		t.Errorf("rename hook: %v", renamed)
	}
	if len(frozen) != 1 || frozen[0] != "2" {
		t.Errorf("freeze hook: %v", frozen)
	}
}

func TestSilentScopesSkipObservers(t *testing.T) {
	f := seeded()
	var seen []string
	f.OnApplied(func(e fabric.Applied) { seen = append(seen, e.Scope) })
	f.Apply(bus.InvalidationMessage{Scope: "live", BroadcasterID: "1"})
	f.Apply(bus.InvalidationMessage{Scope: "fetches", BroadcasterID: "1"})
	f.Apply(bus.InvalidationMessage{Scope: "commands", BroadcasterID: "1"})
	if len(seen) != 1 || seen[0] != "commands" {
		t.Errorf("observers saw %v", seen)
	}
}

func TestKeyLimits(t *testing.T) {
	f := seeded()
	var keys []string
	f.OnApplied(func(e fabric.Applied) { keys = e.Keys })
	many := make([]string, 0, 12)
	for range 12 {
		many = append(many, "k")
	}
	many[3] = ""
	many[4] = string(make([]byte, 65))
	f.Apply(bus.InvalidationMessage{Scope: "commands", BroadcasterID: "1", Keys: many})
	if len(keys) != 8 {
		t.Errorf("kept %d keys, want 8 (empty and over-long dropped, capped at 8)", len(keys))
	}
}

func TestPublishedInvalidationReachesEachLocalCache(t *testing.T) {
	conn := bustest.NATS(t)
	const prefix = "cache.invalidate"
	replicas := make([]*fabric.Fabric, 2)
	applied := make(chan *fabric.Fabric, len(replicas))
	for index := range replicas {
		replica := fabric.New(4, prefix, rpc.NewClient(conn), fabric.DashboardScopes())
		replica.Cache.Set("state:1", "v", fabric.PolicyEntity)
		replica.Cache.Set("state:10", "v", fabric.PolicyEntity)
		replica.OnApplied(func(fabric.Applied) { applied <- replica })
		if err := replica.Start(); err != nil {
			t.Fatal(err)
		}
		replicas[index] = replica
	}
	replicas[0].Invalidate("state:1")
	if loaded(replicas[1], "state:1") {
		t.Fatal("local invalidation escaped the process cache")
	}
	replicas[0].Broadcast(t.Context(), "status", "1")
	for range replicas {
		requireUserInvalidation(t, applied)
	}
}

func requireUserInvalidation(t *testing.T, applied <-chan *fabric.Fabric) {
	t.Helper()
	select {
	case replica := <-applied:
		if !loaded(replica, "state:1") || loaded(replica, "state:10") {
			t.Fatal("published invalidation did not isolate the requested user")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("missing invalidation")
	}
}

func TestStartDoesNotMaskSubscriptionFailure(t *testing.T) {
	conn := bustest.NATS(t)
	f := fabric.New(4, "cache.invalidate", rpc.NewClient(conn), fabric.DashboardScopes())
	conn.Close()
	for range 2 {
		if err := f.Start(); err == nil {
			t.Fatal("a closed connection reported a running cache subscription")
		}
	}
}

func TestWatchScopesCoalescesAfterEviction(t *testing.T) {
	f := fabric.New(64, "", nil, fabric.Scopes{
		invalidate.ScopeLive:   func(string, []string) []string { return nil },
		invalidate.ScopeStatus: func(string, []string) []string { return []string{"users:"} },
	})
	changes, stop := f.WatchScopes(fabric.WatchSet{invalidate.ScopeLive, invalidate.ScopeStatus})
	other, done := f.WatchScopes(fabric.WatchSet{invalidate.ScopeLive})
	defer done()
	loaded(f, "users:stats")
	loaded(f, "unrelated:1")
	apply := func(scope string) { f.Apply(bus.InvalidationMessage{Scope: scope, BroadcasterID: "42"}) }
	apply(invalidate.ScopeStatus)
	if len(changes) != 1 || len(other) != 0 {
		t.Fatal("wrong subscriber notified")
	}
	if !loaded(f, "users:stats") || loaded(f, "unrelated:1") {
		t.Fatal("scope isolation or eviction failed")
	}
	apply(invalidate.ScopeLive)
	if len(changes) != 1 || len(other) != 1 {
		t.Fatal("silent scope or coalescing failed")
	}
	stop()
	<-changes
	apply(invalidate.ScopeStatus)
	if len(changes) != 0 {
		t.Fatal("signal after unsubscribe")
	}
}
