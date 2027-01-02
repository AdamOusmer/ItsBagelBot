// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"strconv"
	"time"

	"ItsBagelBot/app/projector/hydration"
	"ItsBagelBot/internal/domain/invalidate"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	rpcprojection "ItsBagelBot/internal/domain/rpc/projection"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type Dashboard struct {
	nc            *nats.Conn
	store         *projection.Store
	invalidations *bus.Invalidations
	hydrator      *hydration.Hydrator
	log           *zap.Logger
	commandsRead  sectionRead[[]projection.CommandView]
	modulesRead   sectionRead[[]projection.ModuleView]
}

type DashboardConfig struct {
	Store         *projection.Store
	Prefix        string
	CommandsTopic string
	ModulesTopic  string
	Invalidations *bus.Invalidations
	Hydrator      *hydration.Hydrator
}

func SubscribeDashboard(w bus.RPCWiring, cfg DashboardConfig) error {
	nc, store, prefix, commandsTopic, modulesTopic := w.NC, cfg.Store, cfg.Prefix, cfg.CommandsTopic, cfg.ModulesTopic
	invalidations, hydrator, queueGroup, app, log := cfg.Invalidations, cfg.Hydrator, w.Queue, w.App, w.Log
	d := &Dashboard{
		nc:            nc,
		store:         store,
		invalidations: invalidations,
		hydrator:      hydrator,
		log:           log,
	}
	commandsFlight := &sectionFlight[rpcprojection.CommandsReply, struct{}]{
		nc: nc, topic: commandsTopic,
		pick: d.commandFill,
	}
	d.commandsRead = sectionRead[[]projection.CommandView]{
		readFailure: "projector command valkey read failed",
		cached:      store.GetCommandsPrimary,
		fill: func(ctx context.Context, id uint64, req projectorrpc.DashboardRequest) ([]projection.CommandView, string) {
			if _, failure := commandsFlight.load(ctx, id, req); failure != "" {
				return nil, failure
			}
			rows, ready, err := store.GetCommandsPrimary(ctx, id)
			if err != nil {
				return nil, err.Error()
			}
			if !ready {
				return nil, "command projection incomplete"
			}
			return rows, ""
		},
		seed: func([]projection.CommandView) hydration.Seed { return hydration.Seed{} },
	}
	modulesFlight := &sectionFlight[rpcprojection.ModulesReply, []projection.ModuleView]{
		nc:    nc,
		topic: modulesTopic,
		pick:  d.moduleFill,
	}
	d.modulesRead = sectionRead[[]projection.ModuleView]{
		readFailure: "projector module valkey read failed",
		cached:      d.cachedModuleList,
		fill:        modulesFlight.load,
		seed:        hydration.ModulesSeed,
	}

	if err := bus.QueueSubscribeJSON[projectorrpc.DashboardRequest, rpcprojection.CommandsReply](nc, prefix+".commands.get", queueGroup, 2*time.Second, app, log, d.handleCommandsGet); err != nil {
		return err
	}
	if err := bus.QueueSubscribeJSON[projectorrpc.DashboardRequest, rpcprojection.ModulesReply](nc, prefix+".modules.get", queueGroup, 2*time.Second, app, log, d.handleModulesGet); err != nil {
		return err
	}
	return bus.QueueSubscribeJSON[projectorrpc.DashboardRequest, rpcprojection.ModulesReply](nc, prefix+".modules.replace", queueGroup, 2*time.Second, app, log, d.handleModulesReplace)
}

func unreachable(message string) domainrpc.Refusal {
	return domainrpc.Refused(domainrpc.CodeUnavailable, message)
}

type sectionRead[T any] struct {
	readFailure string
	cached      func(ctx context.Context, userID uint64) (T, bool, error)
	fill        func(ctx context.Context, userID uint64, req projectorrpc.DashboardRequest) (T, string)
	seed        func(T) hydration.Seed
}

type sectionFill[T any] struct {
	items T
	err   string
}

type sectionFlight[Rep, T any] struct {
	group singleflight.Group
	nc    *nats.Conn
	topic string
	pick  func(context.Context, uint64, Rep) (T, string)
}

func (f *sectionFlight[Rep, T]) load(ctx context.Context, userID uint64, req projectorrpc.DashboardRequest) (T, string) {
	done := f.group.DoChan(strconv.FormatUint(userID, 10), func() (any, error) {
		fillCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		return f.fetch(fillCtx, userID, req), nil
	})
	select {
	case res := <-done:
		fill := res.Val.(sectionFill[T])
		return fill.items, fill.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err().Error()
	}
}

func (f *sectionFlight[Rep, T]) fetch(ctx context.Context, userID uint64, req projectorrpc.DashboardRequest) sectionFill[T] {
	source, err := bus.RequestJSONTimeout[Rep](ctx, f.nc, f.topic, req, 1500*time.Millisecond)
	if err != nil {
		return sectionFill[T]{err: err.Error()}
	}
	items, failure := f.pick(ctx, userID, source)
	if failure != "" {
		return sectionFill[T]{err: failure}
	}
	return sectionFill[T]{items: items}
}

