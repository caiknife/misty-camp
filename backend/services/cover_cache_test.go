package services

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-resty/resty/v2"
)

func TestCoverCacheFetchesSharedCoverOnce(t *testing.T) {
	var hits atomic.Int32
	image := bytes.Repeat([]byte("cover-bytes"), 32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "image/png; charset=binary")
		_, _ = w.Write(image)
	}))
	defer server.Close()

	cache := newCoverCache(resty.New())
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cover, err := cache.get(server.URL + "/shared.jpg")
			if err != nil {
				t.Errorf("cover get: %v", err)
				return
			}
			if !bytes.Equal(cover.data, image) {
				t.Error("cover data differs")
			}
			if cover.mime != "image/png" {
				t.Errorf("mime = %q, want image/png", cover.mime)
			}
		}()
	}
	wg.Wait()

	if got := hits.Load(); got != 1 {
		t.Fatalf("cover requests = %d, want 1", got)
	}
}

func TestCoverCacheEmptyURLIsNoop(t *testing.T) {
	cache := newCoverCache(resty.New())
	cover, err := cache.get("  ")
	if err != nil || cover != nil {
		t.Fatalf("get(empty) = %v, %v; want nil, nil", cover, err)
	}
}
