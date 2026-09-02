// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const prefix = "APP_"

// Config is the validated startup configuration.
type Config struct {
	Token          string
	TemplateDir    string
	Host           string
	Port           int
	PrintTimeout   time.Duration
	IdempotencyTTL time.Duration
	IdempotencyMax int
}

// Load reads environment variables.
// When ENV=development (or NODE_ENV=development), only APP_* keys are used
// and the prefix is stripped. Other environments use unprefixed names.
func Load() (Config, error) {
	env := collectEnv()
	token := strings.TrimSpace(env["TOKEN"])
	if token == "" {
		return Config{}, fmt.Errorf("TOKEN is required")
	}
	dir := strings.TrimSpace(env["TEMPLATE_DIR"])
	if dir == "" {
		return Config{}, fmt.Errorf("TEMPLATE_DIR is required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return Config{}, fmt.Errorf("TEMPLATE_DIR: %w", err)
	}
	if !info.IsDir() {
		return Config{}, fmt.Errorf("TEMPLATE_DIR is not a directory")
	}
	host := env["HOST"]
	if host == "" {
		host = "127.0.0.1"
	}
	port := 8787
	if raw := env["PORT"]; raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 65535 {
			return Config{}, fmt.Errorf("PORT must be between 1 and 65535")
		}
		port = n
	}
	timeout := 30 * time.Second
	if raw := env["PRINT_TIMEOUT_MS"]; raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("PRINT_TIMEOUT_MS must be a positive integer")
		}
		timeout = time.Duration(n) * time.Millisecond
	}
	return Config{
		Token:          token,
		TemplateDir:    dir,
		Host:           host,
		Port:           port,
		PrintTimeout:   timeout,
		IdempotencyTTL: 24 * time.Hour,
		IdempotencyMax: 10_000,
	}, nil
}

func collectEnv() map[string]string {
	isDev := os.Getenv("ENV") == "development" || os.Getenv("NODE_ENV") == "development"
	out := map[string]string{}
	if isDev {
		for _, entry := range os.Environ() {
			key, value, ok := strings.Cut(entry, "=")
			if !ok || !strings.HasPrefix(key, prefix) {
				continue
			}
			out[strings.TrimPrefix(key, prefix)] = value
		}
		return out
	}
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok {
			out[key] = value
		}
	}
	return out
}

// Addr returns host:port.
func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
