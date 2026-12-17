package services

import (
	"errors"
	"html"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func newDoc(t *testing.T, markup string) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	return doc
}

func TestParseBandcampAlbum(t *testing.T) {
	payload := `{
		"artist": "Shirt Tail Stompers",
		"item_type": "album",
		"current": {"title": "That's My Kick"},
		"trackinfo": [
			{"file": {"mp3-128": "https://files.test/1.mp3"}, "title": "Sweets", "track_num": 1},
			{"file": {"mp3-128": "https://files.test/1.mp3"}, "title": "Sweets (duplicate)", "track_num": 1},
			{"file": {"mp3-128": "https://files.test/2.mp3"}, "title": "Doggin' Around", "track_num": 2},
			{"file": {"mp3-128": ""}, "title": "No stream", "track_num": 3}
		]
	}`
	markup := `<html><body>
		<div id="name-section"><h2 class="trackTitle"> That's My Kick </h2><h3>by <span><a href="/">Shirt Tail Stompers</a></span></h3></div>
		<div id="tralbumArt"><a href="https://files.test/cover.jpg"><img src="x"></a></div>
		<script type="text/javascript" data-tralbum="` + html.EscapeString(payload) + `"></script>
	</body></html>`

	items, err := parseBandcampRelease(newDoc(t, markup), TypeAlbum)
	if err != nil {
		t.Fatalf("parseBandcampRelease: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2 (duplicate and empty links skipped)", len(items))
	}
	first := items[0]
	if first.Title != "Sweets" || first.Album != "That's My Kick" || first.Artist != "Shirt Tail Stompers" {
		t.Fatalf("unexpected first item: %+v", first)
	}
	if first.Cover != "https://files.test/cover.jpg" || first.TrackNum != 1 {
		t.Fatalf("cover/track number wrong: %+v", first)
	}
	if items[1].Title != "Doggin' Around" || items[1].Link != "https://files.test/2.mp3" {
		t.Fatalf("unexpected second item: %+v", items[1])
	}
}

func TestParseBandcampTrack(t *testing.T) {
	payload := `{
		"artist": "Shirt Tail Stompers",
		"item_type": "track",
		"current": {"title": "Sweets"},
		"trackinfo": [{"file": {"mp3-128": "https://files.test/sweets.mp3"}, "title": "Sweets", "track_num": 1}]
	}`
	markup := `<html><body>
		<div id="name-section"><h2 class="trackTitle">Sweets</h2><h3 class="albumTitle">from <span><a href="/album/x"><span class="fromAlbum">That's My Kick</span></a></span> by <span><a href="/">Shirt Tail Stompers</a></span></h3></div>
		<div id="tralbumArt"><a href="https://files.test/cover.jpg"><img src="x"></a></div>
		<script data-tralbum="` + html.EscapeString(payload) + `"></script>
	</body></html>`

	items, err := parseBandcampRelease(newDoc(t, markup), TypeSong)
	if err != nil {
		t.Fatalf("parseBandcampRelease: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	item := items[0]
	if item.Title != "Sweets" || item.Album != "That's My Kick" || item.Artist != "Shirt Tail Stompers" {
		t.Fatalf("unexpected item: %+v", item)
	}
}

func TestParseBandcampTrackFallsBackToPageTitle(t *testing.T) {
	payload := `{"artist": "Artist", "item_type": "track", "trackinfo": [{"file": {"mp3-128": "https://files.test/a.mp3"}, "title": "", "track_num": 1}]}`
	markup := `<div id="name-section"><h2 class="trackTitle">Fallback Song</h2><h3><a href="/">Artist</a></h3></div>
		<script data-tralbum="` + html.EscapeString(payload) + `"></script>`

	items, err := parseBandcampRelease(newDoc(t, markup), TypeSong)
	if err != nil {
		t.Fatalf("parseBandcampRelease: %v", err)
	}
	if items[0].Title != "Fallback Song" || items[0].Album != "Fallback Song" {
		t.Fatalf("fallback title/album wrong: %+v", items[0])
	}
}

func TestParseBandcampPageErrors(t *testing.T) {
	if _, err := parseBandcampRelease(newDoc(t, `<html></html>`), TypeAlbum); !errors.Is(err, ErrParsePageFailed) {
		t.Fatalf("missing data-tralbum error = %v, want ErrParsePageFailed", err)
	}
	if _, err := parseBandcampRelease(newDoc(t, `<script data-tralbum="{not json"></script>`), TypeAlbum); !errors.Is(err, ErrParsePageFailed) {
		t.Fatalf("invalid JSON error = %v, want ErrParsePageFailed", err)
	}
	if _, err := parseBandcampRelease(newDoc(t, `<script data-tralbum='{"trackinfo":[]}'></script>`), TypeAlbum); !errors.Is(err, ErrNoTracksFound) {
		t.Fatalf("empty trackinfo error = %v, want ErrNoTracksFound", err)
	}
}
