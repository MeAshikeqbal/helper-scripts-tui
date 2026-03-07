package services

import (
	"bufio"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"helper-scripts-tui/types"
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
				Description: fetchDescription(scriptURL),
			})
		}
	}

	return scripts, nil
}

func fetchDescription(url string) string {
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "#!") {
			continue
		}

		if strings.HasPrefix(line, "#") {
			desc := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			if desc != "" {
				return desc
			}
		}

		if line != "" && !strings.HasPrefix(line, "#") {
			break
		}
	}

	return "No description available"
}
