package ui

import (
	"fmt"
	"strings"

	"helper-scripts-tui/components"
	"helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	containerWidth := m.state.Width - 2
	if containerWidth < 60 {
		containerWidth = 60
	}

	contentWidth := containerWidth
	if contentWidth < 40 {
		contentWidth = 40
	}

	if m.showHelp {
		title := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render("Keybindings")

		rowStyle := lipgloss.NewStyle().Width(contentWidth)
		rows := []string{
			fmt.Sprintf("%-8s %s", "↑ ↓", "Navigate scripts"),
			fmt.Sprintf("%-8s %s", "← →", "Change category"),
			fmt.Sprintf("%-8s %s", "/", "Search"),
			fmt.Sprintf("%-8s %s", "d", "Full details"),
			fmt.Sprintf("%-8s %s", "Enter", "Install"),
			fmt.Sprintf("%-8s %s", "q", "Quit"),
		}

		helpRows := make([]string, 0, len(rows))
		for _, row := range rows {
			helpRows = append(helpRows, rowStyle.Render(row))
		}

		footer := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render("Press ? or esc to close")

		content := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			horizontalRule(contentWidth),
			strings.Join(helpRows, "\n"),
			horizontalRule(contentWidth),
			footer,
		)

		return outer.Width(containerWidth).Render(content)
	}

	if m.fullscreenDetails {
		mainTitle := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(fmt.Sprintf("Helper Scripts TUI • %s • %d scripts", m.version, len(m.state.Scripts)))

		catIcon := categoryIcons[categoryFromPath(m.viewingScript)]
		if catIcon == "" {
			catIcon = "🌐"
		}
		subtitle := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(fmt.Sprintf("%s %s", catIcon, m.viewingScript.Name))

		sep := horizontalRule(contentWidth)

		footer := "↑↓ scroll • PgUp/PgDn page • Home/End jump • enter install • ? help • esc back • q quit"
		footer = lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(footer)

		content := lipgloss.JoinVertical(
			lipgloss.Left,
			mainTitle,
			subtitle,
			sep,
			m.detailsViewport.View(),
			sep,
			footer,
		)

		return outer.Width(containerWidth).Render(content)
	}

	header := lipgloss.NewStyle().
		Bold(true).
		Width(contentWidth).
		Align(lipgloss.Center).
		Render(fmt.Sprintf("Helper Scripts TUI %s • %d scripts", m.version, len(m.state.Scripts)))

	if len(m.state.Scripts) == 0 {
		title := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(fmt.Sprintf("Helper Scripts TUI • %s", m.version))

		loadingText := "Fetching helper scripts..."
		if m.loadErr != "" {
			loadingText = fmt.Sprintf("Failed to load scripts: %s", m.loadErr)
		}

		loading := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(loadingText)

		return outer.Width(containerWidth).Render(
			lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				"",
				loading,
			),
		)
	}

	searchLabel := "Search (/): " + m.search.View()

	bodyHeight := m.state.Height - 8
	if bodyHeight < 8 {
		bodyHeight = 8
	}

	sidebarWidth := 20
	remaining := contentWidth - sidebarWidth - 2
	if remaining < 20 {
		remaining = 20
	}
	scriptsWidth := remaining / 2
	detailsWidth := remaining - scriptsWidth

	sidebarCategories := make([]string, 0, len(m.state.Categories))
	counts := categoryCounts(m.state.Scripts)
	for _, cat := range m.state.Categories {
		sidebarCategories = append(sidebarCategories, fmt.Sprintf("%s (%d)", categoryDisplay(cat), counts[cat]))
	}

	sidebar := components.RenderSidebar(
		sidebarCategories,
		m.state.Category,
		bodyHeight,
	)

	scriptsPanel := components.RenderScripts(
		m.state.Filtered,
		m.state.Cursor,
		scriptsWidth,
		bodyHeight,
	)

	detailScript := types.Script{
		Name:        "No script selected",
		Category:    selectedCategory(m.state),
		Description: "Choose a category or adjust search to see scripts.",
	}
	var detailMeta *types.Metadata
	if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
		detailScript = script
		detailMeta = metadataPtr(m.metadata, script.Name)
	}

	detailsPanel := components.RenderDetails(
		detailScript,
		detailMeta,
		detailsWidth,
		bodyHeight,
	)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		verticalRule(bodyHeight),
		scriptsPanel,
		verticalRule(bodyHeight),
		detailsPanel,
	)

	sepHeader := horizontalRule(contentWidth)
	bodyTopSep := horizontalRuleWithJunctions(contentWidth, map[int]rune{
		sidebarWidth:                    '┬',
		sidebarWidth + scriptsWidth + 1: '┬',
	})
	bodyBottomSep := horizontalRuleWithJunctions(contentWidth, map[int]rune{
		sidebarWidth:                    '┴',
		sidebarWidth + scriptsWidth + 1: '┴',
	})

	footer := "↑↓ move scripts • ←→ category • / search • d details • enter install • ? help • q quit"
	if m.loadErr != "" {
		footer += fmt.Sprintf(" • Error: %s", m.loadErr)
	} else if m.metadataLoading {
		footer += fmt.Sprintf(" • Loading metadata...")
	}

	if m.variantSelection {
		if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
			meta, hasMeta := m.metadata[script.Name]

			footer = fmt.Sprintf("Select variant for %s:\\n", script.Name)

			if m.selectedVariant == 0 {
				footer += "[Default]"
				if hasMeta && len(meta.InstallMethods) > 0 {
					res := meta.InstallMethods[0].Resources
					footer += fmt.Sprintf(" (%dC/%dM/%dG %s)", res.CPU, res.RAM, res.HDD, res.OS)
				}
			} else {
				footer += "Default"
				if hasMeta && len(meta.InstallMethods) > 0 {
					res := meta.InstallMethods[0].Resources
					footer += fmt.Sprintf(" (%dC/%dM/%dG %s)", res.CPU, res.RAM, res.HDD, res.OS)
				}
			}

			for i, v := range script.Variants {
				footer += " | "
				if i+1 == m.selectedVariant {
					footer += fmt.Sprintf("[%s]", v.Name)
					if hasMeta {
						for _, method := range meta.InstallMethods {
							if method.Type == strings.ToLower(v.Name) {
								res := method.Resources
								footer += fmt.Sprintf(" (%dC/%dM/%dG %s)", res.CPU, res.RAM, res.HDD, res.OS)
								break
							}
						}
					}
				} else {
					footer += v.Name
					if hasMeta {
						for _, method := range meta.InstallMethods {
							if method.Type == strings.ToLower(v.Name) {
								res := method.Resources
								footer += fmt.Sprintf(" (%dC/%dM/%dG %s)", res.CPU, res.RAM, res.HDD, res.OS)
								break
							}
						}
					}
				}
			}
			footer += " • ↑↓ select • enter confirm • esc cancel"
		}
	} else if m.confirm {
		footer = fmt.Sprintf("Install %s? Press y to confirm, n to cancel", m.installScriptName)
	}

	footer = lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(footer)

	ui := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		sepHeader,
		searchLabel,
		bodyTopSep,
		body,
		bodyBottomSep,
		footer,
	)

	return outer.Width(containerWidth).Render(ui)
}
