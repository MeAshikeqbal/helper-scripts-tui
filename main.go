package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

type model struct {
	width  int
	height int

	scripts  []Script
	filtered []Script

	cursor int

	search  textinput.Model
	confirm bool
	loadErr string
}

type scriptsLoadedMsg []Script

func loadScripts() tea.Cmd {
	return func() tea.Msg {
		// Try cache first for fast startup.
		scripts, err := loadCache()
		if err == nil && len(scripts) > 0 {
			return scriptsLoadedMsg(scripts)
		}

		// Fallback to GitHub when cache is missing/unusable.
		scripts, err = FetchScripts()
		if err != nil {
			return err
		}
		saveCache(scripts)

		return scriptsLoadedMsg(scripts)
	}
}

func refreshScripts() tea.Cmd {
	return func() tea.Msg {
		scripts, err := FetchScripts()
		if err != nil {
			return nil
		}

		saveCache(scripts)
		return scriptsLoadedMsg(scripts)
	}
}

var categoryIcons = map[string]string{
	"ct":   "📦",
	"vm":   "💻",
	"misc": "⚙",
}

var panel = lipgloss.NewStyle().
	Padding(1)

var outer = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(1)

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "search..."
	ti.Focus()

	return model{
		scripts:  nil,
		filtered: nil,
		search:   ti,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadScripts(),
		refreshScripts(),
	)
}

func filterScripts(scripts []Script, query string) []Script {

	if query == "" {
		return scripts
	}

	var names []string

	for _, s := range scripts {
		names = append(names, s.Name)
	}

	matches := fuzzy.Find(query, names)

	var result []Script

	for _, m := range matches {
		result = append(result, scripts[m.Index])
	}

	return result
}

func runScript(script Script) {
	cmd := exec.Command("bash", "-c",
		fmt.Sprintf("bash -c \"$(curl -fsSL %s)\"", script.URL))

	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	_ = cmd.Run()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case scriptsLoadedMsg:
		m.scripts = msg
		m.filtered = msg
		m.loadErr = ""

	case error:
		m.loadErr = msg.Error()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:

		if m.confirm {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "y":
				if len(m.filtered) > 0 {
					runScript(m.filtered[m.cursor])
				}
				m.confirm = false
				return m, nil
			case "n":
				m.confirm = false
				return m, nil
			default:
				return m, nil
			}
		}

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}

		case "enter":

			if len(m.filtered) == 0 {
				return m, nil
			}

			m.confirm = true
		}
	}

	m.search, cmd = m.search.Update(msg)

	m.filtered = filterScripts(m.scripts, m.search.Value())
	if len(m.filtered) == 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}

	return m, cmd
}

func (m model) View() string {
	containerWidth := m.width - 2
	if containerWidth < 20 {
		containerWidth = 20
	}

	contentWidth := containerWidth - 4
	if contentWidth < 20 {
		contentWidth = 20
	}

	header := lipgloss.NewStyle().
		Bold(true).
		Width(m.width).
		Align(lipgloss.Center).
		Render("Proxmox Script Hub")
	if len(m.scripts) == 0 {
		loading := "Loading scripts from GitHub..."
		if m.loadErr != "" {
			loading = fmt.Sprintf("Failed to load scripts: %s", m.loadErr)
		}

		ui := lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			loading,
		)

		return outer.Width(containerWidth).Render(ui)
	}

	search := "Search: " + m.search.View()

	leftWidth := m.width * 55 / 100
	rightWidth := m.width * 45 / 100
	if leftWidth < 10 {
		leftWidth = 10
	}
	if rightWidth < 10 {
		rightWidth = 10
	}

	panelHeight := m.height - 8
	if panelHeight < 3 {
		panelHeight = 3
	}

	/* SCRIPT LIST */

	list := ""

	visible := m.height - 12
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	end := start + visible
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for i := start; i < end; i++ {

		cursor := " "

		if m.cursor == i {
			cursor = ">"
		}

		list += fmt.Sprintf("%s %s\n", cursor, m.filtered[i].Name)
	}

	listPanel := panel.Width(leftWidth).Height(panelHeight).Render(list)

	/* DETAILS */

	details := ""

	if len(m.filtered) > 0 {

		s := m.filtered[m.cursor]
		icon := categoryIcons[s.Category]
		if icon == "" {
			icon = "🌐"
		}
		category := fmt.Sprintf("%s %s", icon, s.Category)

		details = fmt.Sprintf(
			"Name: %s\nCategory: %s\nPath: %s\nDescription: %s\n",
			s.Name,
			category,
			s.Path,
			s.Description,
		)
	}

	detailPanel := panel.Width(rightWidth).Height(panelHeight).Render(details)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		listPanel,
		detailPanel,
	)

	footer := "↑/↓ move • enter install • q quit"
	if m.confirm && len(m.filtered) > 0 {
		footer = fmt.Sprintf("Install %s? Press y to confirm, n to cancel", m.filtered[m.cursor].Name)
	}

	ui := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		search,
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
