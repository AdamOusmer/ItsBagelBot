// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/chatvolume"
	"ItsBagelBot/internal/domain/event/data"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/resilience"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/swr"
)

const (
	lanesShare        = 3 * time.Second
	valkeyOpTimeout   = 200 * time.Millisecond
	streamInfoTimeout = 2 * time.Second
	answeredLimit     = 5
)

var (
	activityBreaker      = resilience.NewBreaker(3, 5*time.Second)
	chatVolumeBreaker    = resilience.NewBreaker(3, 5*time.Second)
	streamCounterBreaker = resilience.NewBreaker(3, 5*time.Second)
	sharedLanes          = newRecent[*OverviewLanes](lanesShare)

	streamDetailsPolicy = swr.Policy{Fresh: time.Minute, SWR: time.Minute, StaleIfError: 5 * time.Minute}
)

type StreamMeta struct {
	Live      bool    `json:"live"`
	Title     string  `json:"title"`
	GameName  string  `json:"gameName"`
	StartedAt *string `json:"startedAt"`
	Viewers   *int    `json:"viewers"`
	OK        bool    `json:"ok"`
}

type StreamCounters struct {
	Messages    string `json:"messages"`
	Answered    string `json:"answered"`
	Redemptions string `json:"redemptions"`
	OK          bool   `json:"ok"`
}

type ChatVolume struct {
	Buckets      []int `json:"buckets"`
	CommandTicks []int `json:"commandTicks"`
	Now          int   `json:"now"`
	Peak         int   `json:"peak"`
	OK           bool  `json:"ok"`
}

type ActivityRow struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
	Meta string `json:"meta"`
	At   string `json:"at"`
}

type ActivityFeed struct {
	Rows     []ActivityRow `json:"rows"`
	MedianMs *int          `json:"medianMs"`
	Dropped  uint64        `json:"dropped"`
	OK       bool          `json:"ok"`
}

type AnsweredCommand struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type AnsweredTonight struct {
	Commands []AnsweredCommand `json:"commands"`
	OK       bool              `json:"ok"`
}

func degradedStreamMeta() StreamMeta { return StreamMeta{} }

func degradedStreamCounters() StreamCounters {
	return StreamCounters{Messages: "0", Answered: "0", Redemptions: "0"}
}

func degradedChatVolume() ChatVolume { return ChatVolume{Buckets: []int{}, CommandTicks: []int{}} }

func degradedActivityFeed() ActivityFeed { return ActivityFeed{Rows: []ActivityRow{}} }

func degradedAnswered() AnsweredTonight { return AnsweredTonight{Commands: []AnsweredCommand{}} }

type Pending[T any] struct {
	done  chan struct{}
	value T
}

func spawn[T any](produce func() T) *Pending[T] {
	p := &Pending[T]{done: make(chan struct{})}
	go func() {
		p.value = produce()
		close(p.done)
	}()
	return p
}

