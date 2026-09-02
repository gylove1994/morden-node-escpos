// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"encoding/json"
	"fmt"
)

// PrintJob is the shared PrintJobJSON contract.
type PrintJob struct {
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Config      *JobConfig      `json:"config,omitempty"`
	Inputs      json.RawMessage `json:"inputs,omitempty"`
	Commands    []Command       `json:"commands"`
}

// JobConfig is optional printer state applied before commands.
type JobConfig struct {
	Encoding string  `json:"encoding,omitempty"`
	Width    int     `json:"width,omitempty"`
	Model    *string `json:"model"`
}

// Command is one PrintCommandUnion member.
type Command struct {
	Type string `json:"type"`

	Content  string `json:"content,omitempty"`
	Encoding string `json:"encoding,omitempty"`

	Value any `json:"value,omitempty"`

	Width  *int `json:"width,omitempty"`
	Height *int `json:"height,omitempty"`

	Family string `json:"family,omitempty"`

	Code        *int            `json:"code,omitempty"`
	BarcodeType string          `json:"barcodeType,omitempty"`
	Options     json.RawMessage `json:"options,omitempty"`

	Version *int   `json:"version,omitempty"`
	Level   string `json:"level,omitempty"`
	Size    *int   `json:"size,omitempty"`

	Path      string `json:"path,omitempty"`
	Density   string `json:"density,omitempty"`
	Mode      string `json:"mode,omitempty"`
	ImageType string `json:"imageType,omitempty"`

	Partial *bool `json:"partial,omitempty"`
	Feed    *int  `json:"feed,omitempty"`
	Lines   *int  `json:"lines,omitempty"`

	Character string `json:"character,omitempty"`

	Data any    `json:"data,omitempty"`
	Each string `json:"each,omitempty"`

	Pin      *int  `json:"pin,omitempty"`
	Times    *int  `json:"times,omitempty"`
	Duration *int  `json:"duration,omitempty"`
	Reverse  *bool `json:"reverse,omitempty"`

	CodeTable *int `json:"codeTable,omitempty"`
}

// StyleObject is the structured style value.
type StyleObject struct {
	Bold      bool `json:"bold"`
	Italic    bool `json:"italic"`
	Underline any  `json:"underline"`
}

// TableCustomItem is one tableCustom cell in JSON.
type TableCustomItem struct {
	Text  string   `json:"text"`
	Align string   `json:"align,omitempty"`
	Style string   `json:"style,omitempty"`
	Width *float64 `json:"width,omitempty"`
	Cols  *float64 `json:"cols,omitempty"`
}

// ParseJob unmarshals a PrintJobJSON document.
func ParseJob(raw []byte) (PrintJob, error) {
	var job PrintJob
	if err := json.Unmarshal(raw, &job); err != nil {
		return PrintJob{}, fmt.Errorf("invalid print job: %w", err)
	}
	if job.Commands == nil {
		return PrintJob{}, fmt.Errorf("print job commands must be an array")
	}
	return job, nil
}
