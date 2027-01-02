// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"ItsBagelBot/internal/analytics"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/overlays"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/codec"
)

type noticeRecord struct {
	metric  catalog.Metric
	seconds bool
	reach   bool
}

var noticeRecords = map[overlaysrpc.UsageEvent]noticeRecord{
	overlaysrpc.UsageOpened: {metric: catalog.OverlayOpens, reach: true},
	overlaysrpc.UsageActive: {metric: catalog.OverlaySeconds, seconds: true, reach: true},
	overlaysrpc.UsageClosed: {metric: catalog.OverlayCloses},
	overlaysrpc.UsageShown:  {metric: catalog.OverlayShows},
}

func (n noticeRecord) amount(notice overlaysrpc.UsageNotice) int64 {
	if n.seconds {
		return notice.Seconds
	}
	return 1
}

func (r *Overlays) SetAnalytics(rec *analytics.Recorder) { r.analytics = rec }

func UsageVariants() []string { return overlays.UsageVariants(starterKeys) }

func (r *Overlays) RecordUsage(_ string, notice overlaysrpc.UsageNotice) {
	record := noticeRecords[notice.Event]
	dims := notice.Dims()
	r.analytics.Add(record.metric, record.amount(notice), dims...)
	if record.reach {
		r.analytics.Distinct(catalog.OverlayChannels, notice.UserID, dims...)
	}
}

func (r *Overlays) recordInstall(metric catalog.Metric, document codec.RawMessage) {
	r.analytics.Count(metric, overlays.UsageOf(document, IsStarter).Dims()...)
}

func restyled(previous, next codec.RawMessage) bool {
	return overlays.UsageOf(previous, IsStarter) != overlays.UsageOf(next, IsStarter)
}
