package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeFileComponent(t *testing.T) {
	cases := []struct {
		in, fallback, want string
	}{
		{"That's My Kick", unknownAlbum, "That's My Kick"},
		{"AC/DC", unknownArtist, "AC, DC"},
		{"..", unknownAlbum, unknownAlbum},
		{" . ", unknownTitle, unknownTitle},
		{"...", unknownArtist, unknownArtist},
		{"CON", unknownTitle, "_CON"},
		{"lpt1.txt", unknownTitle, "_lpt1.txt"},
		{"a\x00b", unknownTitle, "ab"},
		{"\t  \n", unknownTitle, unknownTitle},
	}
	for _, tc := range cases {
		if got := sanitizeFileComponent(tc.in, tc.fallback); got != tc.want {
			t.Errorf("sanitizeFileComponent(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDownloadItemPathsCannotEscape(t *testing.T) {
	item := &DownloadItem{Title: "../../etc/passwd", Artist: "..", Album: "..", TrackNum: 1}
	base := t.TempDir()

	dir, err := safeJoin(base, item.SavePath())
	if err != nil {
		t.Fatalf("safeJoin save path: %v", err)
	}
	if dir != filepath.Join(base, unknownArtist, unknownAlbum) {
		t.Fatalf("save path = %q", dir)
	}
	file, err := safeJoin(dir, item.FileName())
	if err != nil {
		t.Fatalf("safeJoin file name: %v", err)
	}
	if rel, err := filepath.Rel(base, file); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		t.Fatalf("file escapes download root: %q (%q, %v)", file, rel, err)
	}
}

func TestSafeJoinRejectsEscape(t *testing.T) {
	base := t.TempDir()
	for _, rel := range []string{"..", "../outside", filepath.Join("a", "..", "..", "outside")} {
		if _, err := safeJoin(base, rel); err == nil {
			t.Errorf("safeJoin(%q) should have failed", rel)
		}
	}
}
