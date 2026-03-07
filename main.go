package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	width  int
	height int

	scripts  []Script
	filtered []Script

	cursor int

	search textinput.Model
}

var border = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(1)

func initialModel() model {

	scripts, _ := FetchScripts()

	ti := textinput.New()
	ti.Placeholder = "search..."
	ti.Focus()

	return model{
		scripts:  scripts,
		filtered: scripts,
		search:   ti,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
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
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:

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

			script := m.filtered[m.cursor]

			cmd := exec.Command("bash", "-c",
				fmt.Sprintf("bash -c \"$(curl -fsSL %s)\"", script.URL))

			cmd.Stdout = os.Stdout
			cmd.Stdin = os.Stdin
			cmd.Stderr = os.Stderr

			cmd.Run()
		}
	}

	m.search, cmd = m.search.Update(msg)

	m.filtered = filterScripts(m.scripts, m.search.Value())

	return m, cmd
}

func (m model) View() string {

	header := lipgloss.NewStyle().Bold(true).Render("Proxmox Script Hub")

	search := "Search: " + m.search.View()

	leftWidth := m.width / 2
	rightWidth := m.width - leftWidth - 3

	/* SCRIPT LIST */

	list := ""

	start := 0
	maxItems := m.height / 2

	if m.cursor > maxItems {
		start = m.cursor - maxItems
	}

	end := start + maxItems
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

	listPanel := border.Width(leftWidth).Render(list)

	/* DETAILS */

	details := ""

	if len(m.filtered) > 0 {

		s := m.filtered[m.cursor]

		category := strings.Split(s.Path, "/")[0]

		details = fmt.Sprintf(
			"Name: %s\nCategory: %s\nPath: %s\n",
			s.Name,
			category,
			s.Path,
		)
	}

	detailPanel := border.Width(rightWidth).Render(details)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		listPanel,
		detailPanel,
	)

	footer := "↑/↓ move • enter run • q quit"

	ui := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		search,
		body,
		footer,
	)

	return ui
}

func main() {

	p := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}