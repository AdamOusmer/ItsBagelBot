// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/nats-io/nats.go"
)

type StreamSpec struct {
	Name         string
	Subjects     []string
	Retention    nats.RetentionPolicy
	Discard      nats.DiscardPolicy
	MaxAge       time.Duration
	MaxBytes     int64
	MaxMsgsPer   int64
	Duplicates   time.Duration
	Storage      nats.StorageType
	BatchPublish bool
	MsgSchedules bool
	Replicas     int
	// Never change tags and Replicas in one edit: the server rejects a move combined with a scale.
	PlacementTags []string
}

var OutgressStream = StreamSpec{
	Name:         "TWITCH_OUTGRESS",
	Subjects:     []string{"twitch.outgress.premium", "twitch.outgress.standard"},
	Retention:    nats.WorkQueuePolicy,
	MaxAge:       60 * time.Second,
	Duplicates:   60 * time.Second,
	MaxBytes:     256 << 20,
	Storage:      nats.MemoryStorage,
	BatchPublish: true,
	Replicas:     streamReplicas,
}

var OutgressSystemStream = StreamSpec{
	Name:         "TWITCH_OUTGRESS_SYSTEM",
	Subjects:     []string{"twitch.outgress.system"},
	Retention:    nats.WorkQueuePolicy,
	MaxAge:       5 * time.Minute,
	MaxBytes:     64 << 20,
	Storage:      systemOutgressStorage,
	BatchPublish: true,
	Replicas:     streamReplicas,
}

const dataMaxAge = 5 * time.Minute

var DataStream = StreamSpec{
	Name:         "DATA",
	Subjects:     []string{"data.>"},
	MaxAge:       dataMaxAge,
	MaxBytes:     512 << 20,
	Storage:      nats.FileStorage,
	BatchPublish: true,
	Replicas:     streamReplicas,
}

// Counter batches republished or replayed from DLQ after the 24-hour SQL receipt horizon are not deduplicated.
var DataDeadLetterStream = StreamSpec{
	Name:       "DATA_DLQ",
	Subjects:   []string{DeadLetterPrefix + "data.>"},
	MaxAge:     7 * 24 * time.Hour,
	MaxBytes:   256 << 20,
	Duplicates: dataMaxAge,
	Storage:    nats.FileStorage,
	Replicas:   streamReplicas,
}

var IngressDeadLetterStream = StreamSpec{
	Name:       "INGRESS_DLQ",
	Subjects:   []string{IngressDeadLetterPrefix + ">"},
	Discard:    nats.DiscardOld,
	MaxAge:     24 * time.Hour,
	MaxBytes:   32 << 20,
	Duplicates: 5 * time.Minute,
	Storage:    nats.FileStorage,
	Replicas:   streamReplicas,
}

var dataDeferralStream = StreamSpec{
	Name:       "DATA_DEFERRALS",
	Subjects:   []string{"bus.data.deferral.>"},
	MaxAge:     dataMaxAge,
	Duplicates: dataMaxAge,
	Storage:    nats.FileStorage,
	Replicas:   streamReplicas,
}

var TwitchIngressStream = StreamSpec{
	Name: "TWITCH_INGRESS",
	Subjects: []string{
		"twitch.ingress.event.stream",
		"twitch.ingress.status.>",
	},
	MaxAge:       5 * time.Minute,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     64 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
}

var TwitchIngressPremiumStream = StreamSpec{
	Name:         "TWITCH_INGRESS_PREMIUM",
	Subjects:     []string{"twitch.ingress.event.premium"},
	Retention:    nats.InterestPolicy,
	Discard:      nats.DiscardOld,
	MaxAge:       60 * time.Second,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     768 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
}

var TwitchIngressStandardStream = StreamSpec{
	Name:         "TWITCH_INGRESS_STANDARD",
	Subjects:     []string{"twitch.ingress.event.standard"},
	Retention:    nats.InterestPolicy,
	Discard:      nats.DiscardOld,
	MaxAge:       60 * time.Second,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     1152 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
}

