package components

import (
	"fmt"
	"strings"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

func RenderScripts(scripts []types.Script, cursor int, width, height int) string {
	selectedStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205"))
	normalStyle := lipgloss.NewStyle()

	visible := height
	if visible < 1 {
		visible = 1
	}

	start := 0
	if cursor >= visible {
		start = cursor - visible + 1
	}

	end := start + visible
	if end > len(scripts) {
		end = len(scripts)
	}

	lines := make([]string, 0, end-start)

	for i := start; i < end; i++ {
		prefix := ""
		if i == cursor {
			prefix = "❯"
		}

		line := fmt.Sprintf("%-2s%s", prefix, scripts[i].Name)
		if i == cursor {
			line = selectedStyle.Render(line)
		} else {
			line = normalStyle.Render(line)
		}

		lines = append(lines, line)
	}

	content := strings.Join(lines, "\n")

	style := lipgloss.NewStyle().
		Width(width).
		Height(height).
		PaddingLeft(1)

	return style.Render(content)
}
