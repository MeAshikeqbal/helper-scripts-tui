package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderSidebar(categories []string, selected, width, height int) string {
	var out strings.Builder

	out.WriteString("Categories\n\n")

	for i, c := range categories {
		cursor := " "
		if i == selected {
			cursor = ">"
		}
		out.WriteString(fmt.Sprintf("%s %s\n", cursor, c))
	}

	style := lipgloss.NewStyle().
		Width(width).
		Height(height)

	return style.Render(out.String())
}
