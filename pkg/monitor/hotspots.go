// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package monitor

import (
	"bytes"
	"cmp"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	"github.com/google/pprof/profile"
	"go.uber.org/zap"
)

const (
	captureInterval = 15 * time.Minute
	cpuWindow       = 10 * time.Second
)

func captureLoop(log *zap.Logger, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-stop:
			return
		case <-timer.C:
			if err := captureProfiles(log, stop); err != nil {
				log.Warn("profile capture failed", zap.Error(err))
			}
			timer.Reset(captureInterval)
		}
	}
}

func captureProfiles(log *zap.Logger, stop <-chan struct{}) error {
	var data bytes.Buffer
	if err := pprof.StartCPUProfile(&data); err != nil {
		return err
	}
	timer := time.NewTimer(cpuWindow)
	defer timer.Stop()
	select {
	case <-stop:
		pprof.StopCPUProfile()
		return nil
	case <-timer.C:
		pprof.StopCPUProfile()
	}
	if err := reportHotspots(log, data.Bytes(), "cpu"); err != nil {
		return err
	}
	data.Reset()
	if err := pprof.Lookup("heap").WriteTo(&data, 0); err != nil {
		return err
	}
	return reportHotspots(log, data.Bytes(), "inuse_space")
}

type hotspot struct {
	site  string
	value int64
}

func sampleSite(sample *profile.Sample) string {
	for _, loc := range sample.Location {
		for _, line := range loc.Line {
			if line.Function == nil {
				continue
			}
			if strings.HasPrefix(line.Function.Name, "ItsBagelBot/") {
				name, _, _ := strings.Cut(line.Function.Name, "[")
				return name
			}
		}
	}
	return ""
}

func applicationSamples(p *profile.Profile, column int) []hotspot {
	totals := make(map[string]int64)
	for _, s := range p.Sample {
		totals[sampleSite(s)] += s.Value[column]
	}
	delete(totals, "")
	sites := make([]hotspot, 0, len(totals))
	for site, value := range totals {
		if value > 0 {
			sites = append(sites, hotspot{site, value})
		}
	}
	slices.SortFunc(sites, func(a, b hotspot) int {
		return cmp.Or(cmp.Compare(b.value, a.value), cmp.Compare(a.site, b.site))
	})
	return sites
}

func reportHotspots(log *zap.Logger, raw []byte, sampleType string) error {
	parsed, err := profile.ParseData(raw)
	if err != nil {
		return err
	}
	column := slices.IndexFunc(parsed.SampleType, func(t *profile.ValueType) bool { return t.Type == sampleType })
	if column < 0 {
		return nil
	}
	field := "cpu_ns"
	if sampleType == "inuse_space" {
		field = "heap_bytes"
	}
	sites := applicationSamples(parsed, column)
	for _, s := range sites[:min(len(sites), 10)] {
		log.Info("application hotspot", zap.String("profile_site", s.site), zap.Int64(field, s.value))
	}
	return nil
}
