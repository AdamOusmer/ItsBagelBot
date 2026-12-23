// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"slices"
	"strconv"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

// Keep arithmetic in decimal strings: Redis Lua numbers cannot represent all
// signed BIGINT values. All values are checked before any mutation or receipt.
const decimalLedgerPrelude = `
local function trim(s)
 s = string.gsub(s, '^0+', '')
 if s == '' then return '0' end
 return s
end
local function cmp(a, b)
 if #a ~= #b then return #a < #b and -1 or 1 end
 if a == b then return 0 end
 return a < b and -1 or 1
end
local function add(a, delta)
 local negative = string.sub(delta, 1, 1) == '-'
 local b = negative and string.sub(delta, 2) or delta
 if not string.match(a, '^%d+$') or not string.match(b, '^%d+$') then return nil end
 if #a <= 15 and #b <= 15 then
  local sum = tonumber(a) + (negative and -tonumber(b) or tonumber(b))
  if sum < 0 then return nil end
  return string.format('%.0f', sum)
 end
 a, b = trim(a), trim(b)
 if negative and cmp(a,b) < 0 then return nil end
 local out, carry, j = '', 0, #b
 for i = #a, 1, -1 do
  local x = tonumber(string.sub(a,i,i))
  local y = j > 0 and tonumber(string.sub(b,j,j)) or 0
  local digit
  if negative then
   digit = x-y-carry
   carry = digit < 0 and 1 or 0
   if digit < 0 then digit = digit+10 end
  else
   digit = x+y+carry
   carry = math.floor(digit/10)
   digit = digit%10
  end
  out = tostring(digit)..out
  j = j-1
 end
 while j > 0 do
  local digit = tonumber(string.sub(b,j,j))+carry
  carry = math.floor(digit/10)
  out = tostring(digit%10)..out
  j = j-1
 end
 if carry > 0 then out = tostring(carry)..out end
 out = trim(out)
 if cmp(out,'9223372036854775807') > 0 then return nil end
 return out
end
local function memberIndex(key)
 return 'ctr:board-member:v2:'..string.sub(key,#'ctr:board:v2:'+1)
end
local function boardMember(value, user)
 return string.rep('0',19-#value)..value..':'..user
end
local function validateBoard(key, user)
 local members = memberIndex(key)
 redis.call('ZCARD',key)
 return {key = key, members = members, user = user, old = redis.call('HGET',members,user)}
end
local function board(at, value)
 local member = boardMember(value,at.user)
 if at.old then redis.call('ZREM',at.key,at.old) end
 redis.call('ZADD',at.key,0,member)
 redis.call('HSET',at.members,at.user,member)
end
`

// Everything is read and checked before the first write, so a wrong key type changes nothing.
var decimalLedgerApplyScript = NewScript(decimalLedgerPrelude + `
local entries = tonumber(ARGV[2])
local function plan(live, seen, admission, stored, first, last)
 if redis.call('EXISTS',seen) == 1 then return 1 end
 local read = {'seeded_at'}
 for i = first, last, 3 do read[#read+1] = ARGV[i] end
 local current = redis.pcall('HMGET',live,unpack(read))
 if current.err then return current end
 if not current[1] then
  if redis.call('HGET',admission,'deleted') == '1' then return 1 end
  return 2
 end
 if tonumber(stored) < tonumber(current[1]) then return 1 end
 local write = {}
 for n = 2, #read do
  local total = add(current[n] or '0',ARGV[first+3*(n-2)+1])
  if not total then return redis.error_reply('counter outside signed BIGINT range') end
  write[#write+1] = read[n]
  write[#write+1] = total
 end
 return 0, write
end
local boards = {}
for k = 3*entries+1, #KEYS do
 boards[#boards+1] = {key = KEYS[k], members = memberIndex(KEYS[k]), users = {}, totals = {}}
end
local results, accepted, pos = {}, {}, 3
for n = 1, entries do
 local user, first = ARGV[pos], pos+3
 local last = first+3*tonumber(ARGV[pos+2])-1
 local outcome, write = plan(KEYS[3*n-2],KEYS[3*n-1],KEYS[3*n],ARGV[pos+1],first,last)
 results[n] = outcome
 if write then
  accepted[#accepted+1] = {live = KEYS[3*n-2], seen = KEYS[3*n-1], write = write}
  for i = first, last, 3 do
   local at = boards[tonumber(ARGV[i+2])]
   if at then
    at.users[#at.users+1] = user
    at.totals[#at.totals+1] = write[2*((i-first)/3+1)]
   end
  end
 end
 pos = last+1
end
for _, at in ipairs(boards) do
 redis.call('ZCARD',at.key)
 if #at.users > 0 then at.old = redis.call('HMGET',at.members,unpack(at.users)) end
end
for _, entry in ipairs(accepted) do
 redis.call('SET',entry.seen,'1','EX',ARGV[1])
 redis.call('HSET',entry.live,unpack(entry.write))
end
for _, at in ipairs(boards) do
 local stale, ranks, index = {}, {}, {}
 for n, user in ipairs(at.users) do
  if at.old[n] then stale[#stale+1] = at.old[n] end
  local member = boardMember(at.totals[n],user)
  ranks[#ranks+1] = 0
  ranks[#ranks+1] = member
  index[#index+1] = user
  index[#index+1] = member
 end
 if #stale > 0 then redis.call('ZREM',at.key,unpack(stale)) end
 if #ranks > 0 then
  redis.call('ZADD',at.key,unpack(ranks))
  redis.call('HSET',at.members,unpack(index))
 end
end
return results`)

