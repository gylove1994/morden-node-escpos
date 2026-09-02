// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import "bytes"

// MemoryAdapter captures flushed ESC/POS bytes without opening hardware.
type MemoryAdapter struct {
	buf bytes.Buffer
}

func (a *MemoryAdapter) Open() error { return nil }

func (a *MemoryAdapter) Write(data []byte) error {
	_, err := a.buf.Write(data)
	return err
}

func (a *MemoryAdapter) Close() error { return nil }

// Bytes returns every byte written since the last Reset.
func (a *MemoryAdapter) Bytes() []byte {
	return append([]byte(nil), a.buf.Bytes()...)
}

// Reset clears captured bytes.
func (a *MemoryAdapter) Reset() {
	a.buf.Reset()
}
