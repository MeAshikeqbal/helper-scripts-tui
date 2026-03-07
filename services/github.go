package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"
)

type treeResponse struct {
	Tree []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	} `json:"tree"`
}

func FetchScripts() ([]types.Script, error) {
	url := "https://api.github.com/repos/community-scripts/ProxmoxVE/git/trees/main?recursive=1"
	base := "https://raw.githubusercontent.com/community-scripts/ProxmoxVE/main/"
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data treeResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	var scripts []types.Script

	for _, file := range data.Tree {
		if strings.HasSuffix(file.Path, ".sh") &&
			(strings.HasPrefix(file.Path, "ct/") ||
				strings.HasPrefix(file.Path, "vm/") ||
				strings.HasPrefix(file.Path, "misc/")) {
			name := strings.TrimSuffix(file.Path, ".sh")
			parts := strings.Split(name, "/")
			if len(parts) < 2 {
				continue
			}

			category := strings.Split(file.Path, "/")[0]
			name = parts[1]
			scriptURL := base + file.Path

			scripts = append(scripts, types.Script{
				Name:        name,
				Path:        file.Path,
				URL:         scriptURL,
				Category:    category,
				Description: "",
			})
		}
	}

	// Group Alpine variants with main scripts
	scripts = groupVariants(scripts)

	return scripts, nil
}

func groupVariants(scripts []types.Script) []types.Script {
	// Build map of base name to script index
	baseMap := make(map[string]int)
	alpineScripts := make(map[string]types.Script)

	for i, script := range scripts {
		if strings.HasPrefix(script.Name, "alpine-") {
			// This is an Alpine variant
			baseName := strings.TrimPrefix(script.Name, "alpine-")
			alpineScripts[baseName] = script
		} else {
			baseMap[script.Name] = i
		}
	}

	// Add Alpine variants to their base scripts
	for baseName, alpineScript := range alpineScripts {
		if idx, exists := baseMap[baseName]; exists {
			// Found the base script, add Alpine as variant
			scripts[idx].Variants = append(scripts[idx].Variants, types.Variant{
				Name: "Alpine",
				Path: alpineScript.Path,
				URL:  alpineScript.URL,
			})
		}
	}

	// Filter out standalone alpine- scripts that have been grouped
	filtered := make([]types.Script, 0, len(scripts))
	for _, script := range scripts {
		if strings.HasPrefix(script.Name, "alpine-") {
			baseName := strings.TrimPrefix(script.Name, "alpine-")
			if _, hasBase := baseMap[baseName]; hasBase {
				// Skip this Alpine variant as it's been grouped
				continue
			}
		}
		filtered = append(filtered, script)
	}

	return filtered
}

func fetchMetadataIndex() (map[string]string, error) {
	url := "https://api.github.com/repos/community-scripts/ProxmoxVE/contents/frontend/public/json"
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metadata index: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("metadata index returned status %d", resp.StatusCode)
	}

	var files []struct {
		Name        string `json:"name"`
		DownloadURL string `json:"download_url"`
	}

	err = json.NewDecoder(resp.Body).Decode(&files)
	if err != nil {
		return nil, fmt.Errorf("failed to decode metadata index: %w", err)
	}

	index := make(map[string]string)

	for _, f := range files {
		if strings.HasSuffix(f.Name, ".json") {
			name := strings.TrimSuffix(f.Name, ".json")
			index[name] = f.DownloadURL
		}
	}

	if len(index) == 0 {
		return nil, fmt.Errorf("no metadata files found in index")
	}

	return index, nil
}

func BuildMetadataIndex() (map[string]types.Metadata, error) {
	index, err := fetchMetadataIndex()
	if err != nil {
		return nil, err
	}

	meta := make(map[string]types.Metadata)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for name, url := range index {
		wg.Add(1)

		go func(name, url string) {
			defer wg.Done()

			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Get(url)
			if err != nil {
				return
			}
			defer resp.Body.Close()

			var m types.Metadata
			err = json.NewDecoder(resp.Body).Decode(&m)
			if err != nil {
				return
			}

			mu.Lock()
			meta[name] = m
			mu.Unlock()
		}(name, url)
	}

	wg.Wait()

	return meta, nil
}

func FetchMetadata(name string) (types.Metadata, error) {
	url := fmt.Sprintf(
		"https://raw.githubusercontent.com/community-scripts/ProxmoxVE/main/frontend/public/json/%s.json",
		name,
	)

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return types.Metadata{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return types.Metadata{}, fmt.Errorf("metadata not found")
	}

	var meta types.Metadata
	err = json.NewDecoder(resp.Body).Decode(&meta)
	if err != nil {
		return types.Metadata{}, err
	}

	return meta, nil
}
