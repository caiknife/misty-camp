package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"

	"github.com/caiknife/misty-camp/backend/types"
)

const updateRepository = "caiknife/misty-camp"

// updateArtifactSuffixes maps a platform key (shared with the release
// workflows and the per-platform checksum asset name) to the updater's
// downloadable asset suffix.
var updateArtifactSuffixes = map[string]string{
	"mac_intel":     "_mac_intel.tar.gz",
	"mac_arm64":     "_mac_arm64.tar.gz",
	"windows_x64":   "_windows_x64.zip",
	"windows_arm64": "_windows_arm64.zip",
	"linux_x64":     "_linux_x64.AppImage",
	"linux_arm64":   "_linux_arm64.AppImage",
}

var updateInitErr error

// UpdateService exposes the GitHub-backed in-app updater to the frontend.
// The updater uses our in-app dialog (updater.WindowNone) instead of the
// framework's English-only default window.
type UpdateService struct {
	version string
	mu      sync.Mutex
}

func NewUpdateService(version string) *UpdateService {
	return &UpdateService{version: version}
}

func updatePlatformKey(goos, goarch string) (string, error) {
	switch goos + "/" + goarch {
	case "darwin/arm64":
		return "mac_arm64", nil
	case "darwin/amd64":
		return "mac_intel", nil
	case "windows/amd64":
		return "windows_x64", nil
	case "windows/arm64":
		return "windows_arm64", nil
	case "linux/amd64":
		return "linux_x64", nil
	case "linux/arm64":
		return "linux_arm64", nil
	default:
		return "", fmt.Errorf("自动更新暂不支持当前平台 %s/%s", goos, goarch)
	}
}

func updateChecksumAsset(platformKey string) string {
	return "SHA256SUMS_" + platformKey
}

func updateAssetMatcher(platformKey string) github.AssetMatcher {
	suffix, ok := updateArtifactSuffixes[platformKey]
	if !ok {
		return func(updater.CheckRequest, []github.ReleaseAsset) int { return -1 }
	}
	return func(_ updater.CheckRequest, assets []github.ReleaseAsset) int {
		for i, asset := range assets {
			name := strings.ToLower(asset.Name)
			if strings.HasSuffix(name, strings.ToLower(suffix)) {
				return i
			}
		}
		return -1
	}
}

// InitUpdater configures the Wails updater for this platform. It is called
// from main after application.New and before app.Run.
func InitUpdater(app *application.App, version string) error {
	if app == nil || app.Updater == nil {
		updateInitErr = errors.New("updater is not available")
		return updateInitErr
	}

	platformKey, err := updatePlatformKey(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		updateInitErr = err
		return err
	}
	// The Linux updater replaces $APPIMAGE. A binary installed by .deb/.rpm
	// or an Arch package is normally not writable by the user, so self-update
	// is intentionally limited to AppImage builds there.
	if runtime.GOOS == "linux" && os.Getenv("APPIMAGE") == "" {
		updateInitErr = errors.New("Linux 自动更新仅支持 AppImage 版本")
		return updateInitErr
	}

	provider, err := github.New(github.Config{
		Repository:    updateRepository,
		ChecksumAsset: updateChecksumAsset(platformKey),
		AssetMatcher:  updateAssetMatcher(platformKey),
		// The provider's default client has a 30s whole-request timeout,
		// which is too short for a multi-megabyte update on a slow link.
		HTTPClient: &http.Client{Timeout: 10 * time.Minute},
	})
	if err != nil {
		updateInitErr = err
		return err
	}
	if err := app.Updater.Init(updater.Config{
		CurrentVersion: version,
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	}); err != nil {
		updateInitErr = err
		return err
	}
	updateInitErr = nil
	return nil
}

func updateUnavailableError() error {
	if updateInitErr != nil {
		return updateInitErr
	}
	return nil
}

func (s *UpdateService) GetVersion() string {
	return s.version
}

// CheckForUpdate asks GitHub Releases for a version newer than the running
// build. A nil release from the provider means the app is already current.
func (s *UpdateService) CheckForUpdate() (*types.UpdateInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := updateUnavailableError(); err != nil {
		return nil, err
	}

	app := application.Get()
	if app == nil {
		return nil, errors.New("updater is not available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rel, err := app.Updater.Check(ctx)
	if err != nil {
		return nil, err
	}
	return updateInfoFromRelease(s.version, rel), nil
}

func updateInfoFromRelease(current string, rel *updater.Release) *types.UpdateInfo {
	info := &types.UpdateInfo{
		Available:      rel != nil,
		CurrentVersion: current,
	}
	if rel == nil {
		return info
	}
	info.Version = rel.Version
	info.Notes = rel.Notes
	info.PublishedAt = rel.PublishedAt.Format(time.RFC3339)
	info.Size = rel.Artifact.Size
	info.Artifact = rel.Artifact.Filename
	return info
}

// DownloadAndInstallUpdate downloads the pending release, verifies its
// SHA-256 digest, extracts it, and stages it for the helper swap.
func (s *UpdateService) DownloadAndInstallUpdate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := updateUnavailableError(); err != nil {
		return err
	}
	app := application.Get()
	if app == nil {
		return errors.New("updater is not available")
	}
	return app.Updater.DownloadAndInstall(context.Background())
}

// RestartToUpdate hands the staged update to the platform helper and starts
// the normal shutdown sequence. The application relaunches automatically.
func (s *UpdateService) RestartToUpdate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := updateUnavailableError(); err != nil {
		return err
	}
	app := application.Get()
	if app == nil {
		return errors.New("updater is not available")
	}
	return app.Updater.Restart(context.Background())
}
