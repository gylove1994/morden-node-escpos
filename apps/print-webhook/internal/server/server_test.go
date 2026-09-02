// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/config"
	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/server"
)

type fakePrinter struct {
	mu       sync.Mutex
	writes   [][]byte
	delay    time.Duration
	writeErr error
}

func (f *fakePrinter) Open() error { return nil }

func (f *fakePrinter) Write(data []byte) error {
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.writeErr != nil {
		return f.writeErr
	}
	f.writes = append(f.writes, append([]byte(nil), data...))
	return nil
}

func (f *fakePrinter) Close() error { return nil }

func (f *fakePrinter) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writes)
}

func setup(t *testing.T, printer server.Printer) (*httptest.Server, config.Config) {
	t.Helper()
	dir := t.TempDir()
	template := `{
		"inputs": {
			"type": "object",
			"required": ["orderNumber"],
			"properties": { "orderNumber": { "type": "string" } }
		},
		"commands": [
			{ "type": "text", "content": "{{orderNumber}}" },
			{ "type": "cut" }
		]
	}`
	if err := os.WriteFile(filepath.Join(dir, "receipt.json"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Token:          "secret",
		TemplateDir:    dir,
		Host:           "127.0.0.1",
		Port:           8787,
		PrintTimeout:   time.Second,
		IdempotencyTTL: time.Hour,
		IdempotencyMax: 16,
	}
	h := server.New(cfg, printer).Handler()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts, cfg
}

func printReq(t *testing.T, ts *httptest.Server, token, key, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/print", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestHealthzDoesNotPrint(t *testing.T) {
	printer := &fakePrinter{}
	ts, _ := setup(t, printer)
	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if printer.count() != 0 {
		t.Fatal("healthz must not write to the printer")
	}
}

func TestPrintRequiresBearerAndIdempotencyKey(t *testing.T) {
	printer := &fakePrinter{}
	ts, _ := setup(t, printer)
	resp := printReq(t, ts, "", "k1", `{"template":"receipt","data":{"orderNumber":"1"}}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
	resp = printReq(t, ts, "secret", "", `{"template":"receipt","data":{"orderNumber":"1"}}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestPrintSuccessAndDuplicate(t *testing.T) {
	printer := &fakePrinter{}
	ts, _ := setup(t, printer)
	body := `{"template":"receipt","data":{"orderNumber":"ORD-1"}}`
	resp := printReq(t, ts, "secret", "ord-1", body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status %d body %s", resp.StatusCode, raw)
	}
	var first map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&first); err != nil {
		t.Fatal(err)
	}
	if first["duplicate"] != false {
		t.Fatalf("first=%v", first)
	}
	resp = printReq(t, ts, "secret", "ord-1", body)
	defer resp.Body.Close()
	var second map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&second); err != nil {
		t.Fatal(err)
	}
	if second["duplicate"] != true {
		t.Fatalf("second=%v", second)
	}
	if printer.count() != 1 {
		t.Fatalf("writes=%d", printer.count())
	}
}

func TestUnknownTemplateAndTraversal(t *testing.T) {
	printer := &fakePrinter{}
	ts, _ := setup(t, printer)
	resp := printReq(t, ts, "secret", "k2", `{"template":"missing","data":{}}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
	resp = printReq(t, ts, "secret", "k3", `{"template":"../secret","data":{}}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if printer.count() != 0 {
		t.Fatal("invalid templates must not print")
	}
}

func TestInvalidInputsDoNotPrint(t *testing.T) {
	printer := &fakePrinter{}
	ts, _ := setup(t, printer)
	resp := printReq(t, ts, "secret", "k4", `{"template":"receipt","data":{}}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if printer.count() != 0 {
		t.Fatal("invalid inputs must not print")
	}
}
