package components

import (
	"fmt"

	"helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

var categoryIcons = map[string]string{
	"ct":   "📦",
	"vm":   "💻",
	"misc": "⚙",
}

func RenderDetails(script types.Script, width, height int) string {
	icon := categoryIcons[script.Category]
	if icon == "" {
		icon = "🌐"
	}

	content := fmt.Sprintf(
		"Name: %s\nCategory: %s %s\nPath: %s\n\n%s",
		script.Name,
		icon,
		script.Category,
		script.Path,
		script.Description,
	)

	style := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Padding(1)

	return style.Render(content)
}
