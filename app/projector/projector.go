// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"ItsBagelBot/internal/analytics"
	catalog "ItsBagelBot/internal/domain/analytics"
	"cmp"
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/projector/hydration"
	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/event/twitch"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

type Projector struct {
	runtime           *channelruntime.Client
	store             *projection.Store
	nc                *nats.Conn
	invalidateSubject string
	invalidations     *bus.Invalidations
	hydrator          *hydration.Hydrator
	loyalty           loyaltyCounterReader
	live              liveCounterStore
	owner             automationOwner
	log               *zap.Logger
	analytics         *analytics.Recorder
}

type Deps struct {
	Runtime           *channelruntime.Client
	Store             *projection.Store
	NC                *nats.Conn
	InvalidateSubject string
	Invalidations     *bus.Invalidations
	Hydrator          *hydration.Hydrator
	Loyalty           loyaltyCounterReader
	Live              liveCounterStore
	Owner             automationOwner
	Analytics         *analytics.Recorder
	Log               *zap.Logger
}

func NewProjector(d Deps) *Projector {
	if d.Invalidations == nil {
		d.Invalidations = bus.NewInvalidations(nil, "", d.Log)
	}
	return &Projector{
		runtime:           d.Runtime,
		store:             d.Store,
		nc:                d.NC,
		invalidateSubject: d.InvalidateSubject,
		invalidations:     d.Invalidations,
		hydrator:          d.Hydrator,
		loyalty:           d.Loyalty,
		live:              d.Live,
		owner:             d.Owner,
		log:               d.Log,
		analytics:         d.Analytics,
	}
}

func foldEvent[T any](p *Projector, msg *bus.Message, fold eventFold[T]) error {
	var dto T
	if err := codec.Unmarshal(msg.Payload, &dto); err != nil {
		p.drop(msg, fold.subject, err)
		return nil
	}
	if err := fold.validate(dto); err != nil {
		p.drop(msg, fold.subject, err)
		return nil
	}
	return fold.apply(msg.Context(), dto)
}

type eventFold[T any] struct {
	subject  string
	validate func(T) error
	apply    func(context.Context, T) error
}

func (p *Projector) HandleUserChanged(msg *bus.Message) error {
	return foldEvent(p, msg, eventFold[data.UserChangedDTO]{
		subject:  data.SubjectUserChanged,
		validate: validateUserChanged,
		apply:    p.applyUserChanged,
	})
}

func validateUserChanged(dto data.UserChangedDTO) error {
	if err := validate.UserID(dto.UserID); err != nil {
		return err
	}
	return validate.Status(dto.Status)
}

func (p *Projector) applyUserChanged(ctx context.Context, dto data.UserChangedDTO) error {
	result, err := p.store.WriteUserProjection(ctx, dto.UserID, projection.UserFromChanged(dto), projection.DefaultTTL)
	if err != nil || !result.Applied {
		return err
	}
	if result.NeedsHydration && p.hydrator != nil {
		p.hydrator.EnsureAsync(ctx, dto.UserID, hydration.Seed{})
	}
	var liveErr error
	if !dto.IsActive {
		liveErr = p.invalidations.Publish(invalidate.ScopeLive, dto.UserID)
	}
	return errors.Join(liveErr, p.broadcastInvalidate(dto.UserID), p.invalidations.Publish(invalidate.ScopeUserProjection, dto.UserID), p.invalidateOverlays(ctx, dto, result.PendingOverlay))
}

func (p *Projector) invalidateOverlays(ctx context.Context, dto data.UserChangedDTO, pending int64) error {
	if pending == 0 {
		return nil
	}
	hashes, err := p.store.OverlayHashes(ctx, dto.UserID)
	if err != nil {
		return err
	}
	if err := p.invalidations.Publish(invalidate.ScopeOverlays, dto.UserID, hashes...); err != nil {
		return err
	}
	return p.store.AcknowledgeOverlayInvalidation(ctx, dto.UserID, dto.AccountCreatedAt, pending)
}

func (p *Projector) HandleUserDeleted(msg *bus.Message) error {
	return foldEvent(p, msg, eventFold[data.UserDeletedDTO]{
		subject:  data.SubjectUserDeleted,
		validate: validateUserDeleted,
		apply:    p.applyUserDeleted,
	})
}