var decimalLedgerSeedScript = NewScript(decimalLedgerPrelude + `
if redis.call('HGET',KEYS[2],'deleted') == '1' then return 0 end
if redis.call('HEXISTS', KEYS[1], 'seeded_at') == 1 then return 0 end
local boards = {}
for k = 3, #KEYS do boards[k-2] = validateBoard(KEYS[k],ARGV[1]) end
local i = 3
local n = 0
while ARGV[i] do
  redis.call('HSET', KEYS[1], ARGV[i], ARGV[i + 1])
  n = n + 1
  if boards[n] then board(boards[n],ARGV[i+1]) end
  i = i + 2
end
redis.call('HSET', KEYS[1], 'seeded_at', ARGV[2])
return 1`)

var decimalLedgerSeedBoardScript = valkey_go.NewLuaScript(decimalLedgerPrelude + `
local i = 1
while ARGV[i] do
 local at = validateBoard(KEYS[1],ARGV[i])
 if at.old then
  redis.call('ZADD',KEYS[1],'NX',0,at.old)
 else
  board(at,ARGV[i+1])
 end
 i = i+2
end
redis.call('SET',KEYS[3],'1')
return 1`)

// Read and validate every board before removing anything; a type error must
// not leave the hash and leaderboard indexes only partly deleted.
var decimalLedgerDeleteScript = valkey_go.NewLuaScript(`
local members = {}
for i = 2, #KEYS, 2 do
 members[i] = redis.call('HGET',KEYS[i+1],ARGV[1])
 redis.call('ZCARD',KEYS[i])
end
for i = 2, #KEYS, 2 do
 if members[i] then redis.call('ZREM',KEYS[i],members[i]) end
 redis.call('HDEL',KEYS[i+1],ARGV[1])
end
redis.call('DEL',KEYS[1])
return 1`)

const ledgerEntriesPerScript = 8

type LedgerField struct {
	Name  string
	Delta int64
	Board string
}

// LedgerEntry counts one delivery for one user. A call must not repeat a Key.
type LedgerEntry struct {
	Key       string
	Receipt   string
	Admission string
	User      string
	StoredAt  int64
	Fields    []LedgerField
}

type LedgerResult struct {
	Outcome int64
	Err     error
}

func ApplyDecimalLedger(ctx context.Context, client valkey_go.Client, receiptTTL time.Duration, entries []LedgerEntry) []LedgerResult {
	results := make([]LedgerResult, 0, len(entries))
	for batch := range slices.Chunk(entries, ledgerEntriesPerScript) {
		results = append(results, applyLedgerBatch(ctx, client, receiptTTL, batch)...)
	}
	return results
}

func applyLedgerBatch(ctx context.Context, client valkey_go.Client, receiptTTL time.Duration, batch []LedgerEntry) []LedgerResult {
	results := make([]LedgerResult, len(batch))
	keys, args := ledgerCall(receiptTTL, batch)
	replies, err := decimalLedgerApplyScript.Exec(ctx, client, keys, args).ToArray()
	for i := range results {
		if err != nil {
			results[i].Err = err
			continue
		}
		results[i].Outcome, results[i].Err = replies[i].AsInt64()
	}
	return results
}

func ledgerCall(receiptTTL time.Duration, batch []LedgerEntry) (keys, args []string) {
	var boards []string
	args = []string{strconv.Itoa(int(receiptTTL.Seconds())), strconv.Itoa(len(batch))}
	for _, entry := range batch {
		keys = append(keys, entry.Key, entry.Receipt, entry.Admission)
		args = append(args, entry.User, strconv.FormatInt(entry.StoredAt, 10), strconv.Itoa(len(entry.Fields)))
		for _, field := range entry.Fields {
			position := 0
			if field.Board != "" {
				boards, position = boardPosition(boards, field.Board)
			}
			args = append(args, field.Name, strconv.FormatInt(field.Delta, 10), strconv.Itoa(position))
		}
	}
	return append(keys, boards...), args
}

func boardPosition(boards []string, key string) ([]string, int) {
	if at := slices.Index(boards, key); at >= 0 {
		return boards, at + 1
	}
	return append(boards, key), len(boards) + 1
}

func RunDecimalLedgerSeeds(ctx context.Context, client valkey_go.Client, calls []ScriptCall) error {
	for i := range calls {
		calls[i].Script = decimalLedgerSeedScript
	}
	return firstError(RunScripts(ctx, client, calls))
}

// RunDecimalLedgerSeedBoard runs the one-time leaderboard seed script.
func RunDecimalLedgerSeedBoard(ctx context.Context, client valkey_go.Client, keys, args []string) valkey_go.ValkeyResult {
	return decimalLedgerSeedBoardScript.Exec(ctx, client, keys, args)
}

// RunDecimalLedgerDelete runs the decimal-counter and leaderboard deletion script.
func RunDecimalLedgerDelete(ctx context.Context, client valkey_go.Client, keys, args []string) valkey_go.ValkeyResult {
	return decimalLedgerDeleteScript.Exec(ctx, client, keys, args)
}
