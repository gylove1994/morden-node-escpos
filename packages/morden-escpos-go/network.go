// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"net"
	"time"
)

// NetworkAdapter writes RAW ESC/POS over TCP (typically port 9100).
type NetworkAdapter struct {
	Address string
	Port    int
	Timeout time.Duration
	conn    net.Conn
}

// NewNetworkAdapter validates address and port.
func NewNetworkAdapter(address string, port int, timeout time.Duration) (*NetworkAdapter, error) {
	if address == "" {
		return nil, fmt.Errorf("NetworkAdapter requires a non-empty address")
	}
	if port == 0 {
		port = 9100
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("NetworkAdapter port must be an integer between 1 and 65535")
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &NetworkAdapter{Address: address, Port: port, Timeout: timeout}, nil
}

func (a *NetworkAdapter) Open() error {
	if a.conn != nil {
		return nil
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(a.Address, fmt.Sprintf("%d", a.Port)), a.Timeout)
	if err != nil {
		return err
	}
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetNoDelay(true)
	}
	_ = conn.SetDeadline(time.Now().Add(a.Timeout))
	a.conn = conn
	return nil
}

func (a *NetworkAdapter) Write(data []byte) error {
	if a.conn == nil {
		return fmt.Errorf("TCP printer is not connected")
	}
	_ = a.conn.SetDeadline(time.Now().Add(a.Timeout))
	_, err := a.conn.Write(data)
	return err
}

func (a *NetworkAdapter) Close() error {
	if a.conn == nil {
		return nil
	}
	err := a.conn.Close()
	a.conn = nil
	return err
}
