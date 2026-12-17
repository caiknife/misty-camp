package services

import (
	"errors"
	"testing"
)

func TestDownloadServiceRejectsConcurrentTask(t *testing.T) {
	service := NewDownloadService()
	service.mu.Lock()
	_, err := service.StartDownload("https://artist.bandcamp.com/track/slug")
	service.mu.Unlock()
	if !errors.Is(err, ErrDownloadInProgress) {
		t.Fatalf("StartDownload while busy error = %v, want ErrDownloadInProgress", err)
	}
}

func TestDownloadServiceRejectsEmptyLinkWithoutNetwork(t *testing.T) {
	service := NewDownloadService()
	_, err := service.StartDownload("   ")
	if !errors.Is(err, ErrInputLinksAreEmpty) {
		t.Fatalf("StartDownload(empty) error = %v, want ErrInputLinksAreEmpty", err)
	}
}