func validateUserDeleted(dto data.UserDeletedDTO) error {
	return validate.UserID(dto.UserID)
}

func (p *Projector) applyUserDeleted(ctx context.Context, dto data.UserDeletedDTO) error {
	applied, err := p.deleteUserProjection(ctx, dto)
	if err != nil {
		return err
	}
	if !applied {
		return nil
	}
	failures := []error{p.broadcastInvalidate(dto.UserID)}
	for _, scope := range []string{invalidate.ScopeUserProjection, invalidate.ScopeModules, invalidate.ScopeCommands, invalidate.ScopeFetches, invalidate.ScopeAutomations} {
		failures = append(failures, p.invalidations.Publish(scope, dto.UserID))
	}
	return errors.Join(append(failures, p.clearDeletedUserCounters(ctx, dto.UserID))...)
}

func (p *Projector) deleteUserProjection(ctx context.Context, dto data.UserDeletedDTO) (bool, error) {
	if dto.AccountCreatedAt > 0 {
		return p.store.DeleteAccount(ctx, dto.UserID, dto.AccountCreatedAt)
	}
	return p.store.DeleteLegacyAccount(ctx, dto.UserID)
}

func (p *Projector) clearDeletedUserCounters(ctx context.Context, id uint64) error {
	if p.live == nil {
		return nil
	}
	return p.live.DeleteLiveCounters(ctx, id, boardCounters)
}

func (p *Projector) broadcastInvalidate(userID uint64) error {
	if p.nc == nil || p.invalidateSubject == "" {
		return nil
	}
	return p.nc.Publish(p.invalidateSubject, []byte(strconv.FormatUint(userID, 10)))
}

func (p *Projector) HandleModuleChanged(msg *bus.Message) error {
	return foldEvent(p, msg, eventFold[data.ModuleChangedDTO]{
		subject:  data.SubjectModuleChanged,
		validate: validateModuleChanged,
		apply:    p.applyModuleChanged,
	})
}

func validateModuleChanged(dto data.ModuleChangedDTO) error {
	if err := validate.UserID(dto.UserID); err != nil {
		return err
	}
	if err := validate.ModuleName(dto.Name); err != nil {
		return err
	}
	return validate.ConfigsJSON(dto.Configs)
}

func (p *Projector) applyModuleChanged(ctx context.Context, dto data.ModuleChangedDTO) error {
	if err := p.store.SetModule(ctx, dto.UserID, projection.ModuleView{
		AccountCreatedAt: dto.AccountCreatedAt,
		Name:             dto.Name,
		IsEnabled:        dto.IsEnabled,
		Configs:          dto.Configs,
		Revision:         dto.Revision,
	}); err != nil {
		return err
	}
	return p.invalidations.Publish(invalidate.ScopeModules, dto.UserID)
}

func (p *Projector) HandleCommandChanged(msg *bus.Message) error {
	return foldEvent(p, msg, eventFold[data.CommandChangedDTO]{
		subject:  data.SubjectCommandChanged,
		validate: validateCommandChanged,
		apply:    p.applyCommandChanged,
	})
}

func (p *Projector) applyCommandChanged(ctx context.Context, dto data.CommandChangedDTO) error {
	fold, err := p.store.SetCommand(ctx, dto)
	if err != nil {
		return err
	}
	if fold.Refresh && p.hydrator != nil {
		p.hydrator.EnsureAsync(ctx, dto.UserID, hydration.Seed{RefreshCommands: true})
	}
	return p.invalidations.Publish(invalidate.ScopeCommands, dto.UserID, fold.Keys...)
}

func validateCommandChanged(dto data.CommandChangedDTO) error {
	if err := validateCommandIdentity(dto); err != nil {
		return err
	}
	if dto.Deleted {
		return nil
	}
	if err := validate.CommandResponse(dto.Response); err != nil {
		return err
	}
	if err := validate.Perm(dto.Perm); err != nil {
		return err
	}
	if err := validateCooldowns(dto); err != nil {
		return err
	}
	if dto.AllowedUserID != 0 {
		return validate.UserID(dto.AllowedUserID)
	}
	return nil
}

func validateCommandIdentity(dto data.CommandChangedDTO) error {
	if err := validate.UserID(dto.UserID); err != nil {
		return err
	}
	if err := validate.CommandName(dto.Name); err != nil {
		return err
	}
	if dto.PreviousName == "" {
		return nil
	}
	return validate.CommandName(dto.PreviousName)
}

