package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"helper-scripts-tui/components"
	appmodel "helper-scripts-tui/model"
	"helper-scripts-tui/services"
	"helper-scripts-tui/types"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

type uiModel struct {
	state             appmodel.Model
	search            textinput.Model
	confirm           bool
	loadErr           string
	metadata          map[string]types.Metadata
	metadataLoading   bool
	metadataCount     int
	variantSelection  bool
	selectedVariant   int
	installScriptURL  string
	installScriptName string
	fullscreenDetails bool
	detailsViewport   viewport.Model
	viewingScript     types.Script
	viewingMeta       *types.Metadata
}

type scriptsLoadedMsg []types.Script
type metadataLoadedMsg map[string]types.Metadata

var outer = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder())

var categoryLabels = map[string]string{
	"ct":   "Containers",
	"vm":   "VMs",
	"misc": "Utilities",
	"net":  "Networking",
}

var categoryIcons = map[string]string{
	"ct":   "📦",
	"vm":   "💻",
	"misc": "⚙",
	"net":  "🌐",
}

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
		// Try cache first
		meta, err := services.LoadMetadataCache()
		if err == nil && len(meta) > 0 {
			return metadataLoadedMsg(meta)
		}

		// Build index from GitHub
		meta, err = services.BuildMetadataIndex()
		if err != nil {
			// Return error so UI can show it
			return err
		}

		// Even if empty, mark as loaded
		if meta == nil {
			meta = make(map[string]types.Metadata)
		}

		// Save to cache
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

func initialModel() uiModel {
	ti := textinput.New()
	ti.Placeholder = "Press / to search..."
	ti.Blur()

	return uiModel{
		state:           appmodel.Model{},
		search:          ti,
		metadata:        make(map[string]types.Metadata),
		metadataLoading: true,
	}
}

func (m uiModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadScripts(),
		loadMetadata(),
	)
}

func runScript(scriptURL, scriptName string) {
	cmd := exec.Command("bash", "-c",
		fmt.Sprintf("bash -c \"$(curl -fsSL %s)\"", scriptURL))

	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	_ = cmd.Run()
}

func filterScripts(scripts []types.Script, query string) []types.Script {
	if query == "" {
		return scripts
	}

	names := make([]string, 0, len(scripts))
	for _, s := range scripts {
		names = append(names, s.Name)
	}

	matches := fuzzy.Find(query, names)
	result := make([]types.Script, 0, len(matches))
	for _, match := range matches {
		result = append(result, scripts[match.Index])
	}

	return result
}

func filterByCategory(scripts []types.Script, cat string) []types.Script {
	if cat == "" {
		return scripts
	}

	result := make([]types.Script, 0, len(scripts))
	for _, s := range scripts {
		if s.Category == cat {
			result = append(result, s)
		}
	}

	return result
}

func extractCategories(scripts []types.Script) []string {
	seen := make(map[string]struct{})
	for _, s := range scripts {
		if s.Category == "" {
			continue
		}
		seen[s.Category] = struct{}{}
	}

	preferred := []string{"ct", "vm", "misc"}
	categories := make([]string, 0, len(seen))

	for _, cat := range preferred {
		if _, ok := seen[cat]; ok {
			categories = append(categories, cat)
			delete(seen, cat)
		}
	}

	if len(seen) > 0 {
		extra := make([]string, 0, len(seen))
		for cat := range seen {
			extra = append(extra, cat)
		}
		sort.Strings(extra)
		categories = append(categories, extra...)
	}

	return categories
}

func categoryDisplay(cat string) string {
	icon := categoryIcons[cat]
	if icon == "" {
		icon = "🌐"
	}

	label := categoryLabels[cat]
	if label == "" {
		label = cat
	}

	return fmt.Sprintf("%s %s", icon, label)
}

func selectedCategory(state appmodel.Model) string {
	if len(state.Categories) == 0 {
		return ""
	}
	if state.Category < 0 || state.Category >= len(state.Categories) {
		return ""
	}
	return state.Categories[state.Category]
}

func applyFilters(m uiModel) uiModel {
	cat := selectedCategory(m.state)
	m.state.Filtered = filterScripts(filterByCategory(m.state.Scripts, cat), m.search.Value())

	if len(m.state.Filtered) == 0 {
		m.state.Cursor = 0
	} else if m.state.Cursor >= len(m.state.Filtered) {
		m.state.Cursor = len(m.state.Filtered) - 1
	} else if m.state.Cursor < 0 {
		m.state.Cursor = 0
	}

	return m
}

