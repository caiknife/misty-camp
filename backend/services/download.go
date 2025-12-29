package services

import (
	"context"

	"misty/backend/storages"
)

type downloadService struct {
	store *storages.PreferenceStorage
	ctx   context.Context
}

var download *downloadService

func init() {
	download = &downloadService{
		store: storages.NewPreferenceStorage(),
	}
}

func Download() *downloadService {
	return download
}

func (ds *downloadService) start(ctx context.Context) {
	ds.ctx = ctx
}

func (ds *downloadService) StartDownload(url string) (string, error) {
	task, err := NewTask(url, ds.ctx)
	if err != nil {
		return "", err
	}
	err = task.Start()
	if err != nil {
		return "", err
	}
	return "", nil
}
