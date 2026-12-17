package services

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/go-resty/resty/v2"
)

type coverImage struct {
	data []byte
	mime string
}

type coverCall struct {
	once  sync.Once
	image *coverImage
	err   error
}

// coverCache fetches a cover image at most once. Every track on an album
// shares the same cover URL; single-flight caching avoids downloading it once
// per track.
type coverCache struct {
	client *resty.Client

	mu    sync.Mutex
	calls map[string]*coverCall
}

func newCoverCache(client *resty.Client) *coverCache {
	return &coverCache{client: client, calls: make(map[string]*coverCall)}
}

func (c *coverCache) get(url string) (*coverImage, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, nil
	}

	c.mu.Lock()
	call := c.calls[url]
	if call == nil {
		call = &coverCall{}
		c.calls[url] = call
	}
	c.mu.Unlock()

	call.once.Do(func() {
		resp, err := c.client.R().Get(url)
		if err != nil {
			call.err = fmt.Errorf("发送请求失败: %w", err)
			return
		}
		if !resp.IsSuccess() {
			call.err = fmt.Errorf("下载封面文件失败: HTTP %d", resp.StatusCode())
			return
		}
		data := resp.Body()
		if len(data) == 0 {
			call.err = errors.New("下载封面文件失败: 空文件")
			return
		}
		mime := strings.TrimSpace(strings.Split(resp.Header().Get("Content-Type"), ";")[0])
		if mime == "" {
			mime = "image/jpeg"
		}
		call.image = &coverImage{data: data, mime: mime}
	})
	return call.image, call.err
}
