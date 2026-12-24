// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"strconv"

	"ItsBagelBot/pkg/valkey"
)

var lineLua = "local TTL_MS = " + strconv.FormatInt(lineTTL.Milliseconds(), 10) + `
local state, line, entries, playing, plays, boosts, names = unpack(KEYS)
local GROUP_MS = 4398046511104
local READ_BATCH = 1000
local function touch()
  for i = 1, #KEYS do redis.call('PEXPIRE', KEYS[i], TTL_MS) end
end
local function games_of(raw)
  local n, at = string.match(raw or '0|0', '^(%d+)|(%d+)$')
  return tonumber(n), tonumber(at)
end
local function played(member)
  return games_of(redis.call('HGET', plays, member))
end
local function finish(member, now)
  redis.call('HSET', plays, member, string.format('%d|%d', (played(member)), now))
end
local function position(member)
  local rank = redis.call('ZRANK', line, member)
  return rank and rank + 1 or 0
end
local function ordinary(member, tier, fair, now)
  if fair then tier = played(member) * 8 + tier end
  return tier * GROUP_MS + now
end
local function group(score)
  return math.floor(tonumber(score) / GROUP_MS)
end
local function keep(member, entry)
  redis.call('HSET', entries, member, entry)
  for _, name in ipairs(cjson.decode(entry).names or {}) do redis.call('HSET', names, name, member) end
end
local function forget(member)
  for _, name in ipairs(cjson.decode(redis.call('HGET', entries, member)).names or {}) do
    if redis.call('HGET', names, name) == member then redis.call('HDEL', names, name) end
  end
  redis.call('HDEL', entries, member)
end
local function each_row(members, add)
  for first = 1, #members, READ_BATCH do
    local last = math.min(first + READ_BATCH - 1, #members)
    local entry = redis.call('HMGET', entries, unpack(members, first, last))
    local games = redis.call('HMGET', plays, unpack(members, first, last))
    local boost = redis.call('HMGET', boosts, unpack(members, first, last))
    for i = 1, #entry do add({entry[i] or '', (games_of(games[i])), tonumber(boost[i] or 0)}) end
  end
end
`

var stateScript = valkey.NewScript(lineLua + `
redis.call('HSET', state, unpack(ARGV))
touch()
return 1
`)

var joinScript = valkey.NewScript(lineLua + `
local member, entry, noted, force, fair = unpack(ARGV, 1, 5)
local tier, now, size, max_games, rest = tonumber(ARGV[6]), tonumber(ARGV[7]), tonumber(ARGV[8]), tonumber(ARGV[9]), tonumber(ARGV[10])
local total = redis.call('ZCARD', line)
if redis.call('ZSCORE', playing, member) then return {2, 0, total, 0} end
local at = position(member)
if at > 0 then
  if noted == 'true' then
    local kept = cjson.decode(redis.call('HGET', entries, member))
    kept.note = cjson.decode(entry).note
    redis.call('HSET', entries, member, cjson.encode(kept))
  end
  return {1, at, total, 0}
end
local games, last = played(member)
if force ~= 'true' then
  local closes = tonumber(redis.call('HGET', state, 'closes_at') or 0)
  if redis.call('HGET', state, 'open') ~= '1' or (closes > 0 and closes <= now) then return {3, 0, total, 0} end
  if max_games > 0 and games >= max_games then return {5, 0, total, 0} end
  if rest > 0 and now - last < rest then return {6, 0, total, rest - (now - last)} end
  if size > 0 and total >= size then return {4, 0, total, 0} end
end
local boost = tonumber(redis.call('HGET', boosts, member) or 0)
local score = boost > 0 and now - boost * GROUP_MS or ordinary(member, tier, fair == 'true', now)
keep(member, entry)
redis.call('ZADD', line, score, member)
touch()
return {0, position(member), total + 1, 0}
`)

var boostScript = valkey.NewScript(lineLua + `
local member, now = ARGV[1], tonumber(ARGV[2])
local at, total = position(member), redis.call('ZCARD', line)
if at == 0 then return {1, 0, total, 0} end
local head = redis.call('ZRANGE', line, 0, 1, 'WITHSCORES')
local drawn = ARGV[3] == 'random' and group(head[2]) >= 0 and head[4] and group(head[4]) == group(head[2])
if at == 1 and not drawn then return {2, 1, total, 0} end
local boost = redis.call('HINCRBY', boosts, member, 1)
redis.call('ZADD', line, 'LT', now - boost * GROUP_MS, member)
touch()
return {0, position(member), total, boost}
`)

const callLua = `
local function call(member, now)
  redis.call('ZREM', line, member)
  redis.call('HDEL', boosts, member)
  redis.call('HSET', plays, member, string.format('%d|%d', played(member) + 1, now))
  redis.call('ZADD', playing, redis.call('ZCARD', playing), member)
  redis.call('HSET', state, 'called_at', now)
end
`

