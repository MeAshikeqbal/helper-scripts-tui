package services

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"
)

func cacheFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "scripts.json"
	}

	path := filepath.Join(dir, "helper-scripts-tui")
	_ = os.MkdirAll(path, 0o755)

	return filepath.Join(path, "scripts.json")
}

func SaveCache(scripts []types.Script) {
	file := cacheFile()

	f, err := os.Create(file)
	if err != nil {
		return
	}
	defer f.Close()

	_ = json.NewEncoder(f).Encode(scripts)
}

func LoadCache() ([]types.Script, error) {
	file := cacheFile()

	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var scripts []types.Script
	err = json.NewDecoder(f).Decode(&scripts)

	return scripts, err
}
