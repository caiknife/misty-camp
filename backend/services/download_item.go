package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	unknownArtist = "Unknown Artist"
	unknownAlbum  = "Unknown Album"
	unknownTitle  = "Untitled"
)

type DownloadItem struct {
	Title    string `json:"title"`
	Album    string `json:"album"`
	Artist   string `json:"artist"`
	Cover    string `json:"cover"`
	TrackNum int    `json:"track_num"`
	Link     string `json:"link"`
}

func (d *DownloadItem) CoverURL() string {
	return strings.TrimSpace(d.Cover)
}

func (d *DownloadItem) AllArtistsTag() string {
	return d.Artist
}

func (d *DownloadItem) String() string {
	data, err := json.Marshal(d)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// Characters that are not allowed in file names on at least one supported
// platform. They have historically been replaced with a comma and a space so
// existing download folders keep their names.
var replacer = strings.NewReplacer(
	"<", ", ",
	">", ", ",
	":", ", ",
	"\"", ", ",
	"/", ", ",
	"\\", ", ",
	"|", ", ",
	"*", ", ",
	"?", ", ",
)

func sanitizeFileComponent(value, fallback string) string {
	value = replacer.Replace(value)
	value = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, value)
	value = strings.TrimSpace(value)
	// Windows silently drops trailing dots and spaces; strip them explicitly so
	// the file name the app displays is the one on disk.
	value = strings.TrimRight(value, ". ")
	if value == "" || value == "." || value == ".." {
		return fallback
	}
	if isWindowsReservedName(value) {
		return "_" + value
	}
	return value
}

func isWindowsReservedName(name string) bool {
	base := name
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch strings.ToUpper(strings.TrimSpace(base)) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	default:
		return false
	}
}

func (d *DownloadItem) SavePath() string {
	artist := sanitizeFileComponent(d.Artist, unknownArtist)
	album := sanitizeFileComponent(d.Album, unknownAlbum)
	return filepath.Join(artist, album)
}

func (d *DownloadItem) FileName() string {
	title := sanitizeFileComponent(d.Title, unknownTitle)
	artist := sanitizeFileComponent(d.Artist, unknownArtist)
	return fmt.Sprintf("%02d - %s - %s.mp3", d.TrackNum, artist, title)
}

func (d *DownloadItem) SaveFileName() string {
	return filepath.Join(d.SavePath(), d.FileName())
}

// safeJoin joins path elements under base and refuses anything that would
// resolve outside that directory (a last line of defence after sanitising the
// metadata-derived components).
func safeJoin(base string, parts ...string) (string, error) {
	base = filepath.Clean(base)
	if base == "" || base == "." {
		return "", ErrInvalidDownloadPath
	}
	elements := append([]string{base}, parts...)
	target := filepath.Join(elements...)
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", ErrInvalidDownloadPath
	}
	return target, nil
}
