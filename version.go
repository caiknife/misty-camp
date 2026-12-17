package main

import (
	_ "embed"
	"regexp"
)

// buildConfigYAML is embedded so the running app knows the same version that
// the release workflows write into build/config.yml.
//
//go:embed build/config.yml
var buildConfigYAML []byte

var appVersionPattern = regexp.MustCompile(`(?m)^  version:\s*["']?([0-9A-Za-z.+-]+)`)

func appVersion() string {
	if match := appVersionPattern.FindSubmatch(buildConfigYAML); len(match) > 1 {
		return string(match[1])
	}
	return "0.0.0"
}
