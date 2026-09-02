// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos_test

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	escpos "github.com/gylove1994/morden-escpos/packages/morden-escpos-go"
)

func TestNetworkAdapterWritesTCP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan []byte, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			got <- nil
			return
		}
		defer conn.Close()
		b, _ := io.ReadAll(conn)
		got <- b
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	adapter, err := escpos.NewNetworkAdapter("127.0.0.1", port, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte{0x1B, 0x40, 0x48, 0x69, 0x0A}
	if err := adapter.Open(); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case body := <-got:
		if !bytes.Equal(body, payload) {
			t.Fatalf("got %x want %x", body, payload)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for TCP payload")
	}
}

func TestDevicePathAdapterWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lp0")
	adapter, err := escpos.NewDevicePathAdapter(path)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte{0x1B, 0x40}
	if err := adapter.Open(); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %x", got)
	}
}

func TestSerialAdapterRejectsEmptyPath(t *testing.T) {
	if _, err := escpos.NewSerialAdapter("", 9600, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestNewNetworkAdapterRejectsEmptyAddress(t *testing.T) {
	if _, err := escpos.NewNetworkAdapter("", 9100, 0); err == nil {
		t.Fatal("expected error")
	}
}
