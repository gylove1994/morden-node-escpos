// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/config"
	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/server"
	"github.com/gylove1994/morden-escpos/packages/morden-escpos-go/usb"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("startup check failed, invalid environment variables: %w", err)
	}
	adapter, err := usb.OpenFirstPrinter()
	if err != nil {
		return fmt.Errorf("can not find printer: %w", err)
	}
	defer adapter.Close()
	srv := server.New(cfg, adapter)
	log.Printf("print-webhook listening on %s", cfg.Addr())
	return http.ListenAndServe(cfg.Addr(), srv.Handler())
}
