// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"strconv"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

type WatchedDue struct {
	DueIndex
	Interval time.Duration
	Spacing  time.Duration
}

const serverMillis = `
local t = redis.call('TIME')
local now = t[1] * 1000 + math.floor(t[2] / 1000)
`

type PageLease struct {
	Channel   string
	Session   string
	Lifetime  time.Duration
	Heartbeat bool
}

func (p PageLease) Preview() string { return "preview:" + p.Channel + ":" + p.Session }

func (w WatchedDue) keys(id string) []string {
	return []string{w.Key, w.Key + ":watch:" + id, w.Key + ":pages:" + id}
}

var trackWatched = valkey_go.NewLuaScript(serverMillis + `
local state=redis.call('GET',KEYS[2])
local ttl=tonumber(ARGV[3])
if state=='live' then
 if ttl>0 then redis.call('ZADD',KEYS[1],'NX',now,ARGV[1]) end
 return state
end
redis.call('ZREMRANGEBYSCORE',KEYS[3],'-inf',now)
if ttl==0 then
 redis.call('ZREM',KEYS[3],ARGV[2])
 if redis.call('ZCARD',KEYS[3])==0 then
  redis.call('DEL',KEYS[2])
  redis.call('ZREM',KEYS[1],ARGV[1])
 end
 return ''
end
if ARGV[4]=='true' and not redis.call('ZSCORE',KEYS[3],ARGV[2]) then return '' end
if not state then
 state=ARGV[5]
 redis.call('ZADD',KEYS[1],now,ARGV[1])
end
redis.call('ZADD',KEYS[3],now+ttl,ARGV[2])
redis.call('PEXPIRE',KEYS[3],ttl)
redis.call('SET',KEYS[2],state,'PX',ttl)
return state`)

func (w WatchedDue) Track(ctx context.Context, client valkey_go.Client, page PageLease) (string, error) {
	args := []string{page.Channel, page.Session, strconv.FormatInt(page.Lifetime.Milliseconds(), 10), strconv.FormatBool(page.Heartbeat), page.Preview()}
	return trackWatched.Exec(ctx, client, w.keys(page.Channel), args).ToString()
}

var streamWatched = valkey_go.NewLuaScript(serverMillis + `
if tonumber(ARGV[2])==0 then
 redis.call('DEL',KEYS[2],KEYS[3])
 redis.call('ZREM',KEYS[1],ARGV[1])
 return 0
end
if redis.call('EXISTS',KEYS[2])==0 then redis.call('ZREM',KEYS[1],ARGV[1]) end
redis.call('SET',KEYS[2],'live','PX',ARGV[2])
redis.call('DEL',KEYS[3])
redis.call('ZADD',KEYS[1],'XX',now+tonumber(ARGV[3]),ARGV[1])
return 1`)

func (w WatchedDue) Stream(ctx context.Context, client valkey_go.Client, entry DueEntry) error {
	args := []string{entry.Member, strconv.FormatInt(entry.After.Milliseconds(), 10), strconv.FormatInt(w.Interval.Milliseconds(), 10)}
	return streamWatched.Exec(ctx, client, w.keys(entry.Member), args).Error()
}

func (w WatchedDue) Current(ctx context.Context, client valkey_go.Client, id string) (string, error) {
	state, _, err := ReadString(ctx, client, w.keys(id)[1])
	return state, err
}

var takeWatched = valkey_go.NewLuaScript(serverMillis + `
local wait = redis.call('PTTL', KEYS[2])
if wait > 0 then return {'',wait} end
local next = redis.call('ZRANGE',KEYS[1],0,0,'WITHSCORES')
if #next == 0 then return {'',1000} end
local delay = tonumber(next[2])-now
if delay > 0 then return {'',math.min(delay,1000)} end
local id = next[1]
if redis.call('EXISTS',KEYS[1]..':watch:'..id)==0 then
 redis.call('ZREM',KEYS[1],id)
 return {'',0}
end
redis.call('ZADD',KEYS[1],now+tonumber(ARGV[1]),id)
redis.call('SET',KEYS[2],'1','PX',ARGV[2])
return {id,tonumber(ARGV[2])}`)

func (w WatchedDue) Take(ctx context.Context, client valkey_go.Client) (string, time.Duration, error) {
	args := []string{strconv.FormatInt(w.Interval.Milliseconds(), 10), strconv.FormatInt(max(1, w.Spacing.Milliseconds()), 10)}
	reply, err := takeWatched.Exec(ctx, client, []string{w.Key, w.Key + ":pace"}, args).ToArray()
	if err != nil {
		return "", time.Second, err
	}
	member, err := reply[0].ToString()
	if err != nil {
		return "", time.Second, err
	}
	delay, err := reply[1].AsInt64()
	return member, time.Duration(delay) * time.Millisecond, err
}

type WatchedWake struct {
	Member string
	First  bool
}

func (w WatchedDue) Wake(ctx context.Context, client valkey_go.Client, wake WatchedWake) error {
	score := 1.0
	if wake.First {
		score = 0
	}
	return client.Do(ctx, client.B().Zadd().Key(w.Key).Xx().ScoreMember().ScoreMember(score, wake.Member).Build()).Error()
}

func (w WatchedDue) Watched(ctx context.Context, client valkey_go.Client) (int64, error) {
	return client.Do(ctx, client.B().Zcard().Key(w.Key).Build()).AsInt64()
}
