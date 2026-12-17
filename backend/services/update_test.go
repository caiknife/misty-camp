package services

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestUpdatePlatformKeys(t *testing.T) {
	cases := map[string]string{
		"darwin/arm64":  "mac_arm64",
		"darwin/amd64":  "mac_intel",
		"windows/amd64": "windows_x64",
		"windows/arm64": "windows_arm64",
		"linux/amd64":   "linux_x64",
		"linux/arm64":   "linux_arm64",
	}
	for key, want := range cases {
		parts := strings.SplitN(key, "/", 2)
		got, err := updatePlatformKey(parts[0], parts[1])
		if err != nil || got != want {
			t.Errorf("updatePlatformKey(%q) = %q, %v; want %q", key, got, err, want)
		}
	}
	if _, err := updatePlatformKey("freebsd", "amd64"); err == nil {
		t.Error("unsupported platform should return an error")
	}
}

func TestUpdateAssetMatcherPicksInstallerNotChecksums(t *testing.T) {
	want := map[string]string{
		"mac_arm64":     "Misty_Camp_Portable_1.2.0_mac_arm64.tar.gz",
		"mac_intel":     "Misty_Camp_Portable_1.2.0_mac_intel.tar.gz",
		"windows_x64":   "Misty_Camp_Portable_1.2.0_windows_x64.zip",
		"windows_arm64": "Misty_Camp_Portable_1.2.0_windows_arm64.zip",
		"linux_x64":     "Misty_Camp_1.2.0_linux_x64.AppImage",
		"linux_arm64":   "Misty_Camp_1.2.0_linux_arm64.AppImage",
	}
	for key, expected := range want {
		assets := []github.ReleaseAsset{
			{Name: "SHA256SUMS_" + key},
			{Name: "Misty_Camp_Portable_1.2.0_mac_arm64.tar.gz"},
			{Name: "Misty_Camp_Portable_1.2.0_mac_intel.tar.gz"},
			{Name: "Misty_Camp_Portable_1.2.0_windows_x64.zip"},
			{Name: "Misty_Camp_Portable_1.2.0_windows_arm64.zip"},
			{Name: "Misty_Camp_1.2.0_linux_x64.AppImage"},
			{Name: "Misty_Camp_1.2.0_linux_x64.deb"},
			{Name: "Misty_Camp_1.2.0_linux_arm64.AppImage"},
		}
		idx := updateAssetMatcher(key)(updater.CheckRequest{}, assets)
		if idx < 0 || assets[idx].Name != expected {
			t.Errorf("matcher(%s) picked index %d (%q), want %q", key, idx, assetName(assets, idx), expected)
		}
	}
}

func assetName(assets []github.ReleaseAsset, idx int) string {
	if idx < 0 || idx >= len(assets) {
		return ""
	}
	return assets[idx].Name
}

func TestUpdateInfoFromRelease(t *testing.T) {
	none := updateInfoFromRelease("1.0.0", nil)
	if none.Available || none.CurrentVersion != "1.0.0" || none.Version != "" {
		t.Fatalf("no-release info = %+v", none)
	}

	rel := &updater.Release{
		Version:     "1.2.0",
		Notes:       "Release notes",
		Artifact:    updater.Artifact{Filename: "app.tar.gz", Size: 1234},
		PublishedAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
	}
	info := updateInfoFromRelease("1.0.0", rel)
	if !info.Available || info.Version != "1.2.0" || info.Notes != "Release notes" || info.Size != 1234 || info.Artifact != "app.tar.gz" {
		t.Fatalf("release info = %+v", info)
	}
	if info.PublishedAt != "2026-12-17T10:00:00Z" {
		t.Fatalf("PublishedAt = %q", info.PublishedAt)
	}
}

func TestUpdateChecksumAsset(t *testing.T) {
	for key := range updateArtifactSuffixes {
		if got, want := updateChecksumAsset(key), "SHA256SUMS_"+key; got != want {
			t.Errorf("updateChecksumAsset(%q) = %q, want %q", key, got, want)
		}
	}
}
