// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/pkg/codec"

	valkey_go "github.com/valkey-io/valkey-go"
)

const songQueueDocPrefix = "songqueue:v2:doc:"

type SongSettlement struct {
	RewardID     string `json:"reward_id"`
	RedemptionID string `json:"redemption_id"`
	Fulfill      bool   `json:"fulfill"`
}

type SongQueueEntry struct {
	Reward        *SongSettlement `json:"reward,omitempty"`
	OnlineOnly    bool            `json:"online_only,omitempty"`
	SkipUntil     int64           `json:"skip_until,omitempty"`
	InFlight      bool            `json:"in_flight,omitempty"`
	CancelRetry   bool            `json:"cancel_retry,omitempty"`
	PlayingAt     int64           `json:"playing_at,omitempty"`
	CompletedAt   int64           `json:"completed_at,omitempty"`
	Repeat        bool            `json:"repeat,omitempty"`
	RepeatAfterMS int64           `json:"repeat_after_ms,omitempty"`
	SentAt        int64           `json:"sent_at,omitempty"`
	Unverified    bool            `json:"unverified,omitempty"`
	MissingAt     int64           `json:"missing_at,omitempty"`
	Listed        bool            `json:"listed,omitempty"`
	Resent        bool            `json:"resent,omitempty"`
	RequestID     string          `json:"request_id,omitempty"`
	TrackID       string          `json:"tid"`
	Title         string          `json:"title"`
	Artists       []string        `json:"artists,omitempty"`
	DurationMS    int64           `json:"dur"`
	ArtworkURL    string          `json:"art,omitempty"`
	URL           string          `json:"url,omitempty"`
	RequesterID   string          `json:"req_id"`
	RequesterName string          `json:"req_name"`
	EnqueuedAt    int64           `json:"at"`
	Position      int             `json:"-"`
}

type SongQueueDoc struct {
	Settlements   []SongSettlement `json:"settlements,omitempty"`
	ChangingUntil int64            `json:"changing_until,omitempty"`
	Waiting       []SongQueueEntry `json:"waiting,omitempty"`
	Current       *SongQueueEntry  `json:"current,omitempty"`
	Up            []SongQueueEntry `json:"up,omitempty"`
}

func SongQueueDocument(broadcasterID string) CASDocument {
	return CASDocument{Key: songQueueDocPrefix + broadcasterID}
}

func ReadSongQueueDoc(ctx context.Context, client valkey_go.Client, broadcasterID string) (SongQueueDoc, error) {
	return readSongDoc(ctx, client, SongQueueDocument(broadcasterID))
}

func ReadLegacySongs(ctx context.Context, client valkey_go.Client, id string) (SongQueueDoc, error) {
	return readSongDoc(ctx, client, CASDocument{Key: "songqueue:doc:" + id})
}

func readSongDoc(ctx context.Context, client valkey_go.Client, docKey CASDocument) (SongQueueDoc, error) {
	raw, err := docKey.Read(ctx, client)
	if err != nil || raw == "" {
		return SongQueueDoc{}, err
	}
	var doc SongQueueDoc
	err = codec.UnmarshalFromString(raw, &doc)
	return doc, err
}

type SongQueueSelection struct {
	IDs []string
}

func SongRequestID(entry SongQueueEntry) string {
	if entry.Unverified {
		return "review-" + entry.RequestID + "-" + strconv.FormatInt(entry.SentAt, 10)
	}
	if entry.RequestID != "" {
		return entry.RequestID
	}
	id := sha256.Sum256([]byte(entry.TrackID + "|" + entry.RequesterID + "|" + strconv.FormatInt(entry.EnqueuedAt, 10)))
	return hex.EncodeToString(id[:16])
}

func (doc SongQueueDoc) Empty() bool {
	return doc.Current == nil && len(doc.Up)+len(doc.Waiting)+len(doc.Settlements) == 0 && doc.ChangingUntil == 0
}

func (e SongQueueEntry) NeedsReview(now int64) bool {
	return e.Unverified && now-max(e.SentAt, e.CompletedAt/1_000_000) >= (30*time.Second).Milliseconds()
}

