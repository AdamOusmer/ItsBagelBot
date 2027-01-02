// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

var ringWindowBumpScript = NewScript(`
local key = KEYS[1]
local epoch = tonumber(ARGV[1])
local handled = ARGV[2]
local ttl = ARGV[3]
local width = tonumber(ARGV[4])

local slot = tostring(epoch % width)
local current = redis.call('HMGET', key, 'a', slot)
local anchor = tonumber(current[1])
local write = {}
if not anchor then
    anchor = epoch
    write = {'a', anchor}
end

local delta = epoch - anchor
local count = tonumber(ARGV[5])
local existing = current[2]
local fresh = true
if existing then
    local sep1 = string.find(existing, ':')
    if sep1 and tonumber(string.sub(existing, 1, sep1 - 1)) == delta then
        fresh = false
        local sep2 = string.find(existing, ':', sep1 + 1)
        count = tonumber(string.sub(existing, sep1 + 1, sep2 - 1)) + count
        if handled ~= '1' then
            handled = string.sub(existing, sep2 + 1)
        end
    end
end

write[#write + 1] = slot
write[#write + 1] = delta .. ':' .. count .. ':' .. handled
redis.call('HSET', key, unpack(write))
if fresh then redis.call('EXPIRE', key, ttl) end
return count
`)

func RingWindowBump(key string, args []string) ScriptCall {
	return ScriptCall{Script: ringWindowBumpScript, Key: key, Args: args}
}
