package ui

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/MeAshikeqbal/helper-scripts-tui/services"
	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	tea "github.com/charmbracelet/bubbletea"
)

func loadScripts() tea.Cmd {
	return func() tea.Msg {
		scripts, err := services.LoadCache()
		if err == nil && len(scripts) > 0 {
			return scriptsLoadedMsg(scripts)
		}

		scripts, err = services.FetchScripts()
		if err != nil {
			return err
		}

		services.SaveCache(scripts)
		return scriptsLoadedMsg(scripts)
	}
}

func refreshScripts() tea.Cmd {
	return func() tea.Msg {
		scripts, err := services.FetchScripts()
		if err != nil {
			return nil
		}

		services.SaveCache(scripts)
		return scriptsLoadedMsg(scripts)
	}
}

func loadMetadata() tea.Cmd {
	return func() tea.Msg {
		meta, err := services.LoadMetadataCache()
		if err == nil && len(meta) > 0 {
			return metadataLoadedMsg(meta)
		}

		meta, err = services.BuildMetadataIndex()
		if err != nil {
			return err
		}

		if meta == nil {
			meta = make(map[string]types.Metadata)
		}

		services.SaveMetadataCache(meta)
		return metadataLoadedMsg(meta)
	}
}

func refreshMetadata() tea.Cmd {
	return func() tea.Msg {
		meta, err := services.BuildMetadataIndex()
		if err != nil {
			return nil
		}

		services.SaveMetadataCache(meta)
		return metadataLoadedMsg(meta)
	}
}

func runScript(scriptURL, scriptName string) {
	cmd := exec.Command("bash", "-c", fmt.Sprintf("bash -c \"$(curl -fsSL %s)\"", scriptURL))
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}