func RemoveSongRequests(ctx context.Context, client valkey_go.Client, broadcasterID string, selection SongQueueSelection) (int, error) {
	selected := make(map[string]bool, len(selection.IDs))
	for _, id := range selection.IDs {
		selected[id] = true
	}
	doc := SongQueueDocument(broadcasterID)

	var removed int
	err := doc.editSongs(ctx, client, func(queue *SongQueueDoc, _ *SongQueueChange) (bool, error) {
		if queue.ChangingUntil > time.Now().UnixMilli() {
			return false, ErrSongPlaybackChanged
		}
		before := len(queue.Waiting) + len(queue.Up)
		now := time.Now().UnixMilli()
		queue.Up = slices.DeleteFunc(queue.Up, func(e SongQueueEntry) bool { return e.NeedsReview(now) && queue.removeSelected(e, selected) })
		queue.Waiting = slices.DeleteFunc(queue.Waiting, func(e SongQueueEntry) bool { return queue.removeSelected(e, selected) })
		removed = before - len(queue.Waiting) - len(queue.Up)
		if removed != len(selection.IDs) {
			removed = 0
		}
		return removed > 0, nil
	})
	return removed, err
}

func (d CASDocument) editSongs(ctx context.Context, client valkey_go.Client, edit func(*SongQueueDoc, *SongQueueChange) (bool, error)) error {
	var change SongQueueChange
	return updateDocument(ctx, client, func(raw string) (string, error) {
		var queue SongQueueDoc
		if raw != "" {
			if err := codec.UnmarshalFromString(raw, &queue); err != nil {
				return "", err
			}
		}
		change = SongQueueChange{Before: raw, Wake: true, Pending: queue.PendingSkip()}
		changed, err := edit(&queue, &change)
		if err != nil || !changed {
			return raw, err
		}
		change.Remaining = queue.PendingSkip()
		change.Persist = len(queue.Settlements) > 0
		if queue.Empty() {
			return "", nil
		}
		return codec.MarshalToString(queue)
	}, documentIO{d.Read, func(ctx context.Context, client valkey_go.Client, _, next string) (bool, error) {
		change.After = next
		return d.SwapSongs(ctx, client, change)
	}})
}

const SongWatchDue = "songwatch:v2:due"
const SongWatchWake = "songwatch:v2:wake"

func (doc SongQueueDoc) Upcoming() []SongQueueEntry {
	return slices.Concat(doc.Up, doc.Waiting)
}

type SongQueueChange struct {
	detachLegacy       bool
	Before, After      string
	Pending, Remaining SongSkip
	Wake, Persist      bool
}

var swapSongsScript = valkey_go.NewLuaScript(`
local raw=redis.call('GET',KEYS[1]) or ''
if raw~=ARGV[1] then return 0 end
if ARGV[4]~='' then redis.call('ZADD',KEYS[2],0,ARGV[4]) end
if ARGV[2]=='' then
 redis.call('DEL',KEYS[1])
elseif ARGV[3]=='persist' then
 redis.call('SET',KEYS[1],ARGV[2])
elseif ARGV[3]=='0' then
 redis.call('SET',KEYS[1],ARGV[2],'KEEPTTL')
else
 redis.call('SET',KEYS[1],ARGV[2],'PX',ARGV[3])
end
if ARGV[4]~='' then redis.pcall('PUBLISH',ARGV[5],ARGV[4]) end
if KEYS[3] then redis.call('DEL',KEYS[3]) end
if ARGV[6]~="" then redis.pcall('PUBLISH',ARGV[6],ARGV[7]) end
return 1`)

func (d CASDocument) SwapSongs(ctx context.Context, client valkey_go.Client, change SongQueueChange) (bool, error) {
	if change.Before == change.After {
		return true, nil
	}
	channel := ""
	if change.Wake && change.After != "" {
		channel = strings.TrimPrefix(d.Key, songQueueDocPrefix)
	}
	ttl := strconv.FormatInt(d.TTL.Milliseconds(), 10)
	if change.Persist {
		ttl = "persist"
	}
	args := []string{change.Before, change.After, ttl, channel, SongWatchWake, "", ""}
	if skip := change.Pending; skip != change.Remaining && skip.until > time.Now().UnixMilli() {
		args[5], args[6] = songSkipChannel, skip.key(d)
	}
	keys := []string{d.Key, SongWatchDue}
	if change.detachLegacy {
		keys = append(keys, "songqueue:doc:"+strings.TrimPrefix(d.Key, songQueueDocPrefix))
	}
	changed, err := swapSongsScript.Exec(ctx, client, keys, args).AsInt64()
	return changed == 1, err
}

var migrateSongScript = valkey_go.NewLuaScript(`
if redis.call("EXISTS",KEYS[1]) == 0 and redis.call("EXISTS",KEYS[2]) == 1 then
  redis.call("RENAME",KEYS[2],KEYS[1])
  redis.call("ZADD",KEYS[3],0,ARGV[1])
end
return {redis.call("GET",KEYS[1]) or "",redis.call("GET",KEYS[2]) or ""}`)

