package services

import (
	"context"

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

func (ps *preferenceService) GetPreference() *types.Response {
	resp := &types.Response{}
	resp.Data = ps.store.Get()
	return resp
}

func (ps *preferenceService) SavePreference(pref *types.Preference) (*types.Response, error) {
	err := ps.store.Set(pref)
	if err != nil {
		return nil, err
	}
	resp := &types.Response{}
	return resp, nil
}

func (ps *preferenceService) DefaultPreference() (*types.Response, error) {
	pref := ps.store.DefaultPreference()
	return ps.SavePreference(pref)
}

func (ps *preferenceService) SelectDownloadPath() (string, error) {
	dialog, err := runtime.OpenDirectoryDialog(ps.ctx, runtime.OpenDialogOptions{
		Title: "请选择下载路径", // 设置对话框标题
		// 可以设置默认打开的目录路径，例如：
		// DefaultDirectory: "/Users/YourName/Downloads",
	})
	if err != nil {
		return "", err
	}
	return dialog, nil
}
