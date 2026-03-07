package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func cacheFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "scripts.json"
	}

	path := filepath.Join(dir, "pve-hub")
	_ = os.MkdirAll(path, 0o755)

	return filepath.Join(path, "scripts.json")
}

func saveCache(scripts []Script) {
	file := cacheFile()

	f, err := os.Create(file)
	if err != nil {
		return
	}
	defer f.Close()

	_ = json.NewEncoder(f).Encode(scripts)
}

func loadCache() ([]Script, error) {
	file := cacheFile()

	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var scripts []Script
	err = json.NewDecoder(f).Decode(&scripts)

	return scripts, err
}
