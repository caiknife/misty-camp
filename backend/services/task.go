package services

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/bogem/id3v2/v2"
	"github.com/caiknife/mp3lister/lib/types"
	"github.com/duke-git/lancet/v2/fileutil"
	"github.com/go-resty/resty/v2"
	"github.com/panjf2000/ants/v2"
	"github.com/pkg/errors"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"misty/backend/enums"
	"misty/backend/storages"
	types2 "misty/backend/types"
)

type LinkType int

const (
	TypeSong LinkType = iota + 1
	TypeAlbum
)

type Task struct {
	LinkType LinkType `json:"link_type"`
	Link     string   `json:"link"`

	store *storages.PreferenceStorage
	ctx   context.Context
	r     *resty.Client
}

func NewTask(link string, ctx context.Context) (*Task, error) {
	var linkType LinkType
	switch {
	case IsSongLink(link):
		linkType = TypeSong
	case IsAlbumLink(link):
		linkType = TypeAlbum
	default:
		return nil, ErrInvalidBandCampLink
	}
	t := &Task{
		LinkType: linkType,
		Link:     link,

		ctx:   ctx,
		r:     resty.New(),
		store: storages.NewPreferenceStorage(),
	}

	return t, nil
}

func (t *Task) Start() error {
	switch t.LinkType {
	case TypeSong:
		return t.downloadSong()
	case TypeAlbum:
		return t.downloadAlbum()
	default:
		return ErrInvalidLinkType
	}
}

func (t *Task) downloadSong() error {
	s := NewSong(t.Link, t.ctx)
	err := s.Fetch()
	if err != nil {
		return err
	}
	err = t.asyncDownload(s.DownloadItems)
	if err != nil {
		return err
	}
	return nil
}

func (t *Task) downloadAlbum() error {
	a := NewAlbum(t.Link, t.ctx)
	err := a.Fetch()
	if err != nil {
		return err
	}
	err = t.asyncDownload(a.DownloadItems)
	if err != nil {
		return err
	}
	return nil
}

func (t *Task) asyncDownload(items types.Slice[*DownloadItem]) error {
	pref := t.store.Get()
	pool, err := ants.NewPool(pref.MaxDownloads)
	if err != nil {
		return errors.WithMessage(err, "初始化下载失败")
	}
	defer pool.Release()

	if pref.UseProxy && pref.ProxyURL != "" {
		t.r.SetProxy(pref.ProxyURL)
	}

	wg := &sync.WaitGroup{}
	items.ForEach(func(item *DownloadItem, i int) {
		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			err := t.downloadFile(item.Link, item)
			if err != nil {
				// 发送通知
				m := types2.NewMessage("下载失败", err.Error())
				runtime.EventsEmit(t.ctx, enums.Errors.String(), m.String())
			}
		})
		if err != nil {
			// 发送通知
			m := types2.NewMessage("创建下载任务失败", err.Error())
			runtime.EventsEmit(t.ctx, enums.Errors.String(), m.String())
		}
	})

	wg.Wait()
	return nil
}

func (t *Task) downloadFile(url string, item *DownloadItem) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return ErrDownloadLinkIsEmpty
	}
	pref := t.store.Get()
	path := filepath.Join(pref.CurrentDownloadPath, item.SavePath())
	if !fileutil.IsExist(path) {
		err := fileutil.CreateDir(path)
		if err != nil {
			return errors.WithMessage(err, "创建下载目录失败，请检查目录权限")
		}
	}

	mp3File := filepath.Join(path, item.FileName())
	if fileutil.IsExist(mp3File) {
		// 下载文件已经存在，发个通知
		m := types2.NewMessage("文件已存在", fmt.Sprintf("%s 文件已经存在", item.FileName()))
		runtime.EventsEmit(t.ctx, enums.Download.String(), m.String())
		return nil
	}
	// 下载文件
	m := types2.NewMessage("开始下载", fmt.Sprintf("开始下载文件 %s", item.FileName()))
	runtime.EventsEmit(t.ctx, enums.Download.String(), m.String())
	response, err := t.r.R().Get(url)
	if err != nil {
		return errors.WithMessage(err, "发送请求失败")
	}
	if !response.IsSuccess() {
		return errors.New("下载mp3文件失败")
	}
	err = fileutil.WriteBytesToFile(mp3File, response.Body())
	if err != nil {
		return errors.WithMessage(err, "写入mp3文件失败")
	}

	err = t.writeTag(mp3File, item)
	if err != nil {
		return err
	}
	return nil
}

func (t *Task) writeTag(mp3File string, item *DownloadItem) error {
	m := types2.NewMessage("写入标签", fmt.Sprintf("正在写入标签 %s", item.FileName()))
	runtime.EventsEmit(t.ctx, enums.Download.String(), m.String())
	open, err := id3v2.Open(mp3File, id3v2.Options{Parse: true})
	if err != nil {
		return errors.WithMessage(err, "读取mp3文件失败")
	}
	defer open.Close()

	open.SetDefaultEncoding(id3v2.EncodingUTF8)
	open.SetAlbum(item.Album)
	open.SetTitle(item.Title)
	open.SetArtist(item.AllArtistsTag())
	open.AddTextFrame("TRCK", id3v2.EncodingUTF8, fmt.Sprintf("%2d", item.TrackNum))

	// 专辑封面图片
	response, err := t.r.R().Get(item.CoverURL())
	if err != nil {
		return errors.WithMessage(err, "发送请求失败")
	}
	if !response.IsSuccess() {
		return errors.New("下载封面文件失败")
	}
	cover := id3v2.PictureFrame{
		Encoding:    id3v2.EncodingUTF8,
		MimeType:    "image/jpeg",
		PictureType: id3v2.PTFrontCover,
		Description: item.Album,
		Picture:     response.Body(),
	}
	open.AddAttachedPicture(cover)

	// 保存
	err = open.Save()
	if err != nil {
		return errors.WithMessage(err, "写入mp3标签失败")
	}
	return nil
}
