package types

import (
	"os"
	"path/filepath"

	"github.com/duke-git/lancet/v2/fileutil"
)

type Preference struct {
	CurrentDownloadPath string `json:"currentDownloadPath"`
	MaxDownloads        int    `json:"maxDownloads"`
	UseProxy            bool   `json:"useProxy"`
	ProxyURL            string `json:"proxyUrl"`
}

func DefaultPreference() *Preference {
	dir, err := os.UserHomeDir()
	if err != nil {
		dir, _ = os.Getwd()
	}
	dir = filepath.Join(dir, "MistyDownload")
	if !fileutil.IsExist(dir) {
		_ = fileutil.CreateDir(dir)
	}
	return &Preference{
		CurrentDownloadPath: dir,
		MaxDownloads:        10,
		UseProxy:            false,
		ProxyURL:            "",
	}
}
