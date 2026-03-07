package services

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"
)

func metadataCacheFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "metadata.json"
	}

	path := filepath.Join(dir, "helper-scripts-tui")
	_ = os.MkdirAll(path, 0o755)

	return filepath.Join(path, "metadata.json")
}

func SaveMetadataCache(cache map[string]types.Metadata) {
	file := metadataCacheFile()

	f, err := os.Create(file)
	if err != nil {
		return
	}
	defer f.Close()

	_ = json.NewEncoder(f).Encode(cache)
}

func LoadMetadataCache() (map[string]types.Metadata, error) {
	file := metadataCacheFile()

	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cache map[string]types.Metadata
	err = json.NewDecoder(f).Decode(&cache)
	if err != nil {
		return nil, err
	}

	return cache, nil
}
