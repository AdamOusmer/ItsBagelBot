// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
)

const (
	laneSampleInterval  = 5 * time.Second
	laneSampleIdle      = 60 * time.Second
	laneAliasTTL        = 30 * time.Second
	laneCollectTimeout  = 15 * time.Second
	laneAliasMaxUnits   = 48
	laneNoticeSeparator = " · "
)

type LaneView struct {
	Stream         string   `json:"stream"`
	Consumer       string   `json:"consumer"`
	Display        string   `json:"display"`
	Alias          string   `json:"alias"`
	DefaultDisplay string   `json:"defaultDisplay"`
	Subject        string   `json:"subject"`
	Category       string   `json:"category"`
	Ephemeral      bool     `json:"ephemeral"`
	Orphan         bool     `json:"orphan"`
	Pending        uint64   `json:"pending"`
	InFlight       string   `json:"inFlight"`
	Rate           string   `json:"rate"`
	Redelivered    int      `json:"redelivered"`
	Delivered      uint64   `json:"delivered"`
	RatePerSecond  *float64 `json:"ratePerSecond"`
	AckPending     int      `json:"ackPending"`
	MaxAckPending  int      `json:"maxAckPending"`
	Waiting        int      `json:"waiting"`
	Mode           string   `json:"mode"`
	AckPolicy      string   `json:"ackPolicy"`
	Connection     string   `json:"connection"`
}

type LanesResult struct {
	Lanes    []LaneView `json:"lanes"`
	Degraded bool       `json:"degraded"`
	Notice   string     `json:"notice"`
}

type LaneMutation struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type LaneRef struct {
	Stream, Consumer, Alias string
}

func (r LaneRef) aliasKey() string { return r.Stream + "." + r.Consumer }

func (r LaneRef) sampleKey() string { return r.Stream + "\x00" + r.Consumer }

type deliverySample struct {
	delivered uint64
	created   time.Time
	at        time.Time
}

type laneBoard struct {
	hub *bus.Hub
	log *zap.Logger

	collectMu sync.Mutex

	mu             sync.Mutex
	samples        map[string]deliverySample
	current        *LanesResult
	sampler        bool
	lastLoad       time.Time
	lastCollect    time.Time
	aliases        map[string]string
	aliasesExpires time.Time
}

func newLaneBoard(hub *bus.Hub, log *zap.Logger) *laneBoard {
	return &laneBoard{hub: hub, log: log, samples: map[string]deliverySample{}, aliases: map[string]string{}}
}

func laneConnection(lane bus.LaneConsumer) string {
	switch {
	case lane.Push && lane.PushBound:
		return "bound"
	case lane.Push:
		return "unbound"
	case lane.Waiting > 0:
		return "waiting"
	default:
		return "unknown"
	}
}

func laneCategory(stream string, ephemeral bool) string {
	switch {
	case ephemeral:
		return "ephemeral"
	case strings.HasPrefix(stream, "TWITCH_OUTGRESS"):
		return "system"
	default:
		return "projection"
	}
}

func categoryRank(category string) int {
	switch category {
	case "system":
		return 0
	case "projection":
		return 1
	default:
		return 2
	}
}

func inFlightText(lane bus.LaneConsumer) string {
	if lane.MaxAckPending > 0 {
		return fmt.Sprintf("%d / %d", lane.AckPending, lane.MaxAckPending)
	}
	return strconv.Itoa(lane.AckPending)
}

func deliveryRewound(previous, current deliverySample, elapsed time.Duration) bool {
	return elapsed <= 0 || current.delivered < previous.delivered
}

func deliveryRate(previous, current deliverySample) *float64 {
	elapsed := current.at.Sub(previous.at)
	if !previous.created.Equal(current.created) || deliveryRewound(previous, current, elapsed) {
		return nil
	}
	rate := float64(current.delivered-previous.delivered) * 1000 / float64(elapsed.Milliseconds())
	return &rate
}

func formatDeliveryRate(rate *float64) string {
	switch {
	case rate == nil:
		return "-"
	case *rate == 0:
		return "0 msg/s"
	case *rate < 0.1:
		return "<0.1 msg/s"
	case *rate < 10:
		return fmt.Sprintf("%.1f msg/s", *rate)
	default:
		return fmt.Sprintf("%d msg/s", int64(math.Round(*rate)))
	}
}

func (b *laneBoard) sampleRate(ref LaneRef, current deliverySample) *float64 {
	previous, seen := b.samples[ref.sampleKey()]
	b.samples[ref.sampleKey()] = current
	if !seen {
		return nil
	}
	return deliveryRate(previous, current)
}

