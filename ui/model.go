package ui

import (
	appmodel "github.com/MeAshikeqbal/helper-scripts-tui/model"
	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	state             appmodel.Model
	version           string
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
	showHelp          bool
	helpContext       string
	detailsViewport   viewport.Model
	viewingScript     types.Script
	viewingMeta       *types.Metadata
}

type scriptsLoadedMsg []types.Script
type metadataLoadedMsg map[string]types.Metadata

var outer = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder())

var categoryNames = map[string]string{
	"ct":      "📦 ct",
	"vm":      "💻 vm",
	"misc":    "⚙ misc",
	"install": "🛠 install",
	"net":     "🌐 net",
}

var categoryIcons = map[string]string{
	"ct":      "📦",
	"vm":      "💻",
	"misc":    "⚙",
	"install": "🛠",
	"net":     "🌐",
}

func NewModel(version string) Model {
	ti := textinput.New()
	ti.Placeholder = "Press / to search..."
	ti.Blur()
	if version == "" {
		version = "dev"
	}

	return Model{
		state:           appmodel.Model{},
		version:         version,
		search:          ti,
		metadata:        make(map[string]types.Metadata),
		metadataLoading: true,
		helpContext:     "main",
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		loadScripts(),
		loadMetadata(),
	)
}
