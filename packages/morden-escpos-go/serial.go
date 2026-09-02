// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"os"
)

const (
	defaultBaudRate = 9600
	minBaudRate     = 300
	maxBaudRate     = 1_000_000
)

// SerialPort is an optional real serial binding.
type SerialPort interface {
	Open() error
	Write(data []byte) error
	Close() error
}

// SerialPortFactory constructs a baud-aware serial port.
type SerialPortFactory func(path string, baudRate int) (SerialPort, error)

// SerialAdapter writes RAW ESC/POS to a serial device path.
type SerialAdapter struct {
	Path     string
	BaudRate int
	factory  SerialPortFactory
	file     *os.File
	port     SerialPort
}

// NewSerialAdapter validates path and baud rate.
func NewSerialAdapter(path string, baudRate int, factory SerialPortFactory) (*SerialAdapter, error) {
	if path == "" {
		return nil, fmt.Errorf("SerialAdapter requires a non-empty path")
	}
	if baudRate == 0 {
		baudRate = defaultBaudRate
	}
	if baudRate < minBaudRate || baudRate > maxBaudRate {
		return nil, fmt.Errorf("SerialAdapter baudRate must be an integer between %d and %d", minBaudRate, maxBaudRate)
	}
	return &SerialAdapter{Path: path, BaudRate: baudRate, factory: factory}, nil
}

func (a *SerialAdapter) Open() error {
	if a.file != nil || a.port != nil {
		return nil
	}
	if a.factory != nil {
		port, err := a.factory(a.Path, a.BaudRate)
		if err != nil {
			return err
		}
		if err := port.Open(); err != nil {
			return err
		}
		a.port = port
		return nil
	}
	f, err := os.OpenFile(a.Path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	a.file = f
	return nil
}

func (a *SerialAdapter) Write(data []byte) error {
	if a.port != nil {
		return a.port.Write(data)
	}
	if a.file == nil {
		return fmt.Errorf("serial path %s is not open", a.Path)
	}
	_, err := a.file.Write(data)
	return err
}

func (a *SerialAdapter) Close() error {
	if a.port != nil {
		err := a.port.Close()
		a.port = nil
		return err
	}
	if a.file == nil {
		return nil
	}
	err := a.file.Close()
	a.file = nil
	return err
}
