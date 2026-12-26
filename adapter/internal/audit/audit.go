// Package audit provides a dedicated mode-0600 JSONL write-audit sink,
// separate from strict no-reference operational stderr telemetry.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"
)

// Record is one structured write-audit event. It intentionally excludes
// credentials, tokens, passwords, protected policy blobs and raw payloads.
type Record struct {
	Time           time.Time `json:"time"`
	RequestID      string    `json:"request_id"`
	TraceID        string    `json:"trace_id"`
	OperationID    string    `json:"operation_id"`
	Impact         string    `json:"impact"`
	KSCAccount     string    `json:"ksc_account"`
	CallerIdentity string    `json:"caller_identity,omitempty"`
	TargetRefs     []string  `json:"target_refs,omitempty"`
	Outcome        string    `json:"outcome"`
	Guarantee      string    `json:"guarantee,omitempty"`
	HTTPStatus     int       `json:"http_status"`
	ErrorCode      string    `json:"error_code,omitempty"`
}

// FileSink appends JSONL audit records to a private regular file (mode 0600).
type FileSink struct {
	mu     sync.Mutex
	file   *os.File
	closed bool
}

// OpenFileSink opens or creates path with mode 0600, refusing symlinks and
// existing files accessible by group or others. It checks writability on open.
func OpenFileSink(path string) (*FileSink, error) {
	if path == "" {
		return nil, errors.New("audit: file path is required")
	}
	clean := filepath.Clean(path)
	file, err := os.OpenFile(clean, os.O_WRONLY|os.O_CREATE|os.O_APPEND|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("audit: open sink: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("audit: stat sink: %w", err)
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, errors.New("audit: sink path must be a regular file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		_ = file.Close()
		return nil, errors.New("audit: sink file must not be accessible by group or others")
	}
	return &FileSink{file: file}, nil
}

// Write serializes and appends one audit record as a single JSONL line.
func (s *FileSink) Write(ctx context.Context, rec Record) error {
	if s == nil {
		return errors.New("audit: nil file sink")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	rec.TargetRefs = slices.Clone(rec.TargetRefs)
	if rec.Time.IsZero() {
		rec.Time = time.Now().UTC()
	} else {
		rec.Time = rec.Time.UTC()
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("audit: marshal record: %w", err)
	}
	line = append(line, '\n')

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.file == nil {
		return errors.New("audit: sink is closed")
	}
	if _, err := s.file.Write(line); err != nil {
		return fmt.Errorf("audit: write record: %w", err)
	}
	return nil
}

// Close closes the underlying audit file. Repeated calls are safe.
func (s *FileSink) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}
