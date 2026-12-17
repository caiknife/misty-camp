package types

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	MinMaxDownloads     = 1
	MaxMaxDownloads     = 10
	DefaultMaxDownloads = 10
	defaultDownloadDir  = "MistyDownload"
)

type Preference struct {
	CurrentDownloadPath string `json:"currentDownloadPath"`
	MaxDownloads        int    `json:"maxDownloads"`
	UseProxy            bool   `json:"useProxy"`
	ProxyURL            string `json:"proxyUrl"`
}

// DefaultDownloadPath returns the per-user download folder used when no
// explicit folder has been selected. Creating the directory is left until a
// download actually needs it.
func DefaultDownloadPath() string {
	dir, err := os.UserHomeDir()
	if err != nil || dir == "" {
		dir, _ = os.Getwd()
	}
	return filepath.Join(dir, defaultDownloadDir)
}

func DefaultPreference() *Preference {
	return &Preference{
		CurrentDownloadPath: DefaultDownloadPath(),
		MaxDownloads:        DefaultMaxDownloads,
		UseProxy:            false,
		ProxyURL:            "",
	}
}

// Normalize repairs preference values coming from the UI or from an older or
// hand-edited pref.json. It keeps the configured proxy URL intact while the
// proxy is disabled so re-enabling it does not lose the address.
func (p *Preference) Normalize() {
	if p == nil {
		return
	}
	p.CurrentDownloadPath = strings.TrimSpace(p.CurrentDownloadPath)
	if p.CurrentDownloadPath == "" {
		p.CurrentDownloadPath = DefaultDownloadPath()
	}
	if p.MaxDownloads < MinMaxDownloads {
		p.MaxDownloads = MinMaxDownloads
	}
	if p.MaxDownloads > MaxMaxDownloads {
		p.MaxDownloads = MaxMaxDownloads
	}
	p.ProxyURL = strings.TrimSpace(p.ProxyURL)
}
