package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderPanels(
	sidebar string,
	scripts string,
	details string,
	bodyHeight int,
	sbWidth int,
	scWidth int,
	dtWidth int,
) string {
	sep := verticalSep(bodyHeight)

	sidebarBox := lipgloss.NewStyle().
		Width(sbWidth).
		Height(bodyHeight).
		Render(sidebar)

	scriptsBox := lipgloss.NewStyle().
		Width(scWidth).
		Height(bodyHeight).
		Render(scripts)

	detailsBox := lipgloss.NewStyle().
		Width(dtWidth).
		Height(bodyHeight).
		PaddingLeft(1).
		Render(details)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebarBox,
		sep,
		scriptsBox,
		sep,
		detailsBox,
	)
}

func verticalSep(height int) string {
	if height < 1 {
		return ""
	}
	lines := make([]string, height)
	for i := range lines {
		lines[i] = "|"
	}
	return lipgloss.NewStyle().
		Width(1).
		Height(height).
		Render(strings.Join(lines, "\n"))
}
