// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

// Adapter writes raw ESC/POS bytes to a device.
type Adapter interface {
	Open() error
	Write(data []byte) error
	Close() error
}
