// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"

	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/monitor"

	"github.com/newrelic/go-agent/v3/newrelic"
)

func (c *Client) LoadChannel(ctx context.Context, id uint64, needModules bool) (map[string]ModuleView, User, error) {
	snapshot, user, err := c.LoadChannelSnapshot(ctx, id, needModules, true)
	return snapshot.views(), user, err
}

type channelScope struct {
	client *Client
	id     uint64
}

func (c *Client) LoadChannelSnapshot(ctx context.Context, id uint64, needModules, needUser bool) (*ModuleSnapshot, User, error) {
	scope := channelScope{client: c, id: id}
	if !needModules && !needUser {
		return nil, User{}, nil
	}
	if !needModules {
		return nil, scope.channelUser(ctx), nil
	}
	if !needUser {
		snapshot, err := c.moduleSnapshot(ctx, id)
		return snapshot, User{}, err
	}
	return scope.loadBoth(ctx)
}

func (s channelScope) loadBoth(ctx context.Context) (*ModuleSnapshot, User, error) {
	user, userCached := s.client.users.Get(s.id)
	mods, modulesCached := s.client.modules.Get(s.id)
	if userCached {
		loadSource(ctx, "projection.user.source", "local")
	}
	if modulesCached {
		loadSource(ctx, "projection.modules.source", "local")
	}
	switch {
	case userCached && modulesCached:
		return mods, user, nil
	case userCached:
		snapshot, err := s.client.moduleSnapshot(ctx, s.id)
		return snapshot, user, err
	case modulesCached:
		return mods, s.userOrStandard(ctx), nil
	default:
		return s.loadColdChannel(ctx)
	}
}

func (s channelScope) channelUser(ctx context.Context) User {
	if user, ok := s.client.users.Get(s.id); ok {
		loadSource(ctx, "projection.user.source", "local")
		return user
	}
	return s.userOrStandard(ctx)
}

func (s channelScope) userOrStandard(ctx context.Context) User {
	user, err := s.client.User(ctx, s.id)
	if err != nil {
		return User{Status: "standard"}
	}
	return user
}

type channelRead struct {
	fields   map[string]string
	loaded   bool
	fallback <-chan moduleAttempt
}

func (s channelScope) loadColdChannel(ctx context.Context) (*ModuleSnapshot, User, error) {
	var user User
	var loadedUser bool
	snapshot, err := s.client.modules.GetOrLoad(ctx, s.id, func(ctx context.Context) (*ModuleSnapshot, error) {
		read := channelRead{}
		user = read.loadUser(ctx, s)
		loadedUser = true
		return read.loadModules(ctx, s)
	})
	if !loadedUser {
		user = s.userOrStandard(ctx)
	}
	return snapshot, user, err
}

func (r *channelRead) loadUser(ctx context.Context, s channelScope) User {
	user, err := s.client.users.GetOrLoad(ctx, s.id, func(ctx context.Context) (User, error) {
		// Restrictions require a primary read even when modules would permit a replica.
		fields, readErr := readModuleSnapshot(ctx, s.client.store.primary, cache.UserKey(settingsKeyPrefix, s.id), runtimeFields[:]...)
		r.loaded = true
		if readErr == nil {
			r.fields = fields
		}
		if u, found, err := userFromSettings(r.fields); err == nil && found {
			loadSource(ctx, "projection.user.source", "valkey")
			return u, nil
		}
		if r.fields[modulesMarkerField] != "1" {
			r.fallback = s.requestMissingModules(ctx)
		}
		return s.client.userRPC(ctx, s.id)
	})
	if err != nil {
		return User{Status: "standard"}
	}
	return user
}

func (s channelScope) requestMissingModules(ctx context.Context) <-chan moduleAttempt {
	done := make(chan moduleAttempt, 1)
	request := monitor.Concurrent(ctx)
	go func() {
		snapshot, err := s.client.modulesRPC(request, s.id)
		done <- moduleAttempt{snapshot: snapshot, failure: err}
	}()
	return done
}

func (r *channelRead) loadModules(ctx context.Context, s channelScope) (*ModuleSnapshot, error) {
	if r.fallback != nil {
		response := <-r.fallback
		return response.snapshot, response.failure
	}
	if !r.loaded {
		return s.client.readModules(ctx, s.id)
	}
	if r.fields[modulesMarkerField] != "1" {
		return s.client.modulesRPC(ctx, s.id)
	}
	loadSource(ctx, "projection.modules.source", "valkey")
	views := parseModules(r.fields)
	return &ModuleSnapshot{Views: views}, nil
}

type loadAttribute string
type loadOrigin string

// Attribute names and values are fixed and low cardinality; IDs and command
// names never enter load-source telemetry.
func loadSource(ctx context.Context, attribute loadAttribute, source loadOrigin) {
	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.AddAttribute(string(attribute), string(source))
	}
}