func (b *laneBoard) viewOf(lane bus.LaneConsumer, at time.Time) LaneView {
	ephemeral := !lane.Durable
	display := "ephemeral"
	if !ephemeral {
		display = lane.Group()
	}
	connection := laneConnection(lane)
	rate := b.sampleRate(LaneRef{Stream: lane.Stream, Consumer: lane.Name}, deliverySample{delivered: lane.Delivered, created: lane.Created, at: at})
	mode := "pull"
	if lane.Push {
		mode = "push"
	}
	return LaneView{
		Stream: lane.Stream, Consumer: lane.Name, Display: display, DefaultDisplay: display, Subject: lane.Filter,
		Category: laneCategory(lane.Stream, ephemeral), Ephemeral: ephemeral, Orphan: connection == "unbound",
		Pending: lane.Pending, InFlight: inFlightText(lane), Rate: formatDeliveryRate(rate), Redelivered: lane.Redelivered,
		Delivered: lane.Delivered, RatePerSecond: rate, AckPending: lane.AckPending, MaxAckPending: lane.MaxAckPending,
		Waiting: lane.Waiting, Mode: mode, AckPolicy: lane.AckPolicy, Connection: connection,
	}
}

func compareLanes(a, b LaneView) int {
	return cmp.Or(
		categoryRank(a.Category)-categoryRank(b.Category),
		strings.Compare(a.Stream, b.Stream),
		strings.Compare(a.Subject, b.Subject),
		strings.Compare(a.Consumer, b.Consumer),
	)
}

func withAlias(lane LaneView, aliases map[string]string) LaneView {
	lane.Alias = aliases[LaneRef{Stream: lane.Stream, Consumer: lane.Consumer}.aliasKey()]
	lane.Display = cmp.Or(lane.Alias, lane.DefaultDisplay, lane.Display)
	return lane
}

func laneSnapshot(lanes []LaneView, problems ...string) *LanesResult {
	notice := strings.Join(slices.DeleteFunc(problems, func(p string) bool { return p == "" }), laneNoticeSeparator)
	return &LanesResult{Lanes: lanes, Degraded: notice != "", Notice: notice}
}

func (b *laneBoard) pruneBaselines(lanes []LaneView) {
	seen := make(map[string]struct{}, len(lanes))
	for _, lane := range lanes {
		seen[LaneRef{Stream: lane.Stream, Consumer: lane.Consumer}.sampleKey()] = struct{}{}
	}
	for key := range b.samples {
		if _, kept := seen[key]; !kept {
			delete(b.samples, key)
		}
	}
}

func (b *laneBoard) listingSnapshot(listing bus.LaneListing, aliases map[string]string, aliasProblem string) *LanesResult {
	problem := ""
	if failures := len(listing.Failed); failures > 0 {
		problem = fmt.Sprintf("partial listing: %d of %d streams unreadable", failures, listing.Streams)
	}
	now := time.Now()
	lanes := make([]LaneView, 0, len(listing.Consumers))
	for _, lane := range listing.Consumers {
		lanes = append(lanes, b.viewOf(lane, now))
	}
	if b.current != nil {
		for _, lane := range b.current.Lanes {
			if _, failed := listing.Failed[lane.Stream]; failed {
				lanes = append(lanes, lane)
			}
		}
	}
	for i := range lanes {
		lanes[i] = withAlias(lanes[i], aliases)
	}
	b.pruneBaselines(lanes)
	slices.SortFunc(lanes, compareLanes)
	return laneSnapshot(lanes, problem, aliasProblem)
}

func (b *laneBoard) readAliases(ctx context.Context) (map[string]string, string) {
	b.mu.Lock()
	cached, fresh := b.aliases, time.Now().Before(b.aliasesExpires)
	b.mu.Unlock()
	if fresh {
		return cached, ""
	}
	aliases, err := b.hub.LaneAliases(ctx)
	if err != nil {
		b.log.Warn("lane alias fetch error", zap.Error(err))
		return cached, "display aliases unavailable: " + err.Error()
	}
	b.mu.Lock()
	b.aliases, b.aliasesExpires = aliases, time.Now().Add(laneAliasTTL)
	b.mu.Unlock()
	return aliases, ""
}

