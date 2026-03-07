package ui

import (
	"github.com/MeAshikeqbal/helper-scripts-tui/components"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		if m.showHelp {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "?", "esc":
				m.showHelp = false
				return m, nil
			default:
				return m, nil
			}
		}

		if msg.String() == "?" {
			m.helpContext = m.currentHelpContext()
			m.showHelp = true
			return m, nil
		}

		if m.fullscreenDetails {
			if m.variantSelection {
				switch msg.String() {
				case "ctrl+c", "q":
					return m, tea.Quit
				case "up":
					if m.selectedVariant > 0 {
						m.selectedVariant--
					}
				case "down":
					maxVariants := len(m.viewingScript.Variants)
					if m.selectedVariant < maxVariants {
						m.selectedVariant++
					}
				case "enter":
					if m.selectedVariant == 0 {
						m.installScriptURL = m.viewingScript.URL
						m.installScriptName = m.viewingScript.Name
					} else {
						variant := m.viewingScript.Variants[m.selectedVariant-1]
						m.installScriptURL = variant.URL
						m.installScriptName = m.viewingScript.Name + " (" + variant.Name + ")"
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
			case "esc":
				m.fullscreenDetails = false
				return m, nil
			case "enter":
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
			if !m.search.Focused() && len(m.state.Filtered) > 0 {
				if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
					m.viewingScript = script
					m.viewingMeta = metadataPtr(m.metadata, script.Name)

					containerWidth := m.state.Width - 2
					if containerWidth < 60 {
						containerWidth = 60
					}
					contentWidth := containerWidth
					if contentWidth < 40 {
						contentWidth = 40
					}

					viewportHeight := m.state.Height - 7
					if viewportHeight < 8 {
						viewportHeight = 8
					}

					vp := viewport.New(contentWidth, viewportHeight)
					vp.SetContent(components.RenderFullDetails(script, m.viewingMeta, contentWidth))
					m.detailsViewport = vp
					m.fullscreenDetails = true
					return m, nil
				}
			}

		case "esc":
			if m.search.Focused() {
				m.search.SetValue("")
				m.search.Blur()
				m = applyFilters(m)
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

			if script, ok := selectedScript(m.state.Filtered, m.state.Cursor); ok {
				if len(script.Variants) > 0 {
					m.variantSelection = true
					m.selectedVariant = 0
				} else {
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
