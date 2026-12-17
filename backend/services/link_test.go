package services

import "testing"

func TestIsAlbumLink(t *testing.T) {
	valid := []string{
		"https://shirttailstompers.bandcamp.com/album/thats-my-kick",
		"https://campusfive.bandcamp.com/album/hummin-to-myself",
		"https://gordonwebstermusic.bandcamp.com/album/live-in-rochester",
		"https://my-band.bandcamp.com/album/my-album/",
		"https://artist.bandcamp.com/album/slug?from=search",
	}
	for _, link := range valid {
		if !IsAlbumLink(link) {
			t.Errorf("IsAlbumLink(%q) = false, want true", link)
		}
	}

	invalid := []string{
		"",
		"http://artist.bandcamp.com/album/slug",
		"https://artist.bandcamp.com/track/slug",
		"https://evil.com/?u=https://artist.bandcamp.com/album/slug",
		"https://artist.bandcamp.com.evil.com/album/slug",
		"https://artist.bandcamp.com/album/",
		"https://artist.bandcamp.com/album/slug/extra",
		"https://artist.bandcamp.com:8443/album/slug",
		"https://user@artist.bandcamp.com/album/slug",
		"https://artist.bandcamp.com/album/..",
	}
	for _, link := range invalid {
		if IsAlbumLink(link) {
			t.Errorf("IsAlbumLink(%q) = true, want false", link)
		}
	}
}

func TestIsSongLink(t *testing.T) {
	valid := []string{
		"https://shirttailstompers.bandcamp.com/track/sweets",
		"https://campusfive.bandcamp.com/track/manhattan",
		"https://my-band.bandcamp.com/track/my-song/",
	}
	for _, link := range valid {
		if !IsSongLink(link) {
			t.Errorf("IsSongLink(%q) = false, want true", link)
		}
	}
	if IsSongLink("https://artist.bandcamp.com/album/slug") {
		t.Error("album link reported as a song link")
	}
}

func TestParseBandcampLinkErrors(t *testing.T) {
	if _, err := parseBandcampLink("   "); err != ErrInputLinksAreEmpty {
		t.Fatalf("empty link error = %v, want %v", err, ErrInputLinksAreEmpty)
	}
	if _, err := parseBandcampLink("https://example.com/foo"); err != ErrInvalidBandCampLink {
		t.Fatalf("invalid link error = %v, want %v", err, ErrInvalidBandCampLink)
	}
}
