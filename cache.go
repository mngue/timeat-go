package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type cacheEntry struct {
	Timezone string `json:"timezone"`
	City     string `json:"city"`
}

func cachePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "timeat", "cache.json")
}

func loadCache() map[string]cacheEntry {
	data, err := os.ReadFile(cachePath())
	if err != nil {
		return make(map[string]cacheEntry)
	}
	var cache map[string]cacheEntry
	if err := json.Unmarshal(data, &cache); err != nil {
		return make(map[string]cacheEntry)
	}
	return cache
}

func saveCache(cache map[string]cacheEntry) {
	path := cachePath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return
	}
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return
	}
}
