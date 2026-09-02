// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package config_test

import (
	"testing"

	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/config"
)

func TestLoadRequiresTokenAndTemplateDir(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("TOKEN", "")
	t.Setenv("TEMPLATE_DIR", t.TempDir())
	if _, err := config.Load(); err == nil {
		t.Fatal("expected missing TOKEN to fail")
	}
}

func TestLoadDevelopmentPrefix(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ENV", "development")
	t.Setenv("APP_TOKEN", "secret")
	t.Setenv("APP_TEMPLATE_DIR", dir)
	t.Setenv("APP_PORT", "9001")
	t.Setenv("TOKEN", "ignored")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "secret" {
		t.Fatalf("token=%q", cfg.Token)
	}
	if cfg.Port != 9001 {
		t.Fatalf("port=%d", cfg.Port)
	}
	if cfg.Host != "127.0.0.1" {
		t.Fatalf("host=%q", cfg.Host)
	}
}

func TestLoadRejectsMissingDirectory(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("TOKEN", "secret")
	t.Setenv("TEMPLATE_DIR", "/no/such/templates")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected missing dir to fail")
	}
}
