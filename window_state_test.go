package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWindowStateStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := &windowStateStore{path: filepath.Join(dir, "config", "window_state.json")}

	if _, ok := store.load(); ok {
		t.Fatal("missing file should load as no saved state")
	}

	want := windowState{X: -120, Y: 80, Width: 1440, Height: 900, Maximised: true, Fullscreen: false}
	if err := store.save(want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, ok := store.load()
	if !ok {
		t.Fatal("saved state was not loaded")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded state = %+v, want %+v", got, want)
	}

	want2 := windowState{X: 10, Y: 20, Width: 1000, Height: 700, Fullscreen: true}
	if err := store.save(want2); err != nil {
		t.Fatalf("second save: %v", err)
	}
	got, ok = store.load()
	if !ok || !reflect.DeepEqual(got, want2) {
		t.Fatalf("second load = %+v (ok %v), want %+v", got, ok, want2)
	}
}

func TestWindowStateStoreRejectsInvalidState(t *testing.T) {
	store := &windowStateStore{path: filepath.Join(t.TempDir(), "window_state.json")}
	if err := store.save(windowState{Width: 100, Height: 100}); err == nil {
		t.Fatal("save should reject a window smaller than the minimum")
	}
	if _, err := os.Stat(store.path); !os.IsNotExist(err) {
		t.Fatalf("invalid state should not create a file: %v", err)
	}

	if err := os.WriteFile(store.path, []byte(`{"width": 10, "height": 10}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.load(); ok {
		t.Fatal("load should reject a state below the minimum size")
	}
}

func TestWindowStateStoreToleratesInvalidJSON(t *testing.T) {
	store := &windowStateStore{path: filepath.Join(t.TempDir(), "window_state.json")}
	if err := os.WriteFile(store.path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.load(); ok {
		t.Fatal("corrupt file should be ignored")
	}
}

func TestWindowStateFilePathHonoursConfigOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MISTY_CONFIG_DIR", dir)
	if got, want := windowStateFilePath(), filepath.Join(dir, "window_state.json"); got != want {
		t.Fatalf("windowStateFilePath() = %q, want %q", got, want)
	}
}

func TestFitWindowStateCentersOffscreenFrame(t *testing.T) {
	screens := []screenArea{{X: 0, Y: 0, Width: 1440, Height: 900, Primary: true}}
	got := fitWindowState(windowState{X: 4000, Y: 3000, Width: 1000, Height: 700}, screens)
	want := windowState{X: 220, Y: 100, Width: 1000, Height: 700}
	if got != want {
		t.Fatalf("fitWindowState() = %+v, want %+v", got, want)
	}
}

func TestFitWindowStateClampsPartiallyVisibleFrame(t *testing.T) {
	screens := []screenArea{{X: 0, Y: 0, Width: 1440, Height: 900, Primary: true}}
	got := fitWindowState(windowState{X: 1200, Y: 700, Width: 1000, Height: 700}, screens)
	want := windowState{X: 440, Y: 200, Width: 1000, Height: 700}
	if got != want {
		t.Fatalf("fitWindowState() = %+v, want %+v", got, want)
	}
}

func TestFitWindowStateShrinksOversizedFrame(t *testing.T) {
	screens := []screenArea{{X: 0, Y: 0, Width: 1000, Height: 700, Primary: true}}
	got := fitWindowState(windowState{X: 0, Y: 0, Width: 1600, Height: 1000}, screens)
	want := windowState{X: 0, Y: 0, Width: 1000, Height: 700}
	if got != want {
		t.Fatalf("fitWindowState() = %+v, want %+v", got, want)
	}
}
