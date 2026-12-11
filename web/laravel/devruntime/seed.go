//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"context"
	"log"
	"strconv"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"

	"ItsBagelBot/internal/activity"
	"ItsBagelBot/internal/chatvolume"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/codec"
	pkgvalkey "ItsBagelBot/pkg/valkey"
)

const (
	seedTimeout   = 10 * time.Second
	seedQueueTTL  = 24 * time.Hour
	seedSongTTL   = 24 * time.Hour
	queueStep     = 4 * time.Second
	botScopeBoard = 0
)

type channelTraffic struct {
	id             uint64
	messages, evts int64
}

var publicChannels = []channelTraffic{
	{11, 41882301, 68004112}, {12, 28100774, 45930615}, {13, 19774003, 31006884}, {14, 12440918, 20118733},
	{15, 8902551, 15772400}, {16, 6113204, 10884009}, {17, 4502886, 7990115}, {18, 3118440, 5442007},
	{19, 2004119, 3871552}, {20, 1442007, 2660884},
}

var queueLogins = []string{
	"crumbcatcher", "toastedtomato", "sesame_sam", "lox_and_load", "pixelpretzel", "nightowl_nox",
	"cream_cheese_kid", "everythingbagel",
}

var songTitles = []struct{ title, artist, requester, trackID string }{
	{"Mr. Brightside", "The Killers", "crumbcatcher", "003vvx7Niy0yvhvHt4a68B"},
	{"Human", "The Killers", "toastedtomato", ""},
	{"Somebody Told Me", "The Killers", "sesame_sam", ""},
}

func demoTrackID(index int, trackID string) string {
	if trackID != "" {
		return trackID
	}
	return "demo-" + strconv.Itoa(index+1)
}

var chatBuckets = []int{
	18, 26, 22, 39, 33, 48, 42, 61, 55, 74, 66, 81, 58, 92, 74, 108, 82, 90, 64,
	78, 96, 68, 88, 56, 74, 50, 66, 40, 56, 46, 42,
}

var chatCommandTicks = []int{3, 7, 9, 13, 15, 16, 20, 22, 25, 28}

var activityRows = []struct {
	kind       activity.Kind
	text, meta string
	ms         int
}{
	{activity.KindCommand, "!bagel answered @novaburst", "41ms", 41},
	{activity.KindAutomod, "timeout 10m @linkspam_99 · link", "floor 0.94", 0},
	{activity.KindTimer, "socials posted to chat", "every 25m", 0},
	{activity.KindCommand, "!deaths incremented → 14", "33ms", 33},
	{activity.KindReward, "Bagel Rain redeemed by @kettle", "500 pts", 0},
	{activity.KindEvent, "new follower @gremlin_dev · shoutout sent", "ok", 0},
	{activity.KindQueue, "Mount Kimbie - Made to Stray queued by @vex", "#4", 0},
	{activity.KindCommand, "!uptime answered @mods", "12ms", 12},
	{activity.KindLoyalty, "412 watchers earned 5 points", "tick", 0},
}

var publicChannelNames = []string{"bagelwatch", "nightcrust", "sourdoughgg", "poppyseed_tv", "everythingbagel", "lox_and_key", "schmear_tactics", "toastmodern", "proofingroom", "crumbcam"}

func feedBoard() object {
	entries := make([]object, 0, len(publicChannels))
	var total int64
	for index, channel := range publicChannels {
		count := int64(9144 - index*900)
		total += count
		entries = append(entries, object{"broadcaster_id": channel.id, "name": publicChannelNames[index], "count": strconv.FormatInt(count, 10)})
	}
	return object{"entries": entries, "total": strconv.FormatInt(total, 10), "ranked": 57}
}

func connectValkey(addr, password string) (valkey_go.Client, bool) {
	if addr == "" {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), seedTimeout)
	defer cancel()
	client, err := pkgvalkey.NewClient(addr, password)
	if err != nil {
		return nil, false
	}
	if pkgvalkey.Ping(ctx, client) != nil {
		client.Close()
		return nil, false
	}
	return client, true
}

func seedValkey(client valkey_go.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), seedTimeout)
	defer cancel()
	for name, seed := range map[string]func(context.Context, valkey_go.Client) error{
		"overview counters": seedStreamCounters,
		"activity feed":     seedActivity,
		"chat volume":       seedChatVolume,
		"public queue":      seedQueue,
		"song queue":        seedSongQueue,
		"public boards":     seedPublicBoards,
	} {
		if err := seed(ctx, client); err != nil {
			log.Printf("dev runtime: seed %s: %v", name, err)
		}
	}
}