func (b *laneBoard) collectOnce(ctx context.Context) {
	var aliases map[string]string
	var aliasProblem string
	var wait sync.WaitGroup
	wait.Go(func() { aliases, aliasProblem = b.readAliases(ctx) })
	listing, err := b.hub.ListLaneConsumers(ctx)
	wait.Wait()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		lanes := []LaneView{}
		if b.current != nil {
			lanes = make([]LaneView, len(b.current.Lanes))
			for i, lane := range b.current.Lanes {
				lanes[i] = withAlias(lane, aliases)
			}
		}
		b.current = laneSnapshot(lanes, err.Error(), aliasProblem)
		return
	}
	b.current = b.listingSnapshot(listing, aliases, aliasProblem)
}

func (b *laneBoard) fresh() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current != nil && time.Since(b.lastCollect) < laneSampleInterval
}

func (b *laneBoard) collect(ctx context.Context, force bool) {
	b.collectMu.Lock()
	defer b.collectMu.Unlock()
	if !force && b.fresh() {
		return
	}
	b.mu.Lock()
	b.lastCollect = time.Now()
	b.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), laneCollectTimeout)
	defer cancel()
	b.collectOnce(ctx)
}

func (b *laneBoard) sampleDue() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if time.Since(b.lastLoad) > laneSampleIdle {
		b.sampler = false
		return false
	}
	return true
}

func (b *laneBoard) sample(ctx context.Context) {
	ticker := time.NewTicker(laneSampleInterval)
	defer ticker.Stop()
	for range ticker.C {
		if !b.sampleDue() {
			return
		}
		b.collect(ctx, false)
	}
}

func (b *laneBoard) touch(ctx context.Context) {
	b.mu.Lock()
	b.lastLoad = time.Now()
	start := !b.sampler
	b.sampler = true
	b.mu.Unlock()
	if start {
		go b.sample(context.Background())
	}
}

func (b *laneBoard) snapshot() *LanesResult {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}

func (b *laneBoard) load(ctx context.Context) LanesResult {
	b.touch(ctx)
	if current := b.snapshot(); current == nil || current.Degraded {
		b.collect(ctx, false)
	} else if !b.fresh() {
		go b.collect(context.WithoutCancel(ctx), false)
	}
	if current := b.snapshot(); current != nil {
		return *current
	}
	return *laneSnapshot([]LaneView{})
}

func (b *laneBoard) refresh(ctx context.Context, aliasesChanged bool) {
	if aliasesChanged {
		b.mu.Lock()
		b.aliasesExpires = time.Time{}
		b.mu.Unlock()
	}
	b.collect(ctx, true)
}

func (s *Services) LoadLanes(ctx context.Context) LanesResult {
	return s.Ingress.lanes.load(ctx)
}

func (s *Services) EnsureLaneStore(ctx context.Context) error {
	return s.Ingress.Hub.EnsureLaneAliasStore(ctx)
}

func (s *Services) LaneAlias(ctx context.Context, lane LaneRef) (LaneMutation, error) {
	name := kit.UTF16Prefix(importer.TrimJS(lane.Alias), laneAliasMaxUnits)
	if err := s.Ingress.Hub.SetLaneAlias(ctx, lane.aliasKey(), name); err != nil {
		return LaneMutation{}, err
	}
	s.Ingress.lanes.refresh(ctx, true)
	return LaneMutation{OK: true}, nil
}

func (s *Services) LaneDurable(ctx context.Context, lane LaneRef) (LaneMutation, error) {
	info, err := s.Ingress.Hub.LaneConsumer(ctx, lane.Stream, lane.Consumer)
	if err != nil {
		return LaneMutation{}, err
	}
	if info.Durable {
		return LaneMutation{Error: "lane is already durable"}, nil
	}
	if err := s.Ingress.Hub.PinLane(ctx, info); err != nil {
		return LaneMutation{}, err
	}
	s.Ingress.lanes.refresh(ctx, false)
	return LaneMutation{OK: true}, nil
}

func (s *Services) LaneDelete(ctx context.Context, lane LaneRef) (LaneMutation, error) {
	hub := s.Ingress.Hub
	info, err := hub.LaneConsumer(ctx, lane.Stream, lane.Consumer)
	if err != nil {
		return LaneMutation{}, err
	}
	if laneConnection(info) != "unbound" {
		return LaneMutation{Error: "JetStream has not confirmed an unbound push consumer"}, nil
	}
	if err := hub.DeleteLaneConsumer(ctx, lane.Stream, lane.Consumer); err != nil {
		return LaneMutation{}, err
	}
	if err := hub.SetLaneAlias(ctx, lane.aliasKey(), ""); err != nil {
		s.Log.Warn("lane alias cleanup error", zap.Error(err))
	}
	s.Ingress.lanes.refresh(ctx, true)
	return LaneMutation{OK: true}, nil
}
