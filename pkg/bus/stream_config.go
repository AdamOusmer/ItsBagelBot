// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"slices"
	"time"

	jsapi "github.com/nats-io/nats.go/jetstream"
)

const DuplicateWindow = 2 * time.Minute

func streamConfig(spec StreamSpec) jsapi.StreamConfig {
	duplicateWindow := DuplicateWindow
	if spec.Duplicates > 0 {
		duplicateWindow = spec.Duplicates
	}
	if spec.MaxAge > 0 && spec.MaxAge < duplicateWindow {
		duplicateWindow = spec.MaxAge
	}
	storage := jsapi.FileStorage
	if spec.Storage != 0 {
		storage = jsapi.MemoryStorage
	}
	return serverNormalized(jsapi.StreamConfig{
		Name:              spec.Name,
		Subjects:          spec.Subjects,
		Storage:           storage,
		Retention:         jsapi.RetentionPolicy(spec.Retention),
		Discard:           jsapi.DiscardPolicy(spec.Discard),
		MaxAge:            spec.MaxAge,
		MaxBytes:          streamBytes(spec.MaxBytes),
		MaxMsgsPerSubject: spec.MaxMsgsPer,
		Replicas:          spec.Replicas,
		Duplicates:        duplicateWindow,
		Placement:         placement(spec.PlacementTags),
		// Both batch flags must converge in one update; clearing them in a second pass destroys staged batches.
		AllowAtomicPublish: spec.BatchPublish,
		AllowBatchPublish:  spec.BatchPublish,
		AllowMsgSchedules:  spec.MsgSchedules,
		AllowMsgTTL:        spec.MsgSchedules,
	})
}

func serverNormalized(cfg jsapi.StreamConfig) jsapi.StreamConfig {
	cfg.MaxMsgs = unlimitedIfUnset(cfg.MaxMsgs)
	cfg.MaxMsgsPerSubject = unlimitedIfUnset(cfg.MaxMsgsPerSubject)
	cfg.MaxBytes = unlimitedIfUnset(cfg.MaxBytes)
	cfg.MaxMsgSize = int32(unlimitedIfUnset(int64(cfg.MaxMsgSize)))
	cfg.MaxConsumers = int(unlimitedIfUnset(int64(cfg.MaxConsumers)))
	if cfg.Replicas <= 0 {
		cfg.Replicas = 1
	}
	cfg.Duplicates = dedupWindow(cfg.Duplicates, cfg.MaxAge)
	if cfg.AllowMsgSchedules {
		cfg.AllowRollup, cfg.DenyPurge = true, false
	}
	cfg.Placement = normalizedPlacement(cfg.Placement)
	return cfg
}

func unlimitedIfUnset(value int64) int64 {
	if value == 0 || value < -1 {
		return -1
	}
	return value
}

func dedupWindow(window, maxAge time.Duration) time.Duration {
	if window != 0 {
		return window
	}
	if maxAge != 0 && maxAge < DuplicateWindow {
		return maxAge
	}
	return DuplicateWindow
}

func placement(tags []string) *jsapi.Placement {
	if len(tags) == 0 {
		return nil
	}
	return &jsapi.Placement{Tags: slices.Clone(tags)}
}

func normalizedPlacement(p *jsapi.Placement) *jsapi.Placement {
	if placementConstrainsNothing(p) {
		return nil
	}
	return p
}

func placementConstrainsNothing(p *jsapi.Placement) bool {
	if p == nil {
		return true
	}
	return p.Cluster == "" && len(p.Tags) == 0
}

func streamMatches(got, want jsapi.StreamConfig) bool {
	return sameStreamLimits(got, want) &&
		sameStreamFeatures(got, want) &&
		sameSubjects(got.Subjects, want.Subjects) &&
		samePlacement(got.Placement, want.Placement)
}

func sameStreamLimits(got, want jsapi.StreamConfig) bool {
	type limits struct {
		retention         jsapi.RetentionPolicy
		discard           jsapi.DiscardPolicy
		age, duplicates   time.Duration
		bytes, perSubject int64
		replicas          int
	}
	shape := func(cfg jsapi.StreamConfig) limits {
		return limits{cfg.Retention, cfg.Discard, cfg.MaxAge, cfg.Duplicates, cfg.MaxBytes, cfg.MaxMsgsPerSubject, cfg.Replicas}
	}
	return shape(got) == shape(want)
}

func sameStreamFeatures(got, want jsapi.StreamConfig) bool {
	return [4]bool{got.AllowAtomicPublish, got.AllowBatchPublish, got.AllowMsgSchedules, got.AllowMsgTTL} ==
		[4]bool{want.AllowAtomicPublish, want.AllowBatchPublish, want.AllowMsgSchedules, want.AllowMsgTTL}
}

func samePlacement(a, b *jsapi.Placement) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Cluster == b.Cluster && sameSubjects(a.Tags, b.Tags)
}

func sameSubjects(a, b []string) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}
