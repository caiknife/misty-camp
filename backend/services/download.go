package services

import (
	"context"
	"errors"

	"misty/backend/bcdl"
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
	if bcdl.IsAlbumLink(url) {

	} else if bcdl.IsSongLink(url) {

	} else {
		return "", errors.New("请输入正确的BandCamp链接地址")
	}
	return "", nil
}
