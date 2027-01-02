// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/bus/subject"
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
	deadLetters   bool
}

var OutgressStream = StreamSpec{
	Name:         "TWITCH_OUTGRESS",
	Subjects:     []string{subject.OutgressPremium, subject.OutgressStandard},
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
	Subjects:     []string{subject.OutgressSystem},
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
	deadLetters:  true,
}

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
		subject.IngressStream,
		subject.IngressStatuses,
	},
	MaxAge:       5 * time.Minute,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     64 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
	deadLetters:  true,
}

var TwitchIngressPremiumStream = StreamSpec{
	Name:         "TWITCH_INGRESS_PREMIUM",
	Subjects:     []string{subject.IngressPremium},
	Retention:    nats.InterestPolicy,
	Discard:      nats.DiscardOld,
	MaxAge:       60 * time.Second,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     768 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
	deadLetters:  true,
}

var TwitchIngressStandardStream = StreamSpec{
	Name:         "TWITCH_INGRESS_STANDARD",
	Subjects:     []string{subject.IngressStandard},
	Retention:    nats.InterestPolicy,
	Discard:      nats.DiscardOld,
	MaxAge:       60 * time.Second,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MaxBytes:     1152 << 20,
	Duplicates:   60 * time.Second,
	BatchPublish: true,
	deadLetters:  true,
}

var TwitchIngressRetryStream = StreamSpec{
	Name:     "TWITCH_INGRESS_RETRY",
	Subjects: []string{subject.IngressRetries},
	// Must outlive the retry delay: an evicted schedule row silently cancels the retry.
	MaxAge:       2 * time.Minute,
	MaxBytes:     32 << 20,
	Storage:      nats.MemoryStorage,
	Replicas:     streamReplicas,
	MsgSchedules: true,
	BatchPublish: true,
}

func DataOwnerStreams() []StreamSpec {
	return []StreamSpec{DataStream, DataDeadLetterStream, dataDeferralStream}
}

func dataStreams() []StreamSpec {
	return []StreamSpec{
		DataStream,
		dataDeferralStream,
		TwitchIngressStream,
		TwitchIngressPremiumStream,
		TwitchIngressStandardStream,
		TwitchIngressRetryStream,
	}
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
	spec.Subjects = []string{subject.IngressEvents, subject.IngressStatuses}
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
	specs := []StreamSpec{DataStream}
	specs = append(specs, IngressLaneSpecs()...)
	specs = append(specs, TwitchIngressRetryStream, OutgressStream, OutgressSystemStream)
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
