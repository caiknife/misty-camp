package services

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bogem/id3v2/v2"
	"github.com/go-resty/resty/v2"

	"github.com/caiknife/misty-camp/backend/enums"
	"github.com/caiknife/misty-camp/backend/storages"
	apptypes "github.com/caiknife/misty-camp/backend/types"
)

const (
	scrapeTimeout    = 30 * time.Second
	downloadTimeout  = 5 * time.Minute
	httpRetryCount   = 2
	retryWaitTime    = 400 * time.Millisecond
	retryMaxWaitTime = 3 * time.Second
	userAgent        = "MistyCamp/1.0"
)

type LinkType int

const (
	TypeSong LinkType = iota + 1
	TypeAlbum
)

type Task struct {
	LinkType LinkType `json:"link_type"`
	Link     string   `json:"link"`

	pref   *apptypes.Preference
	client *resty.Client
	covers *coverCache
}

func newHTTPClient(pref *apptypes.Preference) (*resty.Client, error) {
	client := resty.New().
		SetTimeout(downloadTimeout).
		SetRetryCount(httpRetryCount).
		SetRetryWaitTime(retryWaitTime).
		SetRetryMaxWaitTime(retryMaxWaitTime).
		SetHeader("User-Agent", userAgent)
	client.AddRetryCondition(func(resp *resty.Response, err error) bool {
		if err != nil {
			return true
		}
		if resp == nil {
			return false
		}
		code := resp.StatusCode()
		return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
	})

	if pref.UseProxy && strings.TrimSpace(pref.ProxyURL) != "" {
		proxyURL := strings.TrimSpace(pref.ProxyURL)
		parsed, err := url.Parse(proxyURL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			if err == nil {
				err = fmt.Errorf("invalid proxy URL %q", proxyURL)
			}
			return nil, fmt.Errorf("设置代理异常，请检查: %w", err)
		}
		client.SetProxy(proxyURL)
	}
	return client, nil
}

func NewTask(link string) (*Task, error) {
	link = strings.TrimSpace(link)
	kind, err := parseBandcampLink(link)
	if err != nil {
		return nil, err
	}

	pref := storages.NewPreferenceStorage().Get()
	client, err := newHTTPClient(pref)
	if err != nil {
		return nil, err
	}

	return &Task{
		LinkType: kind,
		Link:     link,
		pref:     pref,
		client:   client,
		covers:   newCoverCache(client),
	}, nil
}

func (t *Task) Start() error {
	items, err := t.fetchDownloadItems()
	if err != nil {
		return err
	}
	return t.asyncDownload(items)
}

func (t *Task) asyncDownload(items []*DownloadItem) error {
	return runDownloadWorkers(items, t.pref.MaxDownloads, func(item *DownloadItem) error {
		err := t.downloadFile(item)
		if err != nil {
			emit(enums.Errors, "下载失败", err.Error())
		}
		return err
	})
}

// runDownloadWorkers runs work for every item with at most maxWorkers
// concurrent goroutines. It waits for all of them and reports an aggregate
// error when some or all of the work failed.
func runDownloadWorkers(items []*DownloadItem, maxWorkers int, work func(*DownloadItem) error) error {
	if len(items) == 0 {
		return ErrNoTracksFound
	}
	if maxWorkers < apptypes.MinMaxDownloads {
		maxWorkers = apptypes.MinMaxDownloads
	}
	if maxWorkers > apptypes.MaxMaxDownloads {
		maxWorkers = apptypes.MaxMaxDownloads
	}

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	total, failed := 0, 0

	for _, item := range items {
		if item == nil {
			continue
		}
		total++
		wg.Add(1)
		sem <- struct{}{}
		go func(item *DownloadItem) {
			defer wg.Done()
			defer func() { <-sem }()

			if err := work(item); err != nil {
				mu.Lock()
				failed++
				mu.Unlock()
			}
		}(item)
	}
	wg.Wait()

	switch {
	case total == 0:
		return ErrNoTracksFound
	case failed == 0:
		return nil
	case failed == total:
		return ErrDownloadFailed
	default:
		return ErrPartialDownloadFailed
	}
}

func (t *Task) outputPaths(item *DownloadItem) (dir, file string, err error) {
	base := strings.TrimSpace(t.pref.CurrentDownloadPath)
	if base == "" {
		return "", "", ErrInvalidDownloadPath
	}
	dir, err = safeJoin(base, item.SavePath())
	if err != nil {
		return "", "", err
	}
	file, err = safeJoin(dir, item.FileName())
	if err != nil {
		return "", "", err
	}
	return dir, file, nil
}

func (t *Task) downloadFile(item *DownloadItem) error {
	url := strings.TrimSpace(item.Link)
	if url == "" {
		return ErrDownloadLinkIsEmpty
	}

	dir, mp3File, err := t.outputPaths(item)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建下载目录失败，请检查目录权限: %w", err)
	}

	if info, err := os.Stat(mp3File); err == nil {
		if info.Size() > 0 {
			emit(enums.Download, "文件已存在", fmt.Sprintf("%s 文件已经存在", item.FileName()))
			return nil
		}
		if err := os.Remove(mp3File); err != nil {
			return fmt.Errorf("清理无效文件失败: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("检查下载文件失败: %w", err)
	}

	emit(enums.Download, "开始下载", fmt.Sprintf("开始下载文件 %s", item.FileName()))

	// Download and tag in a temp file first. A failed or interrupted download
	// can therefore never be mistaken for a complete song on the next run.
	tmp, err := os.CreateTemp(dir, ".misty-download-*.part")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer os.Remove(tmpPath)

	resp, err := t.client.R().SetOutput(tmpPath).Get(url)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("下载mp3文件失败: HTTP %d", resp.StatusCode())
	}
	info, err := os.Stat(tmpPath)
	if err != nil {
		return fmt.Errorf("下载mp3文件失败: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("下载mp3文件失败: 空文件")
	}

	if err := t.writeTag(tmpPath, item); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return fmt.Errorf("设置文件权限失败: %w", err)
	}
	if err := os.Rename(tmpPath, mp3File); err != nil {
		return fmt.Errorf("保存mp3文件失败: %w", err)
	}
	return nil
}

func (t *Task) writeTag(mp3File string, item *DownloadItem) error {
	emit(enums.Download, "写入标签", fmt.Sprintf("正在写入标签 %s", item.FileName()))

	tag, err := id3v2.Open(mp3File, id3v2.Options{Parse: true})
	if err != nil {
		return fmt.Errorf("读取mp3文件失败: %w", err)
	}
	defer tag.Close()

	tag.SetDefaultEncoding(id3v2.EncodingUTF8)
	tag.SetAlbum(item.Album)
	tag.SetTitle(item.Title)
	tag.SetArtist(item.AllArtistsTag())
	tag.AddTextFrame("TRCK", id3v2.EncodingUTF8, strconv.Itoa(item.TrackNum))

	if coverURL := item.CoverURL(); coverURL != "" {
		cover, err := t.covers.get(coverURL)
		if err != nil {
			return err
		}
		if cover != nil {
			tag.AddAttachedPicture(id3v2.PictureFrame{
				Encoding:    id3v2.EncodingUTF8,
				MimeType:    cover.mime,
				PictureType: id3v2.PTFrontCover,
				Description: item.Album,
				Picture:     cover.data,
			})
		}
	}

	if err := tag.Save(); err != nil {
		return fmt.Errorf("写入mp3标签失败: %w", err)
	}
	return nil
}
