package services

import "errors"

var (
	ErrInputLinksAreEmpty    = errors.New("请输入下载链接")
	ErrInvalidBandCampLink   = errors.New("请输入正确的BandCamp链接")
	ErrInvalidLinkType       = errors.New("该链接不能下载歌曲")
	ErrDownloadLinkIsEmpty   = errors.New("下载链接为空")
	ErrNoTracksFound         = errors.New("未找到可下载的曲目")
	ErrParsePageFailed       = errors.New("页面解析失败，请重试")
	ErrDownloadFailed        = errors.New("下载失败，请查看下载日志")
	ErrPartialDownloadFailed = errors.New("部分文件下载失败，请查看下载日志")
	ErrDownloadInProgress    = errors.New("已有下载任务正在进行中")
	ErrInvalidDownloadPath   = errors.New("下载路径无效")
)