var TwitchIngressRetryStream = StreamSpec{
	Name:     "TWITCH_INGRESS_RETRY",
	Subjects: []string{"twitch.ingress.retry.>"},
	// Must outlive the retry delay: an evicted schedule row silently cancels the retry.
	MaxAge:       2 * time.Minute,
	MaxBytes:     32 << 20,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MsgSchedules: true,
	BatchPublish: true,
}

var YouTubeOutgressStream = StreamSpec{
	Name:         "YOUTUBE_OUTGRESS",
	Subjects:     []string{"youtube.outgress.premium", "youtube.outgress.standard"},
	Retention:    nats.WorkQueuePolicy,
	MaxAge:       5 * time.Second,
	MaxBytes:     64 << 20,
	Storage:      nats.MemoryStorage,
	BatchPublish: true,
	Replicas:     streamReplicas,
}

var YouTubeIngressStream = StreamSpec{
	Name: "YOUTUBE_INGRESS",
	Subjects: []string{
		"youtube.ingress.event.premium",
		"youtube.ingress.event.standard",
		"youtube.ingress.event.stream",
		"youtube.ingress.status.>",
	},
	Retention:    nats.LimitsPolicy,
	MaxAge:       10 * time.Second,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     32 << 20,
	MaxMsgsPer:   100_000,
	Duplicates:   10 * time.Second,
	BatchPublish: true,
}

var DataStreams = []StreamSpec{
	DataStream,
	dataDeferralStream,
	TwitchIngressStream,
	TwitchIngressPremiumStream,
	TwitchIngressStandardStream,
	TwitchIngressRetryStream,
}

// Flip on only after every ingress publisher stages per-subject cohorts, or mixed batches drop.
func IngressPartitionEnabled() bool {
	return env.Get("NATS_INGRESS_PARTITION", defaultIngressPartition) == "on"
}

func IngressLaneSpecs() []StreamSpec {
	if IngressPartitionEnabled() {
		return []StreamSpec{TwitchIngressStream, TwitchIngressPremiumStream, TwitchIngressStandardStream}
	}
	return []StreamSpec{legacyTwitchIngressStream()}
}

func legacyTwitchIngressStream() StreamSpec {
	spec := TwitchIngressStream
	spec.Subjects = []string{"twitch.ingress.event.>", "twitch.ingress.status.>"}
	spec.MaxBytes = 1 << 30
	return spec
}

type streamTopicResult struct {
	name string
	err  error
}

type streamTopicCache struct {
	partitioned bool
	entries     sync.Map
}

var streamTopicCachePtr atomic.Pointer[streamTopicCache]

func streamForTopic(topic string) (string, error) {
	partitioned := IngressPartitionEnabled()
	cache := streamTopicCachePtr.Load()
	for cache == nil || cache.partitioned != partitioned {
		next := &streamTopicCache{partitioned: partitioned}
		if streamTopicCachePtr.CompareAndSwap(cache, next) {
			cache = next
			break
		}
		cache = streamTopicCachePtr.Load()
	}
	if hit, ok := cache.entries.Load(topic); ok {
		res := hit.(streamTopicResult)
		return res.name, res.err
	}
	name, err := resolveStreamForTopic(topic)
	cache.entries.Store(topic, streamTopicResult{name: name, err: err})
	return name, err
}

func resolveStreamForTopic(topic string) (string, error) {
	specs := make([]StreamSpec, 0, len(DataStreams)+2)
	specs = append(specs, DataStream)
	specs = append(specs, IngressLaneSpecs()...)
	specs = append(specs, TwitchIngressRetryStream, OutgressStream, OutgressSystemStream,
		YouTubeOutgressStream, YouTubeIngressStream)
	specs = append(specs, feedStreams...)

	for _, spec := range specs {
		if matchesAnySubject(topic, spec.Subjects) {
			return spec.Name, nil
		}
	}
	return "", fmt.Errorf("bus: no stream matches subject %q", topic)
}

func matchSubject(subject, filter string) bool {
	if strings.HasSuffix(filter, ">") {
		return strings.HasPrefix(subject, strings.TrimSuffix(filter, ">"))
	}
	return subject == filter
}

func matchesAnySubject(topic string, filters []string) bool {
	for _, filter := range filters {
		if matchSubject(topic, filter) {
			return true
		}
	}
	return false
}
