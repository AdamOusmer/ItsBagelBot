// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cache

import "time"

const DefaultCapacity int64 = 10000

type Cache[V any] = Keyed[string, V]

func New[V any](capacity int64, ttl time.Duration, opts ...Option) *Cache[V] {
	return NewKeyed[string, V](capacity, ttl, opts...)
}

func NewByteSized[V any](budget int64, ttl time.Duration, size func(V) int64, opts ...Option) *Cache[V] {
	requireSize(size)
	c := New[V](budget, ttl, opts...)
	c.entryBytes = func(key string, v V) int64 { return int64(len(key)) + size(v) }
	return c
}

func NewByteSizedByID[V any](budget int64, ttl time.Duration, size func(V) int64, opts ...Option) *Keyed[uint64, V] {
	requireSize(size)
	c := NewKeyed[uint64, V](budget, ttl, opts...)
	c.entryBytes = func(_ uint64, v V) int64 { return 8 + size(v) }
	return c
}

func requireSize[V any](size func(V) int64) {
	if size == nil {
		panic("byte-sized cache requires an entry size")
	}
}
