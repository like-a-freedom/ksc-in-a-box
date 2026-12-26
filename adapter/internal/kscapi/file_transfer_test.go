package kscapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestUploadTransferSends100ContinueChunksAndSHA256(t *testing.T) {
	payload := bytes.Repeat([]byte("ksc-lab-data-"), 500)
	sum := sha256.Sum256(payload)
	wantHash := hex.EncodeToString(sum[:])

	var received []byte
	var sawExpect atomic.Bool
	var sawHash atomic.Value

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Expect") == "100-continue" {
			sawExpect.Store(true)
		}
		if h := r.Header.Get("Sha256"); h != "" {
			sawHash.Store(h)
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read err", http.StatusBadRequest)
			return
		}
		received = append(received, data...)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	res, err := UploadChunked(context.Background(), UploadConfig{
		UploadURL:      srv.URL + "/upload",
		HTTPClient:     srv.Client(),
		Reader:         bytes.NewReader(payload),
		ContentLength:  int64(len(payload)),
		MaxUploadBytes: int64(len(payload)) + 1024,
		ChunkSize:      2048,
		ExpectedSHA256: wantHash,
		CleanupTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("UploadChunked: %v", err)
	}
	if !bytes.Equal(received, payload) {
		t.Fatalf("received %d bytes, want %d", len(received), len(payload))
	}
	if res.SHA256 != wantHash || !sawExpect.Load() {
		t.Fatalf("expected Expect: 100-continue and matching SHA256: expect=%v hash=%s", sawExpect.Load(), res.SHA256)
	}
	if got, _ := sawHash.Load().(string); got != wantHash {
		t.Fatalf("Sha256 header = %q, want %q", got, wantHash)
	}
	if res.ServerIntegrityVerified {
		t.Fatal("HTTP 201 Created alone must not claim server-side SHA-256 verification")
	}
}

func TestUploadTransferHalvesChunkOn413AndCancelsOnAbort(t *testing.T) {
	payload := bytes.Repeat([]byte("A"), 4096)
	var canceled atomic.Bool
	var attempts atomic.Int32
	var received []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		data, _ := io.ReadAll(r.Body)
		if len(data) > 2048 {
			w.Header().Set("Connection", "close")
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		received = append(received, data...)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	_, err := UploadChunked(context.Background(), UploadConfig{
		UploadURL:      srv.URL + "/upload",
		HTTPClient:     srv.Client(),
		Reader:         bytes.NewReader(payload),
		ContentLength:  int64(len(payload)),
		MaxUploadBytes: 1 << 20,
		ChunkSize:      4096,
		MinChunkSize:   512,
		CleanupTimeout: time.Second,
		CancelUpload: func(context.Context) error {
			canceled.Store(true)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("expected retry with smaller chunk to succeed, got %v", err)
	}
	if !bytes.Equal(received, payload) {
		t.Fatalf("received %d bytes, want %d", len(received), len(payload))
	}
	if canceled.Load() {
		t.Fatal("CancelUpload must not run on success")
	}

	// Oversize upload rejects before dispatch and never calls CancelUpload.
	_, err = UploadChunked(context.Background(), UploadConfig{
		UploadURL:      srv.URL + "/upload",
		HTTPClient:     srv.Client(),
		Reader:         bytes.NewReader(payload),
		ContentLength:  int64(len(payload)),
		MaxUploadBytes: 100,
		CancelUpload: func(context.Context) error {
			canceled.Store(true)
			return nil
		},
	})
	if err == nil || canceled.Load() {
		t.Fatalf("expected oversize error without CancelUpload, got err=%v canceled=%v", err, canceled.Load())
	}

	// SHA-256 mismatch calls CancelUpload.
	_, err = UploadChunked(context.Background(), UploadConfig{
		UploadURL:      srv.URL + "/upload",
		HTTPClient:     srv.Client(),
		Reader:         bytes.NewReader(payload[:512]),
		ContentLength:  512,
		MaxUploadBytes: 1 << 20,
		ChunkSize:      512,
		ExpectedSHA256: "0000000000000000000000000000000000000000000000000000000000000000",
		CleanupTimeout: time.Second,
		CancelUpload: func(context.Context) error {
			canceled.Store(true)
			return nil
		},
	})
	if err == nil || !canceled.Load() {
		t.Fatalf("expected SHA-256 mismatch error and CancelUpload call, got err=%v canceled=%v", err, canceled.Load())
	}
}
