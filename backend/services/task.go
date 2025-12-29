package services

import (
	"context"

	"misty/backend/storages"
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

		ctx: ctx,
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
	return nil
}

func (t *Task) downloadAlbum() error {
	return nil
}
