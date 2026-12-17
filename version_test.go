package main

import (
	"strings"
	"testing"
)

func TestAppVersionComesFromBuildConfig(t *testing.T) {
	v := appVersion()
	if v == "" || v == "0.0.0" {
		t.Fatalf("appVersion() = %q, want the version from build/config.yml", v)
	}
	if strings.HasPrefix(v, "v") {
		t.Fatalf("appVersion() = %q, want a version without a leading v", v)
	}
}