func (p *Pending[T]) Await(ctx context.Context) (T, error) {
	select {
	case <-p.done:
		return p.value, nil
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

func (p *Pending[T]) wait() T {
	<-p.done
	return p.value
}

type recent[T any] struct {
	ttl     time.Duration
	mu      sync.Mutex
	entries map[string]*recentEntry[T]
	first   *recentEntry[T]
	last    *recentEntry[T]
}

type recentEntry[T any] struct {
	key     string
	value   T
	expires time.Time
	next    *recentEntry[T]
}

func newRecent[T any](ttl time.Duration) *recent[T] {
	return &recent[T]{ttl: ttl, entries: make(map[string]*recentEntry[T])}
}

func (r *recent[T]) get(key string, produce func() T) T {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.expire(now)
	if e, ok := r.entries[key]; ok {
		return e.value
	}
	e := &recentEntry[T]{key: key, value: produce(), expires: now.Add(r.ttl)}
	if r.last == nil {
		r.first = e
	} else {
		r.last.next = e
	}
	r.last = e
	r.entries[key] = e
	return e.value
}

func (r *recent[T]) expire(now time.Time) {
	for r.first != nil && !r.first.expires.After(now) {
		delete(r.entries, r.first.key)
		r.first = r.first.next
	}
	if r.first == nil {
		r.last = nil
	}
}

type OverviewLanes struct {
	Stream   *Pending[StreamMeta]
	History  *Pending[StreamHistory]
	Counters *Pending[StreamCounters]
	Volume   *Pending[ChatVolume]
	Feed     *Pending[ActivityFeed]
	Answered *Pending[AnsweredTonight]
}

func (s *Services) OverviewLanes(ctx context.Context, boardID string) *OverviewLanes {
	detached := context.WithoutCancel(ctx)
	return sharedLanes.get(boardID, func() *OverviewLanes {
		feed := &Pending[ActivityFeed]{done: make(chan struct{})}
		answered := spawn(func() AnsweredTonight {
			feed.value = s.activityFeed(detached, boardID)
			close(feed.done)
			return answeredFromFeed(feed.value)
		})
		return &OverviewLanes{
			Stream:   spawn(func() StreamMeta { return s.streamMeta(detached, boardID) }),
			History:  spawn(func() StreamHistory { return s.streamHistory(detached, boardID) }),
			Counters: spawn(func() StreamCounters { return s.streamCounters(detached, boardID) }),
			Volume:   spawn(func() ChatVolume { return s.chatVolume(detached, boardID) }),
			Feed:     feed,
			Answered: answered,
		}
	})
}

func answeredFromFeed(feed ActivityFeed) AnsweredTonight {
	if !feed.OK {
		return degradedAnswered()
	}
	var counts []AnsweredCommand
	for _, row := range feed.Rows {
		trigger, _, _ := strings.Cut(row.Text, " ")
		if row.Kind != "command" || trigger == "" {
			continue
		}
		counts = tally(counts, trigger)
	}
	slices.SortStableFunc(counts, func(a, b AnsweredCommand) int { return b.Count - a.Count })
	return AnsweredTonight{Commands: counts[:min(len(counts), answeredLimit)], OK: true}
}

func tally(counts []AnsweredCommand, name string) []AnsweredCommand {
	if i := slices.IndexFunc(counts, func(c AnsweredCommand) bool { return c.Name == name }); i >= 0 {
		counts[i].Count++
		return counts
	}
	return append(counts, AnsweredCommand{Name: name, Count: 1})
}

func boardNumber(uid string) (uint64, bool) {
	id, err := strconv.ParseUint(uid, 10, 64)
	return id, err == nil
}

func (s *Services) activityFeed(ctx context.Context, uid string) ActivityFeed {
	if s.Valkey == nil {
		return degradedActivityFeed()
	}
	feed, err := resilience.Do(ctx, activityBreaker, valkeyOpTimeout, func(ctx context.Context) (activity.Feed, error) {
		return activity.NewStore(s.Valkey).Read(ctx, uid)
	})
	if err != nil {
		return degradedActivityFeed()
	}
	rows := make([]ActivityRow, len(feed.Rows))
	for i, row := range feed.Rows {
		at := row.At.UTC().Format(time.RFC3339Nano)
		rows[i] = ActivityRow{ID: at + "-" + strconv.Itoa(i), Kind: string(row.Kind), Text: row.Text, Meta: row.Meta, At: at}
	}
	return ActivityFeed{Rows: rows, MedianMs: feed.MedianMS, Dropped: feed.Dropped, OK: true}
}

func (s *Services) chatVolume(ctx context.Context, uid string) ChatVolume {
	id, ok := boardNumber(uid)
	if s.Valkey == nil || !ok {
		return degradedChatVolume()
	}
	vol, err := resilience.Do(ctx, chatVolumeBreaker, valkeyOpTimeout, func(ctx context.Context) (chatvolume.ChatVolume, error) {
		return chatvolume.New(s.Valkey, s.Log).Read(ctx, id, time.Now())
	})
	if err != nil {
		s.Log.Warn("chat-volume read failed, degrading", zap.Error(err))
		return degradedChatVolume()
	}
	return ChatVolume{Buckets: vol.Buckets, CommandTicks: append([]int{}, vol.CommandTicks...), Now: vol.Now, Peak: vol.Peak, OK: true}
}

type counterReads struct {
	baseline projection.StreamCounters
	known    bool
	totals   map[projection.CounterName]int64
	seeded   bool
}

func (r counterReads) ready() bool { return r.known && r.seeded }

var streamCounterNames = []projection.CounterName{data.CounterMessagesProcessed, data.CounterCommandsAnswered, data.CounterRewardsRedeemed}

func (s *Services) streamCounters(ctx context.Context, uid string) StreamCounters {
	id, ok := boardNumber(uid)
	if s.Valkey == nil || !ok {
		return degradedStreamCounters()
	}
	reads, err := resilience.Do(ctx, streamCounterBreaker, valkeyOpTimeout, func(ctx context.Context) (counterReads, error) {
		store := projection.NewStore(s.Valkey)
		var r counterReads
		var err error
		if r.baseline, r.known, err = store.GetStreamCounterBaseline(ctx, uid); err != nil {
			return r, err
		}
		r.totals, r.seeded, err = store.GetLiveCounters(ctx, id, streamCounterNames)
		return r, err
	})
	if err != nil || !reads.ready() {
		return degradedStreamCounters()
	}
	return StreamCounters{
		Messages:    clampDelta(reads.totals[data.CounterMessagesProcessed], reads.baseline.Messages),
		Answered:    clampDelta(reads.totals[data.CounterCommandsAnswered], reads.baseline.Answered),
		Redemptions: clampDelta(reads.totals[data.CounterRewardsRedeemed], reads.baseline.Redemptions),
		OK:          true,
	}
}

func clampDelta(current, baseline int64) string {
	return strconv.FormatInt(max(current-baseline, 0), 10)
}

func (s *Services) streamMeta(ctx context.Context, uid string) StreamMeta {
	meta, err := fabric.ReadKey(ctx, s.Fabric, fabric.FamilyStreamMeta.Key(uid), fabric.PolicyLive, func(ctx context.Context) (StreamMeta, error) {
		reply, err := rpc.Request[projectorrpc.StreamInfoReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.StreamInfo, Body: projectorrpc.StreamInfoRequest{BroadcasterID: uid}, Timeout: streamInfoTimeout})
		return StreamMeta{Live: reply.Live, OK: true}, err
	})
	if err != nil {
		return degradedStreamMeta()
	}
	if !meta.Live {
		return meta
	}
	return meta.withDetails(s.streamDetails(ctx, uid))
}

func (s *Services) streamDetails(ctx context.Context, uid string) (outgressrpc.StreamInfoReply, error) {
	return fabric.ReadKey(ctx, s.Fabric, "stream-meta:"+uid+":details", streamDetailsPolicy, func(ctx context.Context) (outgressrpc.StreamInfoReply, error) {
		return rpc.Request[outgressrpc.StreamInfoReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.OutgressRPC + ".streaminfo.get", Body: outgressrpc.StreamInfoRequest{BroadcasterID: uid}, Timeout: streamInfoTimeout})
	})
}

func (m StreamMeta) withDetails(details outgressrpc.StreamInfoReply, err error) StreamMeta {
	if err != nil || !details.Live {
		return m
	}
	m.Title, m.GameName = details.Title, details.GameName
	m.StartedAt, m.Viewers = isoOrNil(details.StartedAt), &details.ViewerCount
	return m
}

func isoOrNil(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	iso := t.Format(time.RFC3339Nano)
	return &iso
}
