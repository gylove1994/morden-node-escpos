// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	escpos "github.com/gylove1994/morden-escpos/packages/morden-escpos-go"
)

func TestRenderJobMatchesTypeScriptGoldens(t *testing.T) {
	jobs := []string{"raw", "hello", "chinese", "hardware"}
	for _, name := range jobs {
		name := name
		t.Run(name, func(t *testing.T) {
			jobRaw := readTestdata(t, filepath.Join("testdata", "jobs", name+".json"))
			want := readTestdata(t, filepath.Join("testdata", "golden", name+".bin"))
			got, err := escpos.RenderJobJSON(jobRaw, escpos.RenderOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("byte mismatch for %s\n got %x\nwant %x", name, got, want)
			}
		})
	}
}

func TestRenderTemplateMatchesTypeScriptGolden(t *testing.T) {
	templateRaw := readTestdata(t, filepath.Join("testdata", "jobs", "receipt.template.json"))
	dataRaw := readTestdata(t, filepath.Join("testdata", "jobs", "receipt.data.json"))
	want := readTestdata(t, filepath.Join("testdata", "golden", "receipt.bin"))
	var data map[string]any
	if err := json.Unmarshal(dataRaw, &data); err != nil {
		t.Fatal(err)
	}
	got, err := escpos.RenderTemplateJSON(templateRaw, data, escpos.RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("byte mismatch for receipt\n got %x\nwant %x", got, want)
	}
}

func TestTemplateInputRejection(t *testing.T) {
	templateRaw := readTestdata(t, filepath.Join("testdata", "jobs", "receipt.template.json"))
	_, err := escpos.RenderTemplateJSON(templateRaw, map[string]any{}, escpos.RenderOptions{})
	if err == nil {
		t.Fatal("expected input validation error")
	}
	if _, ok := err.(*escpos.TemplateInputValidationError); !ok {
		t.Fatalf("got %T, want TemplateInputValidationError", err)
	}
}

func TestMemoryAdapterRoundTrip(t *testing.T) {
	adapter := &escpos.MemoryAdapter{}
	if err := adapter.Open(); err != nil {
		t.Fatal(err)
	}
	payload := []byte{0x1B, 0x40}
	if err := adapter.Write(payload); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(adapter.Bytes(), payload) {
		t.Fatalf("got %x", adapter.Bytes())
	}
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
}

func readTestdata(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
