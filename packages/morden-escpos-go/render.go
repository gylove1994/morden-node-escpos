// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

// RenderOptions supply defaults when the job omits config fields.
type RenderOptions struct {
	Encoding string
	Width    int
}

// RenderJobToBytes executes a fully resolved job against a memory adapter.
func RenderJobToBytes(job PrintJob, opts RenderOptions) ([]byte, error) {
	encoding := opts.Encoding
	width := opts.Width
	if job.Config != nil {
		if job.Config.Encoding != "" {
			encoding = job.Config.Encoding
		}
		if job.Config.Width > 0 {
			width = job.Config.Width
		}
	}
	if encoding == "" {
		encoding = "GB18030"
	}
	if width == 0 {
		width = 48
	}
	adapter := &MemoryAdapter{}
	printer := NewPrinter(adapter, Options{Encoding: encoding, Width: width})
	if err := NewExecutor(printer, nil).ExecuteJob(job); err != nil {
		return nil, err
	}
	if err := printer.Flush(); err != nil {
		return nil, err
	}
	return adapter.Bytes(), nil
}

// RenderTemplateToBytes validates, substitutes, then renders.
func RenderTemplateToBytes(template PrintJob, data map[string]any, opts RenderOptions) ([]byte, error) {
	job, err := NewTemplateEngine(TemplateEngineOptions{}).Render(template, data)
	if err != nil {
		return nil, err
	}
	return RenderJobToBytes(job, opts)
}

// RenderJobJSON unmarshals JSON then renders.
func RenderJobJSON(raw []byte, opts RenderOptions) ([]byte, error) {
	job, err := ParseJob(raw)
	if err != nil {
		return nil, err
	}
	return RenderJobToBytes(job, opts)
}

// RenderTemplateJSON unmarshals a template and data object.
func RenderTemplateJSON(templateRaw []byte, data map[string]any, opts RenderOptions) ([]byte, error) {
	job, err := ParseJob(templateRaw)
	if err != nil {
		return nil, err
	}
	return RenderTemplateToBytes(job, data, opts)
}
