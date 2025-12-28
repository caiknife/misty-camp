package services

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"misty/backend/storages"
	"misty/backend/types"
)

type preferenceService struct {
	store *storages.PreferenceStorage
	ctx   context.Context
}

var pref *preferenceService

func init() {
	pref = &preferenceService{
		store: storages.NewPreferenceStorage(),
	}
}

func Preference() *preferenceService {
	return pref
}

func (ps *preferenceService) start(ctx context.Context) {
	ps.ctx = ctx
}

func (ps *preferenceService) GetPreference() (*types.Preference, error) {
	pref := ps.store.Get()
	return pref, nil
}

func (ps *preferenceService) SavePreference(pref *types.Preference) (string, error) {
	err := ps.store.Set(pref)
	if err != nil {
		return "", err
	}
	return "", nil
}

func (ps *preferenceService) DefaultPreference() (string, error) {
	pref := ps.store.DefaultPreference()
	return ps.SavePreference(pref)
}

func (ps *preferenceService) SelectDownloadPath() (string, error) {
	userDir, _ := os.UserHomeDir()
	dialog, err := runtime.OpenDirectoryDialog(ps.ctx, runtime.OpenDialogOptions{
		Title: "请选择下载路径", // 设置对话框标题
		// 可以设置默认打开的目录路径，例如：
		DefaultDirectory: userDir,
	})
	if err != nil {
		return "", err
	}
	return dialog, nil
}