func selectedScript(scripts []types.Script, cursor int) (types.Script, bool) {
	if len(scripts) == 0 || cursor < 0 || cursor >= len(scripts) {
		return types.Script{}, false
	}
	return scripts[cursor], true
}

func horizontalRule(width int) string {
	if width < 1 {
		return ""
	}
	return strings.Repeat("─", width)
}

func horizontalRuleWithJunctions(width int, junctions map[int]rune) string {
	if width < 1 {
		return ""
	}
	line := []rune(strings.Repeat("─", width))
	for pos, ch := range junctions {
		if pos >= 0 && pos < len(line) {
			line[pos] = ch
		}
	}
	return string(line)
}

func verticalRule(height int) string {
	if height < 1 {
		return ""
	}
	lines := make([]string, height)
	for i := range lines {
		lines[i] = "│"
	}
	return strings.Join(lines, "\n")
}

func (m uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case scriptsLoadedMsg:
		currentCategory := selectedCategory(m.state)
		m.state.Scripts = msg
		m.state.Categories = extractCategories(msg)

		m.state.Category = 0
		for i, cat := range m.state.Categories {
			if cat == currentCategory {
				m.state.Category = i
				break
			}
		}

		m.loadErr = ""
		m = applyFilters(m)

	case metadataLoadedMsg:
		m.metadata = msg
		m.metadataLoading = false
		m.metadataCount = len(msg)

	case error:
		m.loadErr = msg.Error()
		m.metadataLoading = false

	case tea.WindowSizeMsg:
		m.state.Width = msg.Width
		m.state.Height = msg.Height

		// Update viewport size if in fullscreen mode
		if m.fullscreenDetails {
			containerWidth := msg.Width - 2
			if containerWidth < 60 {
				containerWidth = 60
			}
			contentWidth := containerWidth
			if contentWidth < 40 {
				contentWidth = 40
			}
			viewportHeight := msg.Height - 7
			if viewportHeight < 8 {
				viewportHeight = 8
			}
			m.detailsViewport.Width = contentWidth
			m.detailsViewport.Height = viewportHeight
		}

	case tea.KeyMsg:
		// Handle fullscreen details mode
		if m.fullscreenDetails {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "esc":
				m.fullscreenDetails = false
				return m, nil
			case "enter":
				// Allow installation from fullscreen
				m.fullscreenDetails = false
				if len(m.viewingScript.Variants) > 0 {
					m.variantSelection = true
					m.selectedVariant = 0
				} else {
					m.installScriptURL = m.viewingScript.URL
					m.installScriptName = m.viewingScript.Name
					m.confirm = true
				}
				return m, nil
			case "up", "k":
				m.detailsViewport.LineUp(1)
			case "down", "j":
				m.detailsViewport.LineDown(1)
			case "pgup", "b":
				m.detailsViewport.ViewUp()
			case "pgdown", "f", " ":
				m.detailsViewport.ViewDown()
			case "home", "g":
				m.detailsViewport.GotoTop()
			case "end", "G":
				m.detailsViewport.GotoBottom()
			}
			return m, nil
		}

		if m.variantSelection {
			script, ok := selectedScript(m.state.Filtered, m.state.Cursor)
			if !ok {
				m.variantSelection = false
				return m, nil
			}

			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "up":
				if m.selectedVariant > 0 {
					m.selectedVariant--
				}
			case "down":
				maxVariants := len(script.Variants)
				if m.selectedVariant < maxVariants {
					m.selectedVariant++
				}
			case "enter":
				// Selected variant, proceed to confirmation
				if m.selectedVariant == 0 {
					m.installScriptURL = script.URL
					m.installScriptName = script.Name
				} else {
					variant := script.Variants[m.selectedVariant-1]
					m.installScriptURL = variant.URL
					m.installScriptName = script.Name + " (" + variant.Name + ")"
				}
				m.variantSelection = false
				m.confirm = true
				return m, nil
			case "esc":
				m.variantSelection = false
				return m, nil
			}
			return m, nil
		}

		if m.confirm {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "y":
				runScript(m.installScriptURL, m.installScriptName)
				m.confirm = false
				return m, nil
			case "n", "esc":
				m.confirm = false
				return m, nil
			default:
				return m, nil
			}
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "/":
			m.search.Focus()
			return m, nil

		case "d":
			// Enter fullscreen details view
			if !m.search.Focused() && len(m.state.Filtered) > 0 {
				if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
					m.viewingScript = script
					m.viewingMeta = nil
					if meta, exists := m.metadata[script.Name]; exists {
						m.viewingMeta = &meta
					}

					// Calculate content width using same logic as View()
					containerWidth := m.state.Width - 2
					if containerWidth < 60 {
						containerWidth = 60
					}
					contentWidth := containerWidth
					if contentWidth < 40 {
						contentWidth = 40
					}

					// Calculate viewport height with same logic as bodyHeight
					viewportHeight := m.state.Height - 7
					if viewportHeight < 8 {
						viewportHeight = 8
					}

					// Initialize viewport
					vp := viewport.New(contentWidth, viewportHeight)
					vp.SetContent(components.RenderFullDetails(script, m.viewingMeta, contentWidth))
					m.detailsViewport = vp
					m.fullscreenDetails = true
					return m, nil
				}
			}

		case "esc":
			if m.search.Focused() {
				m.search.Blur()
				return m, nil
			}

		case "left":
			if !m.search.Focused() && m.state.Category > 0 {
				m.state.Category--
				m.state.Cursor = 0
				m = applyFilters(m)
			}

		case "right":
			if !m.search.Focused() && m.state.Category < len(m.state.Categories)-1 {
				m.state.Category++
				m.state.Cursor = 0
				m = applyFilters(m)
			}

		case "up":
			if !m.search.Focused() && m.state.Cursor > 0 {
				m.state.Cursor--
			}

		case "down":
			if !m.search.Focused() && m.state.Cursor < len(m.state.Filtered)-1 {
				m.state.Cursor++
			}

		case "enter":
			if m.search.Focused() {
				m.search.Blur()
				return m, nil
			}
			if len(m.state.Filtered) == 0 {
				return m, nil
			}

			// Check if script has variants
			if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
				if len(script.Variants) > 0 {
					// Show variant selection
					m.variantSelection = true
					m.selectedVariant = 0
				} else {
					// No variants, go straight to confirmation
					m.installScriptURL = script.URL
					m.installScriptName = script.Name
					m.confirm = true
				}
			}
		}
	}

	m.search, cmd = m.search.Update(msg)
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	m = applyFilters(m)

	return m, tea.Batch(cmds...)
}

