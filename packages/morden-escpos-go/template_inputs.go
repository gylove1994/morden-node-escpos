// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// TemplateInputSchema is the JSON Schema subset used by template.inputs.
type TemplateInputSchema struct {
	Type                 any                            `json:"type,omitempty"`
	Properties           map[string]TemplateInputSchema `json:"properties,omitempty"`
	Required             []string                       `json:"required,omitempty"`
	Items                any                            `json:"items,omitempty"`
	Enum                 []any                          `json:"enum,omitempty"`
	AdditionalProperties any                            `json:"additionalProperties,omitempty"`
}

// TemplateInputValidationError lists Chinese messages matching the TS driver.
type TemplateInputValidationError struct {
	Errors []string
}

func (e *TemplateInputValidationError) Error() string {
	return "模板输入校验失败：" + strings.Join(e.Errors, "；")
}

func schemaTypes(schema TemplateInputSchema) []string {
	switch t := schema.Type.(type) {
	case string:
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	if schema.Properties != nil {
		return []string{"object"}
	}
	if schema.Items != nil {
		return []string{"array"}
	}
	return nil
}

func valueType(value any) string {
	if value == nil {
		return "null"
	}
	switch t := value.(type) {
	case []any:
		return "array"
	case map[string]any:
		return "object"
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		if t == math.Trunc(t) {
			return "integer"
		}
		return "number"
	case json.Number:
		if _, err := t.Int64(); err == nil {
			return "integer"
		}
		return "number"
	default:
		return fmt.Sprintf("%T", value)
	}
}

func matchesType(value any, expected string) bool {
	switch expected {
	case "number":
		switch t := value.(type) {
		case float64:
			return !math.IsNaN(t) && !math.IsInf(t, 0)
		case json.Number:
			_, err := t.Float64()
			return err == nil
		default:
			return false
		}
	case "integer":
		switch t := value.(type) {
		case float64:
			return t == math.Trunc(t)
		case int:
			return true
		case json.Number:
			_, err := t.Int64()
			return err == nil
		default:
			return false
		}
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "null":
		return value == nil
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}

func validateValue(schema TemplateInputSchema, value any, path string, errors *[]string) {
	types := schemaTypes(schema)
	if len(types) > 0 {
		ok := false
		for _, t := range types {
			if matchesType(value, t) {
				ok = true
				break
			}
		}
		if !ok {
			*errors = append(*errors, fmt.Sprintf("%s 应为 %s，实际为 %s", path, strings.Join(types, " 或 "), valueType(value)))
			return
		}
	}
	if schema.Enum != nil {
		found := false
		for _, item := range schema.Enum {
			if equalJSON(item, value) {
				found = true
				break
			}
		}
		if !found {
			*errors = append(*errors, fmt.Sprintf("%s 不在允许值范围内", path))
			return
		}
	}
	if record, ok := value.(map[string]any); ok {
		properties := schema.Properties
		if properties == nil {
			properties = map[string]TemplateInputSchema{}
		}
		for _, req := range schema.Required {
			if _, exists := record[req]; !exists {
				*errors = append(*errors, fmt.Sprintf("%s.%s 为必填项", path, req))
			}
		}
		for key, child := range record {
			if childSchema, ok := properties[key]; ok {
				validateValue(childSchema, child, path+"."+key, errors)
			} else if add, isBool := schema.AdditionalProperties.(bool); isBool && !add {
				*errors = append(*errors, fmt.Sprintf("%s.%s 未在输入 Schema 中定义", path, key))
			} else if childSchema, ok := additionalSchema(schema.AdditionalProperties); ok {
				validateValue(childSchema, child, path+"."+key, errors)
			}
		}
	}
	if arr, ok := value.([]any); ok && schema.Items != nil {
		if items, ok := schema.Items.([]any); ok {
			for i, item := range arr {
				if i < len(items) {
					var itemSchema TemplateInputSchema
					raw, _ := json.Marshal(items[i])
					_ = json.Unmarshal(raw, &itemSchema)
					validateValue(itemSchema, item, fmt.Sprintf("%s.%d", path, i), errors)
				}
			}
		} else {
			var itemSchema TemplateInputSchema
			raw, _ := json.Marshal(schema.Items)
			_ = json.Unmarshal(raw, &itemSchema)
			for i, item := range arr {
				validateValue(itemSchema, item, fmt.Sprintf("%s.%d", path, i), errors)
			}
		}
	}
}

func additionalSchema(v any) (TemplateInputSchema, bool) {
	if v == nil {
		return TemplateInputSchema{}, false
	}
	if _, ok := v.(bool); ok {
		return TemplateInputSchema{}, false
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return TemplateInputSchema{}, false
	}
	var schema TemplateInputSchema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return TemplateInputSchema{}, false
	}
	return schema, true
}

func equalJSON(a, b any) bool {
	// Approximate Object.is for schema enums.
	if a == nil && b == nil {
		return true
	}
	switch ta := a.(type) {
	case float64:
		tb, ok := toFloat(b)
		return ok && ta == tb
	case bool:
		tb, ok := b.(bool)
		return ok && ta == tb
	case string:
		tb, ok := b.(string)
		return ok && ta == tb
	default:
		ra, _ := json.Marshal(a)
		rb, _ := json.Marshal(b)
		return string(ra) == string(rb)
	}
}

func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case json.Number:
		n, err := t.Float64()
		return n, err == nil
	default:
		return 0, false
	}
}

// ValidateTemplateInputs checks data against template.inputs.
func ValidateTemplateInputs(schema TemplateInputSchema, data map[string]any) (ok bool, errors []string) {
	validateValue(schema, data, "$", &errors)
	return len(errors) == 0, errors
}

func parseInputSchema(raw json.RawMessage) (TemplateInputSchema, error) {
	var schema TemplateInputSchema
	if len(raw) == 0 {
		return schema, nil
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		return schema, err
	}
	return schema, nil
}
