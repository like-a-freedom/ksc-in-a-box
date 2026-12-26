package audit

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFileSinkCreatesMode0600AndAppendsJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "write-audit.jsonl")
	sink, err := OpenFileSink(path)
	if err != nil {
		t.Fatalf("OpenFileSink: %v", err)
	}
	t.Cleanup(func() {
		if err := sink.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("file permissions = %o, want 0600", perm)
	}

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ev := Record{
				Time:        time.Date(2026, 12, 26, 5, 0, n, 0, time.UTC),
				RequestID:   "req_0123456789abcdef",
				TraceID:     "0123456789abcdef0123456789abcdef",
				OperationID: "devices.move",
				Impact:      "update",
				KSCAccount:  "lab-writer",
				TargetRefs:  []string{"dev_1_ref"},
				Outcome:     "succeeded",
				Guarantee:   "persisted",
				HTTPStatus:  200,
			}
			if err := sink.Write(context.Background(), ev); err != nil {
				t.Errorf("Write(%d): %v", n, err)
			}
		}(i)
	}
	wg.Wait()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 10 {
		t.Fatalf("got %d JSONL lines, want 10", len(lines))
	}
	for _, line := range lines {
		var got Record
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("invalid JSONL line %q: %v", line, err)
		}
		if got.OperationID != "devices.move" || got.KSCAccount != "lab-writer" {
			t.Fatalf("unexpected decoded record: %+v", got)
		}
	}
}

func TestFileSinkRejectsSymlinkAndOverlyBroadPermissions(t *testing.T) {
	dir := t.TempDir()
	realFile := filepath.Join(dir, "real.jsonl")
	if err := os.WriteFile(realFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.jsonl")
	if err := os.Symlink(realFile, link); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFileSink(link); err == nil {
		t.Fatal("OpenFileSink must reject symlinks")
	}

	openFile := filepath.Join(dir, "open.jsonl")
	if err := os.WriteFile(openFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFileSink(openFile); err == nil {
		t.Fatal("OpenFileSink must reject files writable/readable by group or others")
	}
}

func TestFileSinkErrorsAfterCloseAndOnCanceledContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	sink, err := OpenFileSink(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sink.Write(ctx, Record{OperationID: "tasks.run"}); err == nil {
		t.Fatal("expected error on canceled context")
	}
	if err := sink.Close(); err != nil {
		t.Fatal(err)
	}
	if err := sink.Write(context.Background(), Record{OperationID: "tasks.run"}); err == nil {
		t.Fatal("expected error writing to closed sink")
	}
}
