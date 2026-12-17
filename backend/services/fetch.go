package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/caiknife/misty-camp/backend/enums"
)

const maxPageSize = 8 << 20

type tralbumFile struct {
	MP3 string `json:"mp3-128"`
}

type tralbumTrack struct {
	File     tralbumFile `json:"file"`
	Title    string      `json:"title"`
	TrackNum int         `json:"track_num"`
	Artist   string      `json:"artist"`
}

type tralbumPayload struct {
	Artist   string `json:"artist"`
	ItemType string `json:"item_type"`
	Current  struct {
		Title  string `json:"title"`
		Artist string `json:"artist"`
	} `json:"current"`
	TrackInfo []tralbumTrack `json:"trackinfo"`
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// fetchDownloadItems loads a BandCamp page and returns the tracks to download.
// One request is used for both album and track pages; parsing happens only
// after all metadata has been collected, so handler order cannot leave items
// with empty artist or cover fields.
func (t *Task) fetchDownloadItems() ([]*DownloadItem, error) {
	noun := "专辑"
	if t.LinkType == TypeSong {
		noun = "单曲"
	}
	emit(enums.Download, "解析", fmt.Sprintf("正在解析%s %s", noun, t.Link))

	ctx, cancel := context.WithTimeout(context.Background(), scrapeTimeout)
	defer cancel()

	resp, err := t.client.R().
		SetContext(ctx).
		SetResponseBodyLimit(maxPageSize).
		Get(t.Link)
	if err != nil {
		return nil, fmt.Errorf("抓取页面失败，请重试: %w", err)
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("抓取页面失败，请重试: HTTP %d", resp.StatusCode())
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(resp.Body()))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParsePageFailed, err)
	}
	return parseBandcampRelease(doc, t.LinkType)
}

func parseBandcampRelease(doc *goquery.Document, kind LinkType) ([]*DownloadItem, error) {
	switch kind {
	case TypeAlbum, TypeSong:
	default:
		return nil, ErrInvalidLinkType
	}

	script := doc.Find("script[data-tralbum]").First()
	raw, ok := script.Attr("data-tralbum")
	if !ok || strings.TrimSpace(raw) == "" {
		return nil, ErrParsePageFailed
	}
	var payload tralbumPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParsePageFailed, err)
	}
	if len(payload.TrackInfo) == 0 {
		return nil, ErrNoTracksFound
	}

	pageTitle := cleanText(doc.Find("div#name-section h2.trackTitle").First().Text())
	if pageTitle == "" {
		pageTitle = cleanText(payload.Current.Title)
	}

	artist := cleanText(doc.Find("div#name-section h3 a").Last().Text())
	if artist == "" {
		artist = cleanText(payload.Artist)
	}
	if artist == "" {
		artist = cleanText(payload.Current.Artist)
	}

	cover, _ := doc.Find("div#tralbumArt a").First().Attr("href")
	cover = strings.TrimSpace(cover)
	if cover == "" {
		meta, _ := doc.Find(`meta[property="og:image"]`).First().Attr("content")
		cover = strings.TrimSpace(meta)
	}

	album := pageTitle
	if kind == TypeSong {
		album = cleanText(doc.Find("div#name-section h3.albumTitle span.fromAlbum").First().Text())
		if album == "" {
			album = cleanText(doc.Find(`div#name-section h3.albumTitle a[href*="/album/"]`).First().Text())
		}
		if album == "" {
			album = pageTitle
		}
	}

	items := make([]*DownloadItem, 0, len(payload.TrackInfo))
	seen := make(map[string]struct{}, len(payload.TrackInfo))
	for _, track := range payload.TrackInfo {
		link := strings.TrimSpace(track.File.MP3)
		if link == "" {
			continue
		}
		if _, duplicate := seen[link]; duplicate {
			continue
		}
		seen[link] = struct{}{}

		title := cleanText(track.Title)
		if title == "" {
			title = pageTitle
		}
		trackArtist := cleanText(track.Artist)
		if trackArtist == "" {
			trackArtist = artist
		}

		items = append(items, &DownloadItem{
			Title:    title,
			Album:    album,
			Artist:   trackArtist,
			Cover:    cover,
			TrackNum: track.TrackNum,
			Link:     link,
		})
	}
	if len(items) == 0 {
		return nil, ErrNoTracksFound
	}
	return items, nil
}
