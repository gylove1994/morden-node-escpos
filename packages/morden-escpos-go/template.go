// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TemplateEngineOptions control missing-variable substitution.
type TemplateEngineOptions struct {
	MissingVariable string // "keep" (default) or "empty"
}

// TemplateEngine substitutes {{path}} placeholders in a PrintJob.
type TemplateEngine struct {
	missing string
}

var placeholder = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// NewTemplateEngine builds an engine. missingVariable defaults to keep.
func NewTemplateEngine(opts TemplateEngineOptions) *TemplateEngine {
	missing := opts.MissingVariable
	if missing == "" {
		missing = "keep"
	}
	return &TemplateEngine{missing: missing}
}

// Render validates inputs (when present) and substitutes variables.
func (e *TemplateEngine) Render(template PrintJob, data map[string]any) (PrintJob, error) {
	if len(template.Inputs) > 0 {
		schema, err := parseInputSchema(template.Inputs)
		if err != nil {
			return PrintJob{}, err
		}
		ok, errs := ValidateTemplateInputs(schema, data)
		if !ok {
			return PrintJob{}, &TemplateInputValidationError{Errors: errs}
		}
	}
	out := PrintJob{}
	for _, cmd := range template.Commands {
		expanded, err := e.renderCommands(cmd, data)
		if err != nil {
			return PrintJob{}, err
		}
		out.Commands = append(out.Commands, expanded...)
	}
	if template.Name != "" {
		out.Name = e.RenderString(template.Name, data)
	}
	if template.Description != "" {
		out.Description = e.RenderString(template.Description, data)
	}
	if template.Config != nil {
		cfg := *template.Config
		if cfg.Encoding != "" {
			cfg.Encoding = e.RenderString(cfg.Encoding, data)
		}
		out.Config = &cfg
	}
	return out, nil
}

func (e *TemplateEngine) renderCommands(command Command, data map[string]any) ([]Command, error) {
	if command.Type != "tableCustom" || command.Each == "" {
		return []Command{e.renderCommand(command, data)}, nil
	}
	rows := GetValue(command.Each, data)
	arr, ok := rows.([]any)
	if !ok {
		return []Command{e.renderCommand(command, data)}, nil
	}
	rowTemplate := command
	rowTemplate.Each = ""
	out := make([]Command, 0, len(arr))
	for _, row := range arr {
		scope := data
		if record, ok := row.(map[string]any); ok {
			scope = mergeMaps(data, record)
		}
		out = append(out, e.renderCommand(rowTemplate, scope))
	}
	return out, nil
}

func (e *TemplateEngine) renderCommand(command Command, data map[string]any) Command {
	switch command.Type {
	case "text", "pureText", "print", "qrcode", "qrimage":
		command.Content = e.RenderString(command.Content, data)
	case "image", "raster":
		command.Path = e.RenderString(command.Path, data)
	case "table":
		if items, err := stringList(command.Data); err == nil {
			for i, item := range items {
				items[i] = e.RenderString(item, data)
			}
			var converted []any
			for _, item := range items {
				converted = append(converted, item)
			}
			command.Data = converted
		}
	case "tableCustom":
		if items, err := tableItems(command.Data); err == nil {
			for i := range items {
				items[i].Text = e.RenderString(items[i].Text, data)
			}
			command.Data = items
		}
	case "raw":
		if s, ok := command.Data.(string); ok {
			command.Data = e.RenderString(s, data)
		}
	case "encode":
		command.Encoding = e.RenderString(command.Encoding, data)
	}
	return command
}

// RenderString replaces {{path}} tokens.
func (e *TemplateEngine) RenderString(template string, data map[string]any) string {
	return placeholder.ReplaceAllStringFunc(template, func(match string) string {
		path := strings.TrimSpace(placeholder.FindStringSubmatch(match)[1])
		value := GetValue(path, data)
		if value == nil {
			if e.missing == "empty" {
				return ""
			}
			return match
		}
		return fmt.Sprint(value)
	})
}

// GetValue walks dotted paths, including numeric array indexes.
func GetValue(path string, data map[string]any) any {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '.' })
	if len(parts) == 0 {
		return nil
	}
	var current any = data
	for _, part := range parts {
		if current == nil {
			return nil
		}
		switch cur := current.(type) {
		case map[string]any:
			var ok bool
			current, ok = cur[part]
			if !ok {
				return nil
			}
		case []any:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(cur) {
				return nil
			}
			current = cur[idx]
		default:
			return nil
		}
	}
	return current
}

func mergeMaps(base, overlay map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}
