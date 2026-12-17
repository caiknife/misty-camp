package services

import (
	"os"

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
	userDir, _ := os.UserHomeDir()
	dialog := application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		CanChooseDirectories: true,
		CanChooseFiles:       false,
		CanCreateDirectories: true,
		Title:                "请选择下载路径", // 设置对话框标题
		Directory:            userDir,
	})
	return dialog.PromptForSingleSelection()
}
