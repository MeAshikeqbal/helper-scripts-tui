package components

import (
	"fmt"
	"strings"

	"helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

func RenderScripts(scripts []types.Script, cursor int, width, height int) string {
	var out strings.Builder

	visible := height - 2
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
		cur := " "
		if i == cursor {
			cur = ">"
		}
		out.WriteString(fmt.Sprintf("%s %s\n", cur, scripts[i].Name))
	}

	style := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Padding(1)

	return style.Render(out.String())
}
