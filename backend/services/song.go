package services

import (
	"context"
	"fmt"

	"github.com/caiknife/mp3lister/lib/fjson"
	"github.com/caiknife/mp3lister/lib/types"
	"github.com/caiknife/ncmdl/v2"
	"github.com/gocolly/colly/v2"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"misty/backend/enums"
	"misty/backend/storages"
	types2 "misty/backend/types"
)

type Song struct {
	Title         string                     `json:"title"`
	Album         string                     `json:"album"`
	Artist        string                     `json:"artist"`
	Cover         string                     `json:"cover"`
	URL           string                     `json:"url"`
	DownloadItems types.Slice[*DownloadItem] `json:"download_items"`

	c     *colly.Collector
	ctx   context.Context
	store *storages.PreferenceStorage
}

func (s *Song) String() string {
	toString, _ := fjson.MarshalToString(s)
	return toString
}

func NewSong(link string, ctx context.Context) *Song {
	song := &Song{
		ctx:   ctx,
		store: storages.NewPreferenceStorage(),

		URL:           link,
		DownloadItems: types.Slice[*DownloadItem]{},
	}
	song.initCollector()
	return song
}

func (s *Song) Fetch() error {
	pref := s.store.Get()
	if pref.UseProxy && pref.ProxyURL != "" {
		err := s.c.SetProxy(pref.ProxyURL)
		if err != nil {
			return errors.WithMessage(err, "设置代理异常，请检查")
		}
	}

	err := s.c.Visit(s.URL)
	if err != nil {
		err = errors.WithMessage(err, "抓取页面失败，请重试")
		return err
	}
	return nil
}

func (s *Song) Info() string {
	return fmt.Sprintf("艺人[%s] 专辑[%s] 曲目[%s]", s.Artist, s.Album, s.Title)
}

func (s *Song) initCollector() {
	s.c = colly.NewCollector()

	s.c.OnRequest(func(r *colly.Request) {
		ncmdl.AppLogger.Infoln("正在解析单曲", r.URL.String())
		m := types2.NewMessage("解析", fmt.Sprintf("正在解析专辑 %s", r.URL.String()))
		runtime.EventsEmit(s.ctx, enums.Download.String(), m.String())
	})

	s.c.OnHTML("div#name-section", func(e *colly.HTMLElement) {
		songTitle := e.ChildText("h2.trackTitle")
		songAlbum := e.ChildText("h3.albumTitle > span > a > span.fromAlbum")
		songArtist := e.ChildText("h3.albumTitle > span:last-child > a")
		s.Title = songTitle
		s.Album = lo.Ternary[string](songAlbum == "", songTitle, songAlbum)
		s.Artist = songArtist
	})

	s.c.OnHTML("div#tralbumArt", func(e *colly.HTMLElement) {
		songCover := e.ChildAttr("a", "href")
		s.Cover = songCover
	})

	s.c.OnHTML("script[data-tralbum]", func(e *colly.HTMLElement) {
		songData := e.Attr("data-tralbum")
		songJSON := SongJSON{}
		_ = fjson.UnmarshalFromString(songData, &songJSON)
		for _, t := range songJSON.TrackInfo {
			s.DownloadItems = append(s.DownloadItems, &DownloadItem{
				Title:    s.Title,
				Album:    s.Album,
				Artist:   s.Artist,
				Cover:    s.Cover,
				TrackNum: t.TrackNum,
				Link:     t.File.MP3,
			})
		}
	})
}

type SongJSON struct {
	TrackInfo []struct {
		File struct {
			MP3 string `json:"mp3-128"`
		} `json:"file"`
		Title    string `json:"title"`
		TrackNum int    `json:"track_num"`
	} `json:"trackinfo"`
}
