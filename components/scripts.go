package components

import (
	"strings"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

func RenderScripts(scripts []types.Script, cursor int, width, height int) string {
	var out strings.Builder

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

	for i := start; i < end; i++ {
		line := ""
		if i == cursor {
			line = selectedStyle.Render("❯ " + scripts[i].Name)
		} else {
			line = normalStyle.Render("  " + scripts[i].Name)
		}
		out.WriteString(line)
		if i < end-1 {
			out.WriteString("\n")
		}
	}

	style := lipgloss.NewStyle().
		Width(width).
		Height(height)

	return style.Render(out.String())
}
