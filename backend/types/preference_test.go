package types

import (
	"strings"
	"testing"
)

func TestDefaultPreference(t *testing.T) {
	pref := DefaultPreference()
	if pref.MaxDownloads != DefaultMaxDownloads {
		t.Fatalf("MaxDownloads = %d, want %d", pref.MaxDownloads, DefaultMaxDownloads)
	}
	if !strings.HasSuffix(pref.CurrentDownloadPath, defaultDownloadDir) {
		t.Fatalf("CurrentDownloadPath = %q, want it to end in %q", pref.CurrentDownloadPath, defaultDownloadDir)
	}
}

func TestPreferenceNormalizeClampsAndFillsDefaults(t *testing.T) {
	pref := &Preference{CurrentDownloadPath: "  ", MaxDownloads: 999, ProxyURL: "  http://proxy:1  "}
	pref.Normalize()
	if pref.MaxDownloads != MaxMaxDownloads {
		t.Fatalf("MaxDownloads = %d, want %d", pref.MaxDownloads, MaxMaxDownloads)
	}
	if pref.CurrentDownloadPath == "" {
		t.Fatal("empty download path was not replaced with the default")
	}
	if pref.ProxyURL != "http://proxy:1" {
		t.Fatalf("ProxyURL = %q, want trimmed value", pref.ProxyURL)
	}

	pref.MaxDownloads = -3
	pref.Normalize()
	if pref.MaxDownloads != MinMaxDownloads {
		t.Fatalf("MaxDownloads = %d, want %d", pref.MaxDownloads, MinMaxDownloads)
	}
}

func TestPreferenceNormalizeNilIsSafe(t *testing.T) {
	var pref *Preference
	pref.Normalize()
}
