package services

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func makeItems(n int) []*DownloadItem {
	items := make([]*DownloadItem, n)
	for i := range items {
		items[i] = &DownloadItem{Title: "t", Artist: "a", Album: "b", TrackNum: i + 1}
	}
	return items
}

func TestRunDownloadWorkersLimitsConcurrencyAndCompletes(t *testing.T) {
	var active, peak atomic.Int32
	items := makeItems(24)
	err := runDownloadWorkers(items, 4, func(*DownloadItem) error {
		now := active.Add(1)
		for {
			old := peak.Load()
			if now <= old || peak.CompareAndSwap(old, now) {
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
		active.Add(-1)
		return nil
	})
	if err != nil {
		t.Fatalf("runDownloadWorkers: %v", err)
	}
	if peak.Load() > 4 {
		t.Fatalf("peak concurrency = %d, want <= 4", peak.Load())
	}
	if peak.Load() < 2 {
		t.Fatalf("peak concurrency = %d, expected parallel work", peak.Load())
	}
}

func TestRunDownloadWorkersAggregatesFailures(t *testing.T) {
	boom := errors.New("boom")
	items := makeItems(3)

	err := runDownloadWorkers(items, 2, func(item *DownloadItem) error {
		if item.TrackNum != 2 {
			return boom
		}
		return nil
	})
	if !errors.Is(err, ErrPartialDownloadFailed) {
		t.Fatalf("partial failures error = %v, want ErrPartialDownloadFailed", err)
	}

	err = runDownloadWorkers(items, 2, func(*DownloadItem) error { return boom })
	if !errors.Is(err, ErrDownloadFailed) {
		t.Fatalf("all failures error = %v, want ErrDownloadFailed", err)
	}
}

func TestRunDownloadWorkersHandlesMoreItemsThanWorkers(t *testing.T) {
	// Regression: the previous WaitGroup code added before Submit and could
	// wait forever when scheduling a worker failed.
	done := make(chan error, 1)
	go func() {
		done <- runDownloadWorkers(makeItems(50), 1, func(*DownloadItem) error { return nil })
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runDownloadWorkers: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runDownloadWorkers did not finish (possible deadlock)")
	}
}
