// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package idemp_test

import (
	"testing"
	"time"

	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/idemp"
)

func TestStoreRemembersAndExpires(t *testing.T) {
	store := idemp.New(20*time.Millisecond, 2)
	if store.Seen("a") {
		t.Fatal("empty store")
	}
	store.Remember("a")
	if !store.Seen("a") {
		t.Fatal("expected remembered key")
	}
	time.Sleep(30 * time.Millisecond)
	if store.Seen("a") {
		t.Fatal("expired key should be evicted")
	}
}

func TestStoreDropsOldestWhenFull(t *testing.T) {
	store := idemp.New(time.Hour, 2)
	store.Remember("a")
	store.Remember("b")
	store.Remember("c")
	if store.Seen("a") {
		t.Fatal("oldest key should be dropped")
	}
	if !store.Seen("b") || !store.Seen("c") {
		t.Fatal("newer keys should remain")
	}
}
