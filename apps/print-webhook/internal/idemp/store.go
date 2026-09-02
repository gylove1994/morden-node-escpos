// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package idemp

import (
	"sync"
	"time"
)

type entry struct {
	at time.Time
}

// Store remembers successful Idempotency-Key values in memory.
type Store struct {
	mu      sync.Mutex
	items   map[string]entry
	ttl     time.Duration
	maxSize int
}

// New builds a store.
func New(ttl time.Duration, maxSize int) *Store {
	if maxSize <= 0 {
		maxSize = 10_000
	}
	return &Store{items: map[string]entry{}, ttl: ttl, maxSize: maxSize}
}

// Seen reports whether key already succeeded. Stale entries are evicted.
func (s *Store) Seen(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evictLocked(time.Now())
	_, ok := s.items[key]
	return ok
}

// Remember records a successful key.
func (s *Store) Remember(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.evictLocked(now)
	if _, ok := s.items[key]; !ok && len(s.items) >= s.maxSize {
		s.dropOldestLocked()
	}
	s.items[key] = entry{at: now}
}

func (s *Store) evictLocked(now time.Time) {
	if s.ttl <= 0 {
		return
	}
	for key, item := range s.items {
		if now.Sub(item.at) > s.ttl {
			delete(s.items, key)
		}
	}
}

func (s *Store) dropOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for key, item := range s.items {
		if first || item.at.Before(oldest) {
			oldestKey = key
			oldest = item.at
			first = false
		}
	}
	if oldestKey != "" {
		delete(s.items, oldestKey)
	}
}
