package services

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	apptypes "github.com/caiknife/misty-camp/backend/types"
)

func TestNewHTTPClientRetriesTransientServerErrors(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			http.Error(w, "temporary", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	client, err := newHTTPClient(apptypes.DefaultPreference())
	if err != nil {
		t.Fatalf("newHTTPClient: %v", err)
	}
	resp, err := client.R().Get(server.URL)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("status = %d, want success after retry", resp.StatusCode())
	}
	if attempts.Load() < 2 {
		t.Fatalf("attempts = %d, want retry", attempts.Load())
	}
}

func TestNewHTTPClientRejectsInvalidProxy(t *testing.T) {
	pref := apptypes.DefaultPreference()
	pref.UseProxy = true
	pref.ProxyURL = "://not-a-proxy"
	if _, err := newHTTPClient(pref); err == nil {
		t.Fatal("invalid proxy URL should fail")
	}
}
