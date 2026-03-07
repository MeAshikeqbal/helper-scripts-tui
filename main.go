package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"

	"helper-scripts-tui/components"
	appmodel "helper-scripts-tui/model"
	"helper-scripts-tui/services"
	"helper-scripts-tui/types"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

type uiModel struct {
	state   appmodel.Model
	search  textinput.Model
	confirm bool
	loadErr string
}

type scriptsLoadedMsg []types.Script

var outer = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(1)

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

func initialModel() uiModel {
	ti := textinput.New()
	ti.Placeholder = "Press / to search..."
	ti.Blur()

	return uiModel{
		state:  appmodel.Model{},
		search: ti,
	}
}

func (m uiModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadScripts(),
		refreshScripts(),
	)
}

func runScript(script types.Script) {
	cmd := exec.Command("bash", "-c",
		fmt.Sprintf("bash -c \"$(curl -fsSL %s)\"", script.URL))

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

func (m uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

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

	case error:
		m.loadErr = msg.Error()

	case tea.WindowSizeMsg:
		m.state.Width = msg.Width
		m.state.Height = msg.Height

	case tea.KeyMsg:
		if m.confirm {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "y":
				if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
					runScript(script)
				}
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
			m.confirm = true
		}
	}

	m.search, cmd = m.search.Update(msg)
	m = applyFilters(m)

	return m, cmd
}

func (m uiModel) View() string {
	containerWidth := m.state.Width - 2
	if containerWidth < 60 {
		containerWidth = 60
	}

	contentWidth := containerWidth - 4
	if contentWidth < 40 {
		contentWidth = 40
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

	bodyHeight := m.state.Height - 9
	if bodyHeight < 8 {
		bodyHeight = 8
	}

	sidebarWidth := 20
	remaining := contentWidth - sidebarWidth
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
	if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
		detailScript = script
	}

	detailsPanel := components.RenderDetails(
		detailScript,
		detailsWidth,
		bodyHeight,
	)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		scriptsPanel,
		detailsPanel,
	)

	footer := "↑↓ move scripts • ←→ category • / search • enter install • q quit"
	if m.confirm {
		if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
			footer = fmt.Sprintf("Install %s? Press y to confirm, n to cancel", script.Name)
		}
	}

	ui := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		searchLabel,
		body,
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
