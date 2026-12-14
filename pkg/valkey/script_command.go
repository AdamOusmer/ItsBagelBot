// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

// Lua numbers lose adjacent IDs above 2^53. Keep IDs, revisions and use counts as decimal strings.
const commandState = `
local key = KEYS[1]
local function get(field)
  return redis.call('HGET', key, field)
end
local function newer(a,b)
  return #a > #b or (#a == #b and a > b)
end
local function maximum(a,b)
  if newer(a,b) then return a end
  return b
end
local function stamp(id)
  return string.match(get('cmdid:' .. id) or '0:0:', '^(%d+):(%d+):(.*)$')
end
local function identity(raw)
  return raw and string.match(raw,'"command_id"%s*:%s*(%d+)') or '0'
end
local function uses(raw)
  return raw and string.match(raw,'"uses"%s*:%s*"?(%d+)') or '0'
end
local function merge(raw,count)
  if not newer(count,uses(raw)) then return raw end
  local pair = '"uses":"' .. count .. '"'
  local updated,n = string.gsub(raw,'"uses"%s*:%s*"?%d+"?',pair,1)
  if n == 0 then return string.sub(raw,1,-2) .. ',' .. pair .. '}' end
  return updated
end
local function aliases(raw)
  if not raw then return {} end
  local list = cjson.decode(raw).aliases
  if type(list) == 'table' then return list end
  return {}
end
local function slot(name)
  return get('cmdslot:' .. name) or '0'
end
local function aliasPosition(name)
  return get('cmdaliaspos:' .. name) or '0'
end
local function install(name,raw,seq)
  redis.call('HSET',key,'command:' .. name,raw)
  for _,alias in ipairs(aliases(raw)) do
    local label = string.lower(alias)
    if not newer(aliasPosition(label),seq) then
      redis.call('HSET',key,'cmdalias:' .. label,name,'cmdaliaspos:' .. label,seq)
    end
  end
end
local function expire(ttl)
  redis.call('EXPIRE',key,ttl,'NX')
  redis.call('EXPIRE',key,ttl,'GT')
  return 1
end
if redis.call('HGET',KEYS[2],'deleted') == '1' then return 0 end
local instance = redis.call('HGET',KEYS[2],'instance') or get('account_created_at')
local function belongs(epoch,created,deleting)
  if not instance or instance == '0' then return true end
  if epoch and epoch ~= '0' then return epoch == instance end
  if redis.call('HGET',KEYS[2],'recreated') == '1' then return false end
  return deleting or (created and tonumber(created) * 1000000 >= tonumber(instance))
end
local floor = get('commands:floor') or '0'
`

var FoldCommand = NewScript(commandState + `
local id,rev,name,previous,body,count,ttl,seq = unpack(ARGV)
if not belongs(ARGV[9],ARGV[10],body == '' and id == '0') then return 0 end
local last,position,known = stamp(id)
local pending = 'cmduse:' .. id
local prior = get('command:' .. known)
if id ~= '0' and seq == '0' then
  if known == '' and last ~= '0' then return 0 end
  if identity(prior) == id then
    local updated = merge(prior,count)
    local keys = aliases(prior)
    table.insert(keys,1,known)
    if updated ~= prior then
      redis.call('HSET',key,'command:' .. known,updated)
      expire(ttl)
    end
    return keys
  else
    redis.call('HSET',key,pending,maximum(count,get(pending) or '0'))
  end
  return expire(ttl)
end
local target = get('command:' .. name)
local old = get('command:' .. previous)
if id == '0' then
  if get('commands:latest') or identity(target) ~= '0' or identity(old) ~= '0' then return 0 end
else
  if not newer(seq,floor) or not newer(seq,position) or newer(last,rev) then return 0 end
  if last == rev and known == '' and last ~= '0' then return 0 end
end
local _,other = stamp(identity(target))
if body ~= '' and (newer(other,seq) or newer(slot(name),seq)) then return 0 end
local function clear(label,raw,list)
  if label == '' or newer(slot(label),seq) then return end
  local owner = identity(raw)
  for _,alias in ipairs(list) do
    local a = string.lower(alias)
    if get('cmdalias:' .. a) == label then
      redis.call('HDEL',key,'cmdalias:' .. a)
      if seq == '0' then redis.call('HDEL',key,'cmdaliaspos:' .. a)
      elseif owner == id or owner == '0' then redis.call('HSET',key,'cmdaliaspos:' .. a,seq) end
    end
  end
  if raw then redis.call('HDEL',key,'command:' .. label) end
  if seq ~= '0' then redis.call('HSET',key,'cmdslot:' .. label,seq) end
end
local function retire(label,raw,list)
  if identity(raw) == id or identity(raw) == '0' then clear(label,raw,list) end
end
local a,b,c = aliases(target),aliases(old),aliases(prior)
if previous ~= name then retire(previous,old,b) end
if known ~= name and known ~= previous then retire(known,prior,c) end
if body == '' then
  retire(name,target,a)
  name = ''
else
  if id ~= '0' then
    local high = get(pending) or '0'
    if identity(prior) == id then high = maximum(high,uses(prior)) end
    if identity(target) == id then high = maximum(high,uses(target)) end
    body = merge(body,high)
    if identity(target) ~= '0' and identity(target) ~= id then
      local displaced = 'cmduse:' .. identity(target)
      redis.call('HSET',key,displaced,maximum(uses(target),get(displaced) or '0'))
    end
  end
  clear(name,target,a)
  install(name,body,seq)
end
if id ~= '0' then
  redis.call('HDEL',key,pending)
  redis.call('HSET',key,'cmdid:' .. id,rev .. ':' .. seq .. ':' .. name,
    'commands:latest',maximum(seq,get('commands:latest') or '0'))
end
expire(ttl)
local renamed = previous ~= '' or (known ~= '' and known ~= name)
local retired = body == '' or renamed or #a > 0
if id ~= '0' and retired then
  local churn = redis.call('HINCRBY',key,'commands:churn',1)
  if churn % 128 == 0 then return 2 end
end
return 1
`)