type sectionResult[T any] struct {
	userID  string
	items   T
	refusal domainrpc.Refusal
}

func readSection[T any](ctx context.Context, d *Dashboard, req projectorrpc.DashboardRequest, s sectionRead[T]) sectionResult[T] {
	log := monitor.TxnLogger(ctx, d.log)
	userID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return sectionResult[T]{refusal: bus.Classify(err)}
	}

	items, projected, err := s.cached(ctx, userID)
	if err == nil && projected {
		d.hydrator.EnsureAsync(ctx, userID, hydration.Seed{})
		return sectionResult[T]{userID: req.UserID, items: items}
	}
	if err != nil && log != nil {
		log.Warn(s.readFailure, zap.String("user_id", req.UserID), zap.Error(err))
	}

	filled, fillErr := s.fill(ctx, userID, req)
	if fillErr != "" {
		d.hydrator.EnsureAsync(ctx, userID, hydration.Seed{})
		return sectionResult[T]{userID: req.UserID, refusal: unreachable(fillErr)}
	}
	d.hydrator.EnsureAsync(ctx, userID, s.seed(filled))
	return sectionResult[T]{userID: req.UserID, items: filled}
}

func (d *Dashboard) handleCommandsGet(ctx context.Context, req projectorrpc.DashboardRequest) rpcprojection.CommandsReply {
	r := readSection(ctx, d, req, d.commandsRead)
	return rpcprojection.CommandsReply{UserID: r.userID, Commands: r.items, Refusal: r.refusal}
}

func (d *Dashboard) handleModulesGet(ctx context.Context, req projectorrpc.DashboardRequest) rpcprojection.ModulesReply {
	r := readSection(ctx, d, req, d.modulesRead)
	return rpcprojection.ModulesReply{UserID: r.userID, Modules: r.items, Refusal: r.refusal}
}

func (d *Dashboard) commandFill(ctx context.Context, id uint64, r rpcprojection.CommandsReply) (struct{}, string) {
	if err := d.hydrator.PrimeCommands(ctx, id, r); err != nil {
		return struct{}{}, err.Error()
	}
	return struct{}{}, ""
}

func (d *Dashboard) moduleFill(ctx context.Context, userID uint64, source rpcprojection.ModulesReply) ([]projection.ModuleView, string) {
	if source.Error != "" {
		return nil, source.Error
	}
	// An event can land on a cold hash while the owner is serving this snapshot.
	current, _, err := d.store.GetModulesPrimary(ctx, userID)
	if err != nil {
		return nil, err.Error()
	}
	return mergeModuleSnapshot(current, source.Modules)
}

func mergeModuleSnapshot(current map[string]projection.ModuleView, fetchedRows []projection.ModuleView) ([]projection.ModuleView, string) {
	if len(current) == 0 {
		return fetchedRows, ""
	}
	incoming := projection.ModuleMap(fetchedRows)
	known, fetched := current[catalog.ModLoyalty].AccountCreatedAt, incoming[catalog.ModLoyalty].AccountCreatedAt
	if min(known, fetched) > 0 && known != fetched {
		return nil, "module account changed during load"
	}
	for name, row := range current {
		other, found := incoming[name]
		if !found || row.Revision > other.Revision {
			incoming[name] = row
		}
	}
	return projection.ModuleList(incoming), ""
}

func (d *Dashboard) cachedModuleList(ctx context.Context, userID uint64) ([]projection.ModuleView, bool, error) {
	byName, projected, err := d.store.GetModulesPrimary(ctx, userID)
	if err != nil || !projected {
		return nil, projected, err
	}
	return projection.ModuleList(byName), true, nil
}

func (d *Dashboard) handleModulesReplace(ctx context.Context, req projectorrpc.DashboardRequest) rpcprojection.ModulesReply {
	userID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return rpcprojection.ModulesReply{Refusal: bus.Classify(err)}
	}
	if err := d.store.SetModules(ctx, userID, req.Modules); err != nil {
		return rpcprojection.ModulesReply{Refusal: bus.Classify(err)}
	}
	if err := d.invalidations.Publish(invalidate.ScopeModules, userID); err != nil {
		return rpcprojection.ModulesReply{Refusal: bus.Classify(err)}
	}
	rows, projected, err := d.cachedModuleList(ctx, userID)
	if err != nil {
		return rpcprojection.ModulesReply{Refusal: bus.Classify(err)}
	}
	if !projected {
		return rpcprojection.ModulesReply{Refusal: unreachable("module projection incomplete")}
	}
	return rpcprojection.ModulesReply{UserID: req.UserID, Modules: rows}
}
