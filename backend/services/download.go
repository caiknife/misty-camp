package services

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/caiknife/misty-camp/backend/storages"
)

// DownloadService exposes download operations to the frontend.
type DownloadService struct {
	mu sync.Mutex
}

func NewDownloadService() *DownloadService {
	return &DownloadService{}
}

func (ds *DownloadService) StartDownload(url string) (string, error) {
	// A second click while the first download is still running would race on
	// the same files. Refuse it instead of corrupting an in-flight download.
	if !ds.mu.TryLock() {
		return "", ErrDownloadInProgress
	}
	defer ds.mu.Unlock()

	task, err := NewTask(url)
	if err != nil {
		return "", err
	}
	if err := task.Start(); err != nil {
		return "", err
	}
	return "", nil
}

// OpenDownloadDirectory opens the configured download folder in the system
// file manager. The folder is created first so the button also works on a
// fresh install where no download has happened yet.
func (ds *DownloadService) OpenDownloadDirectory() (string, error) {
	dir := strings.TrimSpace(storages.NewPreferenceStorage().Get().CurrentDownloadPath)
	if dir == "" {
		return "", ErrInvalidDownloadPath
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建下载目录失败，请检查目录权限: %w", err)
	}

	app := application.Get()
	if app == nil || app.Env == nil {
		return "", errors.New("file manager is not available")
	}
	if err := app.Env.OpenFileManager(dir, false); err != nil {
		return "", fmt.Errorf("打开下载目录失败: %w", err)
	}
	return dir, nil
}
