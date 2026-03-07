package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type Script struct {
	Name        string
	Path        string
	URL         string
	Category    string
	Description string
}
type TreeResponse struct {
	Tree []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	} `json:"tree"`
}

func FetchScripts() ([]Script, error) {
	url := "https://api.github.com/repos/community-scripts/ProxmoxVE/git/trees/main?recursive=1"
	base := "https://raw.githubusercontent.com/community-scripts/ProxmoxVE/main/"
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data TreeResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	var scripts []Script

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

			scripts = append(scripts, Script{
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
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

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

		// Skip shebang line.
		if strings.HasPrefix(line, "#!") {
			continue
		}

		if strings.HasPrefix(line, "#") {
			desc := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			if desc != "" {
				return desc
			}
			continue
		}

		// Stop scanning once the initial comment header is over.
		if !strings.HasPrefix(line, "#") {
			break
		}
	}

	return ""
}
