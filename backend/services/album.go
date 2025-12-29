package services

import (
	"context"
	"fmt"
	"strings"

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

type Album struct {
	Title         string                     `json:"title"`
	Artist        string                     `json:"artist"`
	Cover         string                     `json:"cover"`
	URL           string                     `json:"url"`
	DownloadItems types.Slice[*DownloadItem] `json:"download_items"`

	c     *colly.Collector
	ctx   context.Context
	store *storages.PreferenceStorage
}

func (a *Album) String() string {
	toString, _ := fjson.MarshalToString(a)
	return toString
}

func NewAlbum(link string, ctx context.Context) *Album {
	album := &Album{
		ctx:   ctx,
		store: storages.NewPreferenceStorage(),

		URL:           link,
		DownloadItems: types.Slice[*DownloadItem]{},
	}
	album.initCollector()
	return album
}

func (a *Album) Fetch() error {
	pref := a.store.Get()
	if pref.UseProxy && pref.ProxyURL != "" {
		err := a.c.SetProxy(pref.ProxyURL)
		if err != nil {
			return errors.WithMessage(err, "设置代理异常，请检查")
		}
	}
	err := a.c.Visit(a.URL)
	if err != nil {
		err = errors.WithMessage(err, "抓取页面失败，请重试")
		return err
	}
	return nil
}

func (a *Album) Info() string {
	songList := lo.Map[*DownloadItem, string](a.DownloadItems, func(item *DownloadItem, index int) string {
		return fmt.Sprintf("%02d-%s", item.TrackNum, item.Title)
	})
	return fmt.Sprintf("艺人[%s] 专辑[%s] 曲目[%s]", a.Artist, a.Title, strings.Join(songList, ", "))
}

func (a *Album) initCollector() {
	a.c = colly.NewCollector()

	a.c.OnRequest(func(r *colly.Request) {
		ncmdl.AppLogger.Infoln("正在解析专辑", r.URL.String())
		m := types2.NewMessage("解析", fmt.Sprintf("正在解析专辑 %s", r.URL.String()))
		runtime.EventsEmit(a.ctx, enums.Download.String(), m.String())
	})

	a.c.OnHTML("div#name-section", func(e *colly.HTMLElement) {
		albumTitle := e.ChildText("h2.trackTitle")
		albumArtist := e.ChildText("h3 > span > a")
		a.Title = albumTitle
		a.Artist = albumArtist
	})

	a.c.OnHTML("div#tralbumArt", func(e *colly.HTMLElement) {
		albumCover := e.ChildAttr("a", "href")
		a.Cover = albumCover
	})

	a.c.OnHTML("script[data-tralbum]", func(e *colly.HTMLElement) {
		albumData := e.Attr("data-tralbum")
		albumJSON := AlbumJSON{}
		_ = fjson.UnmarshalFromString(albumData, &albumJSON)
		for _, s := range albumJSON.TrackInfo {
			a.DownloadItems = append(a.DownloadItems, &DownloadItem{
				Title:    s.Title,
				Album:    a.Title,
				Artist:   a.Artist,
				Cover:    a.Cover,
				TrackNum: s.TrackNum,
				Link:     s.File.MP3,
			})
		}
	})
}

type AlbumJSON struct {
	TrackInfo []struct {
		File struct {
			MP3 string `json:"mp3-128"`
		} `json:"file"`
		Title    string `json:"title"`
		TrackNum int    `json:"track_num"`
	} `json:"trackinfo"`
}