func (m uiModel) View() string {
	containerWidth := m.state.Width - 2
	if containerWidth < 60 {
		containerWidth = 60
	}

	contentWidth := containerWidth
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Render fullscreen details view
	if m.fullscreenDetails {
		mainTitle := lipgloss.NewStyle().
			Bold(true).
			Width(contentWidth).
			Align(lipgloss.Center).
			Render("Proxmox VE Helper-Scripts Tui")

		// Use category icon for consistency
		catIcon := categoryIcons[m.viewingScript.Category]
		if catIcon == "" {
			catIcon = "🌐"
		}
		subtitle := lipgloss.NewStyle().
			Width(contentWidth).
			Align(lipgloss.Center).
			Render(fmt.Sprintf("%s %s", catIcon, m.viewingScript.Name))

		sep := horizontalRule(contentWidth)

		footer := "↑↓ scroll • PgUp/PgDn page • Home/End jump • enter install • esc back • q quit"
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
		Render("Proxmox VE Helper-Scripts Tui")

	if len(m.state.Scripts) == 0 {
		status := "Loading scripts from GitHub..."
		if m.loadErr != "" {
			status = fmt.Sprintf("Failed to load scripts: %s", m.loadErr)
		}

		ui := lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			status,
		)
		return outer.Width(containerWidth).Render(ui)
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
	for _, cat := range m.state.Categories {
		sidebarCategories = append(sidebarCategories, categoryDisplay(cat))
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
		if meta, exists := m.metadata[script.Name]; exists {
			detailMeta = &meta
		}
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

	footer := "↑↓ move scripts • ←→ category • / search • d details • enter install • q quit"
	if m.loadErr != "" {
		footer += fmt.Sprintf(" • Error: %s", m.loadErr)
	} else if m.metadataLoading {
		footer += fmt.Sprintf(" • Loading metadata...")
	}

	if m.variantSelection {
		if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
			// Get metadata to show resources for each variant
			meta, hasMeta := m.metadata[script.Name]

			footer = fmt.Sprintf("Select variant for %s:\\n", script.Name)

			// Show default variant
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

			// Show other variants
			for i, v := range script.Variants {
				footer += " | "
				if i+1 == m.selectedVariant {
					footer += fmt.Sprintf("[%s]", v.Name)
					// Try to find matching install method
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

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
