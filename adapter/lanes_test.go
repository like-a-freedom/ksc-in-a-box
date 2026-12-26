package kscapiadapter

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientTwoLaneIsolationAndDescriptors(t *testing.T) {
	key, err := NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(Config{
		Endpoint:         "https://ksc.example:13299",
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		AsyncMaxInFlight: 1,
		Credentials: func(context.Context) (Credentials, error) {
			return PasswordCredentials("u", "p"), nil
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	descs := client.Descriptors()
	if len(descs) != 4 {
		t.Fatalf("len(Descriptors()) = %d, want 4", len(descs))
	}

	// Acquire the async lane and hold it while an ordinary lane operation succeeds immediately.
	asyncCtx, finishAsync, err := client.beginAsync(context.Background(), 2*time.Second)
	if err != nil {
		t.Fatalf("beginAsync: %v", err)
	}
	var canceled atomic.Bool
	go func() {
		<-asyncCtx.Done()
		canceled.Store(true)
	}()

	ordCtx, finishOrd, err := client.begin(context.Background())
	if err != nil {
		t.Fatalf("ordinary lane blocked by async lane: %v", err)
	}
	if ordCtx.Err() != nil {
		t.Fatal("ordinary context unexpectedly canceled")
	}
	finishOrd()

	// Second async caller respects AsyncMaxInFlight=1 and times out without affecting ordinary lane.
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer shortCancel()
	if _, _, err := client.beginAsync(shortCtx, time.Second); err == nil {
		t.Fatal("expected second async caller to block past deadline")
	}
	finishAsync()

	// Closing cancels active async lane work too.
	asyncCtx2, finishAsync2, err := client.beginAsync(context.Background(), 5*time.Second)
	if err != nil {
		t.Fatalf("beginAsync #2: %v", err)
	}
	done := make(chan struct{})
	go func() {
		<-asyncCtx2.Done()
		finishAsync2()
		close(done)
	}()
	if err := client.Close(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Close did not cancel active async lane work")
	}
}
