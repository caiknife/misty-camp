package services

import (
	"net/url"
	"regexp"
	"strings"
)

var bandcampSubdomainPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$`)

// parseBandcampLink validates a BandCamp album or track URL by parsing it
// instead of searching for a substring, so lookalike hosts and query-string
// tricks are rejected.
func parseBandcampLink(link string) (LinkType, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return 0, ErrInputLinksAreEmpty
	}

	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" || u.Port() != "" {
		return 0, ErrInvalidBandCampLink
	}

	host := strings.ToLower(u.Hostname())
	const suffix = ".bandcamp.com"
	if !strings.HasSuffix(host, suffix) {
		return 0, ErrInvalidBandCampLink
	}
	subdomain := strings.TrimSuffix(host, suffix)
	if subdomain == "" || strings.Contains(subdomain, ".") || !bandcampSubdomainPattern.MatchString(subdomain) {
		return 0, ErrInvalidBandCampLink
	}

	path := strings.TrimSuffix(u.Path, "/")
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) != 2 || parts[1] == "" || parts[1] == "." || parts[1] == ".." {
		return 0, ErrInvalidBandCampLink
	}

	switch parts[0] {
	case "album":
		return TypeAlbum, nil
	case "track":
		return TypeSong, nil
	default:
		return 0, ErrInvalidBandCampLink
	}
}

func IsAlbumLink(link string) bool {
	kind, err := parseBandcampLink(link)
	return err == nil && kind == TypeAlbum
}

func IsSongLink(link string) bool {
	kind, err := parseBandcampLink(link)
	return err == nil && kind == TypeSong
}
