package kscapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultUploadChunkSize = 1 << 20 // 1 MiB per KSC protocol recommendation.
	maxUploadChunkSize     = 1 << 20
	defaultMinChunkSize    = 64 << 10
)

// UploadConfig configures one direct-streamed chunked upload to KSC.
type UploadConfig struct {
	UploadURL      string
	SessionID      string
	HTTPClient     *http.Client
	Reader         io.Reader
	ContentLength  int64
	MaxUploadBytes int64
	ChunkSize      int
	MinChunkSize   int
	ExpectedSHA256 string
	CleanupTimeout time.Duration
	CancelUpload   func(context.Context) error
}

// UploadResult reports the total bytes sent and the client-computed SHA-256 digest.
// ServerIntegrityVerified is always false because live KSC Linux 17.0.0.3992
// returns HTTP 201 Created even when Sha256 is omitted, wrong or partial, and
// does not invalidate the upload URL after completion.
type UploadResult struct {
	BytesSent               int64
	SHA256                  string
	ServerIntegrityVerified bool
}

// UploadChunked streams Reader directly to KSC via partial PUT requests with
// Expect: 100-continue, zero temp disk staging, HTTP 413 chunk halving on a
// dedicated connection, and CancelUpload on abort or digest mismatch.
func UploadChunked(ctx context.Context, cfg UploadConfig) (res UploadResult, retErr error) {
	if cfg.UploadURL == "" || cfg.Reader == nil || cfg.HTTPClient == nil {
		return UploadResult{}, errors.New("kscapi: upload URL, reader and HTTP client are required")
	}
	if cfg.ContentLength < 0 || (cfg.MaxUploadBytes > 0 && cfg.ContentLength > cfg.MaxUploadBytes) {
		return UploadResult{}, ErrResponseTooLarge
	}
	chunkSize := cfg.ChunkSize
	if chunkSize <= 0 || chunkSize > maxUploadChunkSize {
		chunkSize = defaultUploadChunkSize
	}
	minChunk := cfg.MinChunkSize
	if minChunk <= 0 {
		minChunk = defaultMinChunkSize
	}
	if minChunk > chunkSize {
		minChunk = chunkSize
	}
	cleanup := cfg.CleanupTimeout
	if cleanup <= 0 {
		cleanup = 3 * time.Second
	}
	expected := strings.ToLower(strings.TrimSpace(cfg.ExpectedSHA256))
	if expected != "" {
		if decoded, err := hex.DecodeString(expected); err != nil || len(decoded) != sha256.Size {
			return UploadResult{}, errors.New("kscapi: invalid expected SHA-256 hex digest")
		}
	}

	// Register remote cancellation only after local validation succeeds.
	started := false
	defer func() {
		if retErr != nil && started && cfg.CancelUpload != nil {
			cancelCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanup)
			defer cancel()
			if cancelErr := cfg.CancelUpload(cancelCtx); cancelErr != nil {
				retErr = errors.Join(retErr, fmt.Errorf("kscapi: cancel upload: %w", cancelErr))
			}
		}
	}()

	hasher := sha256.New()
	var offset int64
	buf := make([]byte, chunkSize)

	for offset < cfg.ContentLength {
		remaining := cfg.ContentLength - offset
		toRead := int64(chunkSize)
		if toRead > remaining {
			toRead = remaining
		}
		n, err := io.ReadFull(cfg.Reader, buf[:toRead])
		if err != nil {
			return UploadResult{}, fmt.Errorf("kscapi: read upload chunk: %w", err)
		}
		_, _ = hasher.Write(buf[:n]) // hash.Hash.Write never returns an error.
		started = true
		if err := sendChunkWith413Retry(ctx, cfg, expected, buf[:n], offset, &chunkSize, minChunk); err != nil {
			return UploadResult{}, err
		}
		offset += int64(n)
	}

	gotHash := hex.EncodeToString(hasher.Sum(nil))
	if expected != "" && subtle.ConstantTimeCompare([]byte(gotHash), []byte(expected)) != 1 {
		return UploadResult{}, errors.New("kscapi: upload SHA-256 digest mismatch")
	}
	return UploadResult{BytesSent: offset, SHA256: gotHash}, nil
}

func sendChunkWith413Retry(ctx context.Context, cfg UploadConfig, expectedHash string, chunk []byte, startOffset int64, chunkSize *int, minChunk int) error {
	pos := 0
	for pos < len(chunk) {
		size := *chunkSize
		if size > len(chunk)-pos {
			size = len(chunk) - pos
		}
		part := chunk[pos : pos+size]
		partStart := startOffset + int64(pos)
		partEnd := partStart + int64(len(part)) - 1

		req, err := http.NewRequestWithContext(ctx, http.MethodPut, cfg.UploadURL, bytes.NewReader(part))
		if err != nil {
			return err
		}
		req.ContentLength = int64(len(part))
		req.GetBody = nil
		req.Header.Set("Expect", "100-continue")
		req.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", partStart, partEnd, cfg.ContentLength))
		if expectedHash != "" {
			req.Header.Set("Sha256", expectedHash)
		}
		if cfg.SessionID != "" {
			req.Header.Set("X-KSC-Session", cfg.SessionID)
		}
		resp, err := cfg.HTTPClient.Do(req)
		if err != nil {
			return err
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK {
			pos += len(part)
			continue
		}
		if resp.StatusCode == http.StatusRequestEntityTooLarge && *chunkSize > minChunk {
			if tr, ok := cfg.HTTPClient.Transport.(*http.Transport); ok {
				tr.CloseIdleConnections()
			}
			next := *chunkSize / 2
			if next < minChunk {
				next = minChunk
			}
			*chunkSize = next
			continue
		}
		return fmt.Errorf("%w: upload chunk HTTP %d", ErrUnexpectedStatus, resp.StatusCode)
	}
	return nil
}
