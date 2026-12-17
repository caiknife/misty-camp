package services

import (
	"errors"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/caiknife/misty-camp/backend/storages"
	"github.com/caiknife/misty-camp/backend/types"
)

// PreferenceService exposes the application preferences to the frontend.
type PreferenceService struct {
	store *storages.PreferenceStorage
}

func NewPreferenceService() *PreferenceService {
	return &PreferenceService{
		store: storages.NewPreferenceStorage(),
	}
}

func (ps *PreferenceService) GetPreference() (*types.Preference, error) {
	pref := ps.store.Get()
	return pref, nil
}

func (ps *PreferenceService) SavePreference(pref *types.Preference) (string, error) {
	err := ps.store.Set(pref)
	if err != nil {
		return "", err
	}
	return "", nil
}

func (ps *PreferenceService) DefaultPreference() (string, error) {
	pref := ps.store.DefaultPreference()
	return ps.SavePreference(pref)
}

func (ps *PreferenceService) SelectDownloadPath() (string, error) {
	app := application.Get()
	if app == nil || app.Dialog == nil {
		return "", errors.New("dialog is not available")
	}

	// Open the dialog in the folder currently configured for downloads when
	// possible, instead of always starting at the home directory.
	startDir := strings.TrimSpace(ps.store.Get().CurrentDownloadPath)
	if info, err := os.Stat(startDir); err != nil || !info.IsDir() {
		startDir, _ = os.UserHomeDir()
	}

	dialog := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		CanChooseDirectories: true,
		CanChooseFiles:       false,
		CanCreateDirectories: true,
		Title:                "请选择下载路径",
		Directory:            startDir,
	})
	return dialog.PromptForSingleSelection()
}