func validateCooldowns(dto data.CommandChangedDTO) error {
	if err := validate.Cooldown(dto.Cooldown); err != nil {
		return err
	}
	return validate.Cooldown(dto.UserCooldown)
}

func (p *Projector) drop(msg *bus.Message, subject string, err error) {

	p.log.Warn("dropping invalid event",
		zap.String("subject", subject),
		zap.String("message_id", msg.UUID),
		zap.Error(err),
	)
}

func (p *Projector) HandleStreamEvent(msg *bus.Message) error {
	log := monitor.TxnLogger(msg.Context(), p.log)
	st, ok := twitch.DecodeStreamStatus(msg.Payload)
	if !ok {
		log.Warn("dropping unparseable stream status", zap.String("message_id", msg.UUID))
		return nil
	}

	at := cmp.Or(msg.StoredAt(), msg.DeliveredAt())
	streamVersion := cmp.Or(st.Version, at.UnixMilli())
	fold, err := p.store.SetStreamLive(msg.Context(), st.BroadcasterID, projection.StreamLive{
		Live:    st.Live,
		Version: streamVersion,
	})
	if err != nil {
		return err
	}
	if !fold.Applied {
		log.Info("dropping stream status older than the projected one", zap.Uint64("user_id", st.BroadcasterID), zap.Bool("live", st.Live))
		return nil
	}

	publishErr := p.invalidations.Publish(invalidate.ScopeLive, st.BroadcasterID)

	if !st.Live {
		return publishErr
	}
	if !fold.WasLive {
		p.analytics.Count(catalog.LiveStarts)
	}
	p.analytics.Distinct(catalog.ChannelsLive, st.BroadcasterID)
	allowed, err := p.engageStream(msg.Context(), st.BroadcasterID, msg.UUID)
	if err != nil {
		return err
	}
	if !allowed {
		return errors.Join(publishErr, p.store.DiscardStreamBaseline(msg.Context(), st.BroadcasterID, streamVersion))
	}

	return errors.Join(publishErr, p.refreshStream(msg.Context(), st.BroadcasterID, streamVersion))
}

func (p *Projector) refreshStream(ctx context.Context, id uint64, streamVersion int64) error {
	log := monitor.TxnLogger(ctx, p.log)
	log.Info("refreshing settings cache for stream online", zap.Uint64("user_id", id))
	p.hydrator.RefreshAsync(ctx, id)

	pending, err := p.store.StreamBaselinePending(ctx, id, streamVersion)
	if err != nil {
		return err
	}
	if pending {
		p.snapshotCounterBaseline(ctx, id, streamVersion, log)
	}
	return p.invalidations.Publish(invalidate.ScopeTokenWarm, id)
}

func (p *Projector) engageStream(ctx context.Context, id uint64, eventID string) (bool, error) {
	if p.runtime == nil {
		return true, nil
	}
	state, err := p.runtime.Get(ctx, id)
	if err != nil || !state.AllowsRuntime() {
		return false, err
	}
	state, err = p.runtime.Engage(ctx, id, state, channelruntime.Activity{EventID: eventID, At: time.Now()})
	return state.AllowsRuntime(), err
}

var baselineCounters = []projection.CounterName{data.CounterMessagesProcessed, data.CounterCommandsAnswered, data.CounterRewardsRedeemed}

func (p *Projector) snapshotCounterBaseline(ctx context.Context, broadcasterID uint64, version int64, log *zap.Logger) {
	vals, ok := p.liveTotals(ctx, broadcasterID, baselineCounters)
	if !ok {
		log.Warn("skipping stream counter baseline: live counters unavailable", zap.Uint64("user_id", broadcasterID))
		return
	}

	b := projection.StreamCounters{
		Messages:    vals[data.CounterMessagesProcessed],
		Answered:    vals[data.CounterCommandsAnswered],
		Redemptions: vals[data.CounterRewardsRedeemed],
	}
	if err := p.store.SetStreamCounterBaselineForVersion(ctx, broadcasterID, version, b); err != nil {
		log.Warn("failed to write stream counter baseline", zap.Uint64("user_id", broadcasterID), zap.Error(err))
	}
}
