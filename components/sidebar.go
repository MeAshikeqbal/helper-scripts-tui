package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderSidebar(categories []string, selected, width int) string {
	var out strings.Builder

	title := lipgloss.NewStyle().
		Bold(true).
		Width(width).
		Align(lipgloss.Center).
		Render("Categories")
	out.WriteString(title + "\n\n")

	for i, c := range categories {
		cursor := " "
		if i == selected {
			cursor = ">"
		}
		out.WriteString(fmt.Sprintf("%s %s\n", cursor, c))
	}

	return out.String()
}
