package ui

import (
	"fmt"
	"strings"

	"github.com/MeAshikeqbal/helper-scripts-tui/components"
	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

const (
	sidebarWidth   = 22
	separatorWidth = 1
)

func appHeaderText(version string, count int) string {
	return fmt.Sprintf("Helper Scripts TUI %s • %d scripts", version, count)
}

func helpRowsForContext(context string) (string, []string) {
	switch context {
	case "fullscreen":
		return "Keybindings • Full Details", []string{
			fmt.Sprintf("%-12s %s", "↑ ↓", "Scroll line"),
			fmt.Sprintf("%-12s %s", "PgUp/PgDn", "Scroll page"),
			fmt.Sprintf("%-12s %s", "Home/End", "Jump top/bottom"),
			fmt.Sprintf("%-12s %s", "Enter", "Install"),
			fmt.Sprintf("%-12s %s", "esc", "Back"),
			fmt.Sprintf("%-12s %s", "?", "Help"),
			fmt.Sprintf("%-12s %s", "q", "Quit"),
		}
	case "search":
		return "Keybindings • Search", []string{
			fmt.Sprintf("%-12s %s", "Type", "Filter scripts"),
			fmt.Sprintf("%-12s %s", "Enter", "Exit search"),
			fmt.Sprintf("%-12s %s", "esc", "Clear search"),
			fmt.Sprintf("%-12s %s", "?", "Help"),
			fmt.Sprintf("%-12s %s", "q", "Quit"),
		}
	case "variant":
		return "Keybindings • Variant Select", []string{
			fmt.Sprintf("%-12s %s", "↑ ↓", "Select variant"),
			fmt.Sprintf("%-12s %s", "Enter", "Confirm variant"),
			fmt.Sprintf("%-12s %s", "esc", "Cancel"),
			fmt.Sprintf("%-12s %s", "?", "Help"),
			fmt.Sprintf("%-12s %s", "q", "Quit"),
		}
	case "confirm":
		return "Keybindings • Confirm Install", []string{
			fmt.Sprintf("%-12s %s", "y", "Confirm install"),
			fmt.Sprintf("%-12s %s", "n", "Cancel install"),
			fmt.Sprintf("%-12s %s", "esc", "Cancel"),
			fmt.Sprintf("%-12s %s", "?", "Help"),
			fmt.Sprintf("%-12s %s", "q", "Quit"),
		}
	default:
		return "Keybindings • Main", []string{
			fmt.Sprintf("%-12s %s", "↑ ↓", "Navigate scripts"),
			fmt.Sprintf("%-12s %s", "← →", "Change category"),
			fmt.Sprintf("%-12s %s", "/", "Search"),
			fmt.Sprintf("%-12s %s", "d", "Full details"),
			fmt.Sprintf("%-12s %s", "Enter", "Install"),
			fmt.Sprintf("%-12s %s", "?", "Help"),
			fmt.Sprintf("%-12s %s", "q", "Quit"),
		}
	}
}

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
		header := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(appHeaderText(m.version, len(m.state.Scripts)))

		helpTitle, rows := helpRowsForContext(m.helpContext)

		helpLabel := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(helpTitle)

		bodyHeight := m.state.Height - 8
		if bodyHeight < 8 {
			bodyHeight = 8
		}

		rowStyle := lipgloss.NewStyle().Width(contentWidth)

		helpRows := make([]string, 0, len(rows))
		for _, row := range rows {
			helpRows = append(helpRows, rowStyle.Render(row))
		}

		helpBody := lipgloss.NewStyle().
			Width(contentWidth).
			Height(bodyHeight).
			Render(strings.Join(helpRows, "\n"))

		footer := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render("Press ? or esc to close")

		content := lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			horizontalRule(contentWidth),
			helpLabel,
			horizontalRule(contentWidth),
			helpBody,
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
			Render(appHeaderText(m.version, len(m.state.Scripts)))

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
		if m.variantSelection {
			footer = fmt.Sprintf("Select variant for %s:", m.viewingScript.Name)
			if m.selectedVariant == 0 {
				footer += " [Default]"
			} else {
				footer += " Default"
			}
			for i, v := range m.viewingScript.Variants {
				footer += " | "
				if i+1 == m.selectedVariant {
					footer += fmt.Sprintf("[%s]", v.Name)
				} else {
					footer += v.Name
				}
			}
			footer += " • ↑↓ select • enter confirm • esc cancel • ? help • q quit"
		} else if m.confirm {
			footer = fmt.Sprintf("Install %s? Press y to confirm, n to cancel • ? help • q quit", m.installScriptName)
		}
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
		Render(appHeaderText(m.version, len(m.state.Scripts)))

	if len(m.state.Scripts) == 0 {
		title := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(appHeaderText(m.version, len(m.state.Scripts)))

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

	availableWidth := contentWidth - sidebarWidth - (2 * separatorWidth)
	if availableWidth < 2 {
		availableWidth = 2
	}
	scriptsWidth := availableWidth / 2
	detailsWidth := availableWidth - scriptsWidth

	sidebarCategories := make([]string, 0, len(m.state.Categories))
	counts := categoryCounts(m.state.Scripts)
	for _, cat := range m.state.Categories {
		sidebarCategories = append(sidebarCategories, fmt.Sprintf("%s (%d)", categoryDisplay(cat), counts[cat]))
	}

	sidebar := components.RenderSidebar(
		sidebarCategories,
		m.state.Category,
		sidebarWidth,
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
	scriptsStart := sidebarWidth + separatorWidth
	detailsStart := sidebarWidth + scriptsWidth + (2 * separatorWidth)

	bodyTopSep := horizontalRuleWithJunctions(contentWidth, map[int]rune{
		scriptsStart - 1: '┬',
		detailsStart - 1: '┬',
	})
	bodyBottomSep := horizontalRuleWithJunctions(contentWidth, map[int]rune{
		scriptsStart - 1: '┴',
		detailsStart - 1: '┴',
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