var combineSongs = valkey_go.NewLuaScript(`
if redis.call("GET",KEYS[1])~=ARGV[1] or redis.call("GET",KEYS[2])~=ARGV[2] then return 0 end
redis.call("SET",KEYS[1],ARGV[3],"KEEPTTL")
redis.call("DEL",KEYS[2])
redis.call("ZADD",KEYS[3],0,ARGV[4])
return 1`)

func HasLegacySong(ctx context.Context, client valkey_go.Client, id, track string) (bool, error) {
	q, err := ReadLegacySongs(ctx, client, id)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(q.Up, func(e SongQueueEntry) bool { return e.TrackID == track }), nil
}

func (d CASDocument) MigrateSongs(ctx context.Context, client valkey_go.Client) (string, error) {
	id := strings.TrimPrefix(d.Key, songQueueDocPrefix)
	keys := []string{d.Key, "songqueue:doc:" + id, SongWatchDue}
	for ctx.Err() == nil {
		pair, err := migrateSongScript.Exec(ctx, client, keys, []string{id}).AsStrSlice()
		if err != nil {
			return "", err
		}
		if pair[1] == "" {
			return pair[0], nil
		}
		merged, err := mergeDelivered(pair)
		if err != nil || merged == "" {
			return pair[0], err
		}
		ok, err := combineSongs.Exec(ctx, client, keys, []string{pair[0], pair[1], merged, id}).AsInt64()
		if err != nil || ok == 1 {
			return merged, err
		}
	}
	return "", ctx.Err()
}

func mergeDelivered(pair []string) (string, error) {
	var docs [2]SongQueueDoc
	for i, raw := range pair {
		if err := codec.Unmarshal([]byte(raw), &docs[i]); err != nil {
			return "", err
		}
	}
	q, old := docs[0], docs[1]
	if len(q.Up) > 0 && q.Up[0].InFlight {
		return "", nil
	}
	q.mergeLegacy(old)
	return codec.MarshalToString(q)
}

func (q *SongQueueDoc) mergeLegacy(old SongQueueDoc) {
	if q.Current == nil {
		q.Current = old.Current
	}
	seen := map[string]bool{}
	if q.Current != nil {
		seen[SongRequestID(*q.Current)] = true
	}
	for _, e := range q.Upcoming() {
		seen[SongRequestID(e)] = true
	}
	var missing []SongQueueEntry
	for _, e := range old.Up {
		id := SongRequestID(e)
		if !seen[id] {
			missing = append(missing, e)
			seen[id] = true
		}
	}
	firstNew := slices.IndexFunc(q.Up, func(e SongQueueEntry) bool { return e.RequestID != "" || e.SentAt > 0 })
	if firstNew < 0 {
		firstNew = len(q.Up)
	}
	q.Up = slices.Insert(q.Up, firstNew, missing...)
}

func (d *SongQueueDoc) Settle(entry *SongQueueEntry, delivered bool) {
	if entry.Reward == nil {
		return
	}
	settlement := *entry.Reward
	settlement.Fulfill = delivered
	d.Settlements = append(d.Settlements, settlement)
	entry.Reward = nil
}

func (d *SongQueueDoc) removeSelected(entry SongQueueEntry, selected map[string]bool) bool {
	if !selected[SongRequestID(entry)] {
		return false
	}
	d.Settle(&entry, false)
	return true
}

func (d *SongQueueDoc) CancelWaiting() {
	for i := range d.Waiting {
		d.Settle(&d.Waiting[i], false)
	}
	d.Waiting = nil
	if len(d.Up) > 0 {
		d.Up[0].CancelRetry = true
	}
}

var moveSongWatch = valkey_go.NewLuaScript(`
if redis.call("ZREM",KEYS[1],ARGV[1])==1 then
 redis.call("ZADD",KEYS[2],"LT",0,ARGV[1])
end
return 1`)

func MigrateSongWatches(ctx context.Context, client valkey_go.Client, batch int) error {
	const legacy = "songwatch:due"
	for ctx.Err() == nil {
		ids, err := ZRangeByIndex(ctx, client, RankRange{Key: legacy, Stop: int64(batch) - 1})
		if err != nil || len(ids) == 0 {
			return err
		}
		if err := moveSongBatch(ctx, client, ids); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func moveSongBatch(ctx context.Context, client valkey_go.Client, ids []string) error {
	for _, id := range ids {
		if err := moveWatch(ctx, client, id); err != nil {
			return err
		}
	}
	return nil
}

func moveWatch(ctx context.Context, client valkey_go.Client, id string) error {
	if _, err := SongQueueDocument(id).MigrateSongs(ctx, client); err != nil {
		return err
	}
	return moveSongWatch.Exec(ctx, client, []string{"songwatch:due", SongWatchDue}, []string{id}).Error()
}
