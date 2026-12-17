package storages

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/caiknife/misty-camp/backend/types"
)

func testPreferenceStorage(t *testing.T) (*PreferenceStorage, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "pref.json")
	return &PreferenceStorage{storage: &localStorage{path: path}}, path
}

func TestPreferenceStorageDefaultsWhenMissing(t *testing.T) {
	store, _ := testPreferenceStorage(t)
	pref := store.Get()
	if pref.MaxDownloads != types.DefaultMaxDownloads {
		t.Fatalf("MaxDownloads = %d, want %d", pref.MaxDownloads, types.DefaultMaxDownloads)
	}
	if pref.CurrentDownloadPath == "" {
		t.Fatal("default download path is empty")
	}
}

func TestPreferenceStorageRoundTripNormalizes(t *testing.T) {
	store, path := testPreferenceStorage(t)
	if err := store.Set(&types.Preference{CurrentDownloadPath: "", MaxDownloads: 0, UseProxy: true, ProxyURL: " "}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got := store.Get()
	if got.MaxDownloads != types.MinMaxDownloads {
		t.Fatalf("MaxDownloads = %d, want %d", got.MaxDownloads, types.MinMaxDownloads)
	}
	if got.CurrentDownloadPath == "" {
		t.Fatal("empty path was not normalized to the default")
	}
	if !got.UseProxy {
		t.Fatal("UseProxy was not persisted")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("preference file was not written: %v", err)
	}
}

func TestPreferenceStorageRecoversFromCorruptFile(t *testing.T) {
	store, path := testPreferenceStorage(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := store.Get()
	if got.MaxDownloads != types.DefaultMaxDownloads || got.CurrentDownloadPath == "" {
		t.Fatalf("corrupt file did not fall back to defaults: %+v", got)
	}
}

func TestPreferenceStorageRejectsNil(t *testing.T) {
	store, _ := testPreferenceStorage(t)
	if err := store.Set(nil); err == nil {
		t.Fatal("Set(nil) should fail")
	}
}

func TestPreferenceStorageConcurrentAccess(t *testing.T) {
	store, _ := testPreferenceStorage(t)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = store.Set(&types.Preference{CurrentDownloadPath: t.TempDir(), MaxDownloads: 3})
			_ = store.Get()
		}()
	}
	wg.Wait()
}
