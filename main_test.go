package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheFilePathIsDeterministic(t *testing.T) {
	first := cacheFilePath("openmeteo", "36.8529,-75.978", "ncep_hrrr_conus", 3)
	second := cacheFilePath("openmeteo", "36.8529,-75.978", "ncep_hrrr_conus", 3)
	if first != second {
		t.Errorf("cacheFilePath() is not stable for identical input: %q != %q", first, second)
	}

	if dir := filepath.Dir(first); dir != filepath.Clean(os.TempDir()) {
		t.Errorf("cacheFilePath() = %q, want it inside %q", first, os.TempDir())
	}
	if base := filepath.Base(first); !strings.HasPrefix(base, "wego-cache-") || !strings.HasSuffix(base, ".json") {
		t.Errorf("cacheFilePath() = %q, want a wego-cache-*.json file name", first)
	}
}

// TestCacheFilePathDistinguishesInputs makes sure a cached forecast is never
// reused for a different backend, location, model or number of days.
func TestCacheFilePathDistinguishesInputs(t *testing.T) {
	base := cacheFilePath("openmeteo", "36.8529,-75.978", "", 3)

	tests := []struct {
		name                   string
		backend, location, mdl string
		numdays                int
	}{
		{"different model", "openmeteo", "36.8529,-75.978", "ncep_hrrr_conus", 3},
		{"different backend", "smhi", "36.8529,-75.978", "", 3},
		{"different location", "openmeteo", "59.33,18.07", "", 3},
		{"different numdays", "openmeteo", "36.8529,-75.978", "", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cacheFilePath(tt.backend, tt.location, tt.mdl, tt.numdays); got == base {
				t.Errorf("cacheFilePath() collides with the default cache path %q", got)
			}
		})
	}
}

// TestCacheFilePathModelsDoNotCollide guards the field separator: two
// different models must never hash to the same key.
func TestCacheFilePathModelsDoNotCollide(t *testing.T) {
	a := cacheFilePath("openmeteo", "36.8529,-75.978", "ncep_hrrr_conus", 3)
	b := cacheFilePath("openmeteo", "36.8529,-75.978", "ecmwf_ifs025", 3)
	if a == b {
		t.Errorf("cacheFilePath() returned the same path %q for two different models", a)
	}
}
