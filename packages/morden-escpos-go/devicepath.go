// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"os"
)

// DevicePathAdapter writes raw bytes to a filesystem node such as /dev/usb/lp0.
type DevicePathAdapter struct {
	Path string
	file *os.File
}

// NewDevicePathAdapter requires a non-empty path.
func NewDevicePathAdapter(path string) (*DevicePathAdapter, error) {
	if path == "" {
		return nil, fmt.Errorf("DevicePathAdapter requires a non-empty path")
	}
	return &DevicePathAdapter{Path: path}, nil
}

func (a *DevicePathAdapter) Open() error {
	if a.file != nil {
		return nil
	}
	f, err := os.OpenFile(a.Path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	a.file = f
	return nil
}

func (a *DevicePathAdapter) Write(data []byte) error {
	if a.file == nil {
		return fmt.Errorf("device path %s is not open", a.Path)
	}
	_, err := a.file.Write(data)
	return err
}

func (a *DevicePathAdapter) Close() error {
	if a.file == nil {
		return nil
	}
	err := a.file.Close()
	a.file = nil
	return err
}