var nextScript = valkey.NewScript(lineLua + callLua + `
local count, order, rotate, seed, now = tonumber(ARGV[1]), ARGV[2], ARGV[3], ARGV[4], tonumber(ARGV[5])
math.randomseed(seed)
local function draw()
  local head = redis.call('ZRANGE', line, 0, 0, 'WITHSCORES')
  if #head == 0 then return nil end
  local top = group(head[2])
  if order ~= 'random' or top < 0 then return head[1] end
  local low, high = string.format('%.0f', top * GROUP_MS), string.format('(%.0f', (top + 1) * GROUP_MS)
  local offset = math.random(0, redis.call('ZCOUNT', line, low, high) - 1)
  return redis.call('ZRANGEBYSCORE', line, low, high, 'LIMIT', offset, 1)[1]
end
local finished = redis.call('ZRANGE', playing, 0, -1)
redis.call('DEL', playing)
for _, member in ipairs(finished) do finish(member, now) end
redis.call('HDEL', state, 'called_at')
local called = {}
local function fill()
  while #called < count do
    local member = draw()
    if not member then return end
    call(member, now)
    called[#called + 1] = member
  end
end
fill()
if rotate == 'true' then
  local tail = tonumber(redis.call('ZRANGE', line, -1, -1, 'WITHSCORES')[2] or 0)
  for i, member in ipairs(finished) do
    local tier = cjson.decode(redis.call('HGET', entries, member)).tier
    redis.call('ZADD', line, math.max(tail, ordinary(member, tier, order == 'fair', now)) + i, member)
  end
  fill()
else
  for _, member in ipairs(finished) do forget(member) end
end
touch()
local out = {redis.call('ZCARD', line)}
each_row(called, function(row) out[#out + 1] = row end)
return out
`)

var pickScript = valkey.NewScript(lineLua + callLua + `
local now, called = tonumber(ARGV[1]), {}
for i = 2, #ARGV do
  if position(ARGV[i]) > 0 then
    call(ARGV[i], now)
    called[#called + 1] = ARGV[i]
  end
end
touch()
local out = {redis.call('ZCARD', line)}
each_row(called, function(row) out[#out + 1] = row end)
return out
`)

var removeScript = valkey.NewScript(lineLua + `
local now, removed = tonumber(ARGV[1]), 0
for i = 2, #ARGV do
  local member = ARGV[i]
  local seated = redis.call('ZREM', playing, member)
  if seated == 1 then finish(member, now) end
  if redis.call('ZREM', line, member) + seated > 0 then
    forget(member)
    removed = removed + 1
  end
end
touch()
return removed
`)

var moveScript = valkey.NewScript(lineLua + `
local member, target = ARGV[1], tonumber(ARGV[2])
local from = redis.call('ZRANK', line, member)
if not from then return 0 end
local to = math.max(0, math.min(target, redis.call('ZCARD', line)) - 1)
touch()
if from == to then return to + 1 end
local function score_at(rank)
  return rank >= 0 and tonumber(redis.call('ZRANGE', line, rank, rank, 'WITHSCORES')[2]) or nil
end
local ahead = to > from and to or to - 1
local before, after = score_at(ahead), score_at(ahead + 1)
if not before then before = after - 2 end
local score = before + math.min((after or before + 2) - before, 2) / 2
if score > before and (not after or score < after) then
  redis.call('ZADD', line, string.format('%.17g', score), member)
  return to + 1
end
local low = math.min(from, to)
local slice = redis.call('ZRANGE', line, low, math.max(from, to), 'WITHSCORES')
local members, scores = {}, {}
for i = 1, #slice, 2 do
  members[#members + 1] = slice[i]
  scores[#scores + 1] = tonumber(slice[i + 1])
end
table.insert(members, to - low + 1, table.remove(members, from - low + 1))
for i, name in ipairs(members) do redis.call('ZADD', line, string.format('%.17g', scores[i]), name) end
return to + 1
`)

var shuffleScript = valkey.NewScript(lineLua + `
math.randomseed(ARGV[1])
local slice = redis.call('ZRANGEBYSCORE', line, 0, '+inf', 'WITHSCORES')
local count, first = #slice / 2, 1
for i = 1, count do
  if i == count or group(slice[2 * i + 2]) ~= group(slice[2 * i]) then
    for k = i, first + 1, -1 do
      local j = math.random(first, k)
      slice[2 * k - 1], slice[2 * j - 1] = slice[2 * j - 1], slice[2 * k - 1]
    end
    first = i + 1
  end
end
for i = 1, count do redis.call('ZADD', line, slice[2 * i], slice[2 * i - 1]) end
touch()
return count
`)

var clearScript = valkey.NewScript(lineLua + `
local seated = redis.call('ZRANGE', playing, 0, -1)
local kept = {}
for i, member in ipairs(seated) do kept[i] = redis.call('HGET', entries, member) end
redis.call('UNLINK', line, entries, names)
for i, member in ipairs(seated) do keep(member, kept[i]) end
touch()
return 1
`)

var startStreamScript = valkey.NewScript(lineLua + `
for _, member in ipairs(redis.call('ZRANGE', playing, 0, -1)) do forget(member) end
redis.call('DEL', playing, plays)
redis.call('HDEL', state, 'called_at')
return 1
`)

var findScript = valkey.NewScript(lineLua + `
local name, guest, spot = ARGV[1], ARGV[2], tonumber(ARGV[3])
local function present(member)
  return member and (redis.call('ZSCORE', line, member) or redis.call('ZSCORE', playing, member)) and member
end
local at_spot = spot > 0 and spot <= redis.call('ZCARD', line) and redis.call('ZRANGE', line, spot - 1, spot - 1)[1]
local member = at_spot or present(redis.call('HGET', names, name)) or present(guest)
local out = {}
each_row({member or nil}, function(row) out[1] = row end)
return out
`)

var snapshotScript = valkey.NewScript(lineLua + `
local function rows(key, last)
  local out = {}
  each_row(redis.call('ZRANGE', key, 0, last), function(row) out[#out + 1] = row end)
  return out
end
return {redis.call('HGETALL', state), redis.call('ZCARD', line), rows(playing, -1), rows(line, ARGV[1])}
`)