var SeedCommands = NewScript(commandState + `
local seq,ttl = ARGV[1],ARGV[2]
if newer(floor,seq) then return 0 end
local latest = get('commands:latest')
if seq == '0' and latest and get('commands:projected') then return 0 end
local accepted,any = {},false
for i=4,#ARGV,2 do
  local epoch = string.match(ARGV[i],'"account_created_at"%s*:%s*(%d+)')
  local created = string.match(ARGV[i],'"created_at"%s*:%s*(%d+)')
  accepted[i] = belongs(epoch,created)
  any = any or accepted[i]
end
if #ARGV > 2 and not any then return 0 end
local fields = redis.call('HKEYS',key)
local remove,counts = {},{}
local function discard(field)
  remove[#remove+1] = field
end
for _,field in ipairs(fields) do
  local id = string.match(field,'^cmdid:(%d+)$')
  local name = string.match(field,'^command:(.+)$')
  local label = string.match(field,'^cmdalias:(.+)$') or string.match(field,'^cmdaliaspos:(.+)$')
  local slotName = string.match(field,'^cmdslot:(.+)$')
  if id then
    local rev,position,known = stamp(id)
    if not newer(position,seq) then
      if known == '' and position ~= '0' then
        -- Keep the delete fence for one more seed so late use totals cannot recreate it.
        redis.call('HSET',key,field,rev .. ':0:')
        discard('cmduse:' .. id)
      else
        discard(field)
      end
    end
  elseif name then
    local raw = get(field)
    local owner = identity(raw)
    local _,position = stamp(owner)
    counts[owner] = uses(raw)
    if not newer(position,seq) then discard(field) end
  elseif slotName and not newer(slot(slotName),seq) then
    discard(field)
  elseif label and not newer(aliasPosition(label),seq) then
    discard(field)
  end
end
for _,field in ipairs(remove) do redis.call('HDEL',key,field) end
local versioned = seq ~= '0'
for i=3,#ARGV,2 do
  local name,raw = ARGV[i],ARGV[i+1]
  local id = identity(raw)
  local _,position = stamp(id)
  local legacy = id == '0' and latest
  if accepted[i+1] and not legacy and not newer(position,seq) and not newer(slot(name),seq) then
    if id ~= '0' then
      versioned = true
      local rev = string.match(raw,'"revision"%s*:%s*(%d+)') or '0'
      raw = merge(raw,maximum(counts[id] or '0',get('cmduse:' .. id) or '0'))
      redis.call('HDEL',key,'cmduse:' .. id)
      redis.call('HSET',key,'cmdid:' .. id,rev .. ':' .. seq .. ':' .. name)
    end
    install(name,raw,seq)
  end
end
if versioned then
  redis.call('HSET',key,'commands:latest',maximum(seq,get('commands:latest') or '0'))
end
if not latest or not newer(latest,seq) then redis.call('HDEL',key,'commands:churn') end
redis.call('HSET',key,'commands:floor',seq,'commands:projected','1')
return expire(ttl)
`)

var ReadCommands = NewScript(`
local key = KEYS[1]
local rows = {redis.call('HGET',key,'commands:projected') or '0'}
local cursor = '0'
repeat
  local page = redis.call('HSCAN',key,cursor,'MATCH','command:?*','COUNT',256)
  cursor = page[1]
  for i=2,#page[2],2 do rows[#rows+1] = page[2][i] end
until cursor == '0'
return rows
`)