func ownerNumber() uint64 {
	id, _ := strconv.ParseUint(ownerID, 10, 64)
	return id
}

func seedStreamCounters(ctx context.Context, client valkey_go.Client) error {
	store := projection.NewStore(client)
	if err := store.SetStreamCounterBaseline(ctx, ownerID, projection.StreamCounters{}); err != nil {
		return err
	}
	return store.SeedLiveCounters(ctx, ownerNumber(), []projection.CounterValue{
		{Name: data.CounterMessagesProcessed, Value: 9412},
		{Name: data.CounterCommandsAnswered, Value: 148},
		{Name: data.CounterModActionsTaken, Value: 7},
	}, time.Now())
}

func seedActivity(ctx context.Context, client valkey_go.Client) error {
	store := activity.NewStore(client)
	if feed, err := store.Read(ctx, ownerID); err != nil || len(feed.Rows) > 0 {
		return err
	}
	now := time.Now()
	for index := len(activityRows) - 1; index >= 0; index-- {
		row := activityRows[index]
		store.Emit(ctx, ownerID, activity.Row{Kind: row.kind, Text: row.text, Meta: row.meta, At: now.Add(-time.Duration(index) * 37 * time.Second), DurationMS: row.ms})
	}
	return nil
}

func seedChatVolume(ctx context.Context, client valkey_go.Client) error {
	store := chatvolume.New(client, zap.NewNop())
	if existing, err := store.Read(ctx, ownerNumber(), time.Now()); err != nil || existing.Peak > 0 {
		return err
	}
	now := time.Now()
	last := len(chatBuckets) - 1
	for index, count := range chatBuckets {
		at := now.Add(-time.Duration(last-index) * time.Minute)
		ticked := containsInt(chatCommandTicks, index)
		for message := range count {
			store.Observe(chatvolume.Event{BroadcasterID: ownerNumber(), Type: "channel.chat.message", At: at, Handled: ticked && message == 0})
		}
	}
	return nil
}

func containsInt(values []int, wanted int) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func seedQueue(ctx context.Context, client valkey_go.Client) error {
	line := pkgvalkey.ChannelQueue(ownerID)
	if err := line.SetOpen(ctx, client, seedQueueTTL); err != nil {
		return err
	}
	now := time.Now()
	for index, login := range queueLogins {
		at := now.Add(-time.Duration(len(queueLogins)-index) * queueStep)
		if _, _, _, err := line.Join(ctx, client, pkgvalkey.QueueEntry{Member: login, At: at, TTL: seedQueueTTL}); err != nil {
			return err
		}
	}
	return nil
}

func seedSongQueue(ctx context.Context, client valkey_go.Client) error {
	now := time.Now()
	doc := pkgvalkey.SongQueueDoc{}
	for index, song := range songTitles {
		entry := pkgvalkey.SongQueueEntry{
			TrackID: demoTrackID(index, song.trackID), Title: song.title, Artists: []string{song.artist}, DurationMS: 200000,
			RequesterID: strconv.Itoa(501 + index), RequesterName: song.requester, EnqueuedAt: now.Add(-time.Duration(len(songTitles)-index) * time.Minute).UnixMilli(),
		}
		if index == 0 {
			doc.Current = &entry
			continue
		}
		doc.Up = append(doc.Up, entry)
	}
	raw, err := codec.Marshal(doc)
	if err != nil {
		return err
	}
	document := pkgvalkey.CASDocument{Key: pkgvalkey.SongQueueDocument(ownerID).Key, TTL: seedSongTTL}
	return document.Update(ctx, client, func(string) (string, error) { return string(raw), nil })
}

func seedPublicBoards(ctx context.Context, client valkey_go.Client) error {
	store := projection.NewStore(client)
	var totalMessages, totalEvents int64
	for _, channel := range publicChannels {
		totalMessages += channel.messages
		totalEvents += channel.evts
		values := []projection.CounterValue{
			{Name: data.CounterMessagesProcessed, Value: channel.messages, Board: true},
			{Name: data.CounterEventsProcessed, Value: channel.evts, Board: true},
		}
		if err := store.SeedLiveCounters(ctx, channel.id, values, time.Now()); err != nil {
			return err
		}
	}
	return store.SeedLiveCounters(ctx, botScopeBoard, []projection.CounterValue{
		{Name: data.CounterMessagesProcessed, Value: 1508000000 + totalMessages},
		{Name: data.CounterEventsProcessed, Value: 2430000000 + totalEvents},
	}, time.Now())
}
