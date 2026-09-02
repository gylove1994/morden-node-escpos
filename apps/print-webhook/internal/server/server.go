// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/config"
	"github.com/gylove1994/morden-escpos/apps/print-webhook/internal/idemp"
	escpos "github.com/gylove1994/morden-escpos/packages/morden-escpos-go"
)

// Printer opens, writes, and closes a device.
type Printer interface {
	Open() error
	Write(data []byte) error
	Close() error
}

// Server is the webhook HTTP surface.
type Server struct {
	cfg     config.Config
	printer Printer
	keys    *idemp.Store
	slot    chan struct{}
}

type printRequest struct {
	Template string         `json:"template"`
	Data     map[string]any `json:"data"`
}

type successBody struct {
	OK        bool `json:"ok"`
	Duplicate bool `json:"duplicate"`
}

type errorBody struct {
	OK    bool       `json:"ok"`
	Error errorField `json:"error"`
}

type errorField struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// New builds a server.
func New(cfg config.Config, printer Printer) *Server {
	slot := make(chan struct{}, 1)
	slot <- struct{}{}
	return &Server{
		cfg:     cfg,
		printer: printer,
		keys:    idemp.New(cfg.IdempotencyTTL, cfg.IdempotencyMax),
		slot:    slot,
	}
}

// Handler returns the mux.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /print", s.print)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, successBody{OK: true})
}

func (s *Server) print(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "Idempotency-Key is required")
		return
	}
	if s.keys.Seen(key) {
		writeJSON(w, http.StatusOK, successBody{OK: true, Duplicate: true})
		return
	}

	var body printRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
		return
	}
	name, err := sanitizeTemplateName(body.Template)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if body.Data == nil {
		body.Data = map[string]any{}
	}

	templateBytes, err := os.ReadFile(filepath.Join(s.cfg.TemplateDir, name+".json"))
	if err != nil {
		if os.IsNotExist(err) {
			writeError(w, http.StatusBadRequest, "unknown_template", "unknown template")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_body", "failed to read template")
		return
	}

	payload, err := escpos.RenderTemplateJSON(templateBytes, body.Data, escpos.RenderOptions{})
	if err != nil {
		var validation *escpos.TemplateInputValidationError
		if errors.As(err, &validation) {
			writeError(w, http.StatusBadRequest, "invalid_body", validation.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.PrintTimeout)
	defer cancel()
	if err := s.printBytes(ctx, payload); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			writeError(w, http.StatusServiceUnavailable, "printer_unavailable", "printer timed out")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "printer_unavailable", err.Error())
		return
	}
	s.keys.Remember(key)
	writeJSON(w, http.StatusOK, successBody{OK: true, Duplicate: false})
}

func (s *Server) authorized(r *http.Request) bool {
	header := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	return token == s.cfg.Token
}

func (s *Server) printBytes(ctx context.Context, payload []byte) error {
	select {
	case <-ctx.Done():
		return context.DeadlineExceeded
	case <-s.slot:
	}
	defer func() { s.slot <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.printer.Write(payload)
}

func sanitizeTemplateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("template is required")
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return "", errors.New("template name is invalid")
	}
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' || r == '-' {
			continue
		}
		return "", errors.New("template name is invalid")
	}
	return name, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{
		OK:    false,
		Error: errorField{Code: code, Message: message},
	})
}
