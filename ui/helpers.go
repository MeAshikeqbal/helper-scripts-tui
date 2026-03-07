package ui

import (
	"fmt"
	"sort"
	"strings"

	appmodel "github.com/MeAshikeqbal/helper-scripts-tui/model"
	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/sahilm/fuzzy"
)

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

func categoryFromPath(script types.Script) string {
	if script.Path == "" {
		return script.Category
	}

	parts := strings.Split(script.Path, "/")
	if len(parts) == 0 || parts[0] == "" {
		return script.Category
	}

	return parts[0]
}

func filterByCategory(scripts []types.Script, cat string) []types.Script {
	if cat == "" {
		return scripts
	}

	result := make([]types.Script, 0, len(scripts))
	for _, s := range scripts {
		if categoryFromPath(s) == cat {
			result = append(result, s)
		}
	}

	return result
}

func extractCategories(scripts []types.Script) []string {
	seen := make(map[string]struct{})
	for _, s := range scripts {
		cat := categoryFromPath(s)
		if cat == "" {
			continue
		}
		seen[cat] = struct{}{}
	}

	categories := make([]string, 0, len(seen))
	for cat := range seen {
		categories = append(categories, cat)
	}
	sort.Strings(categories)

	return categories
}

func categoryCounts(scripts []types.Script) map[string]int {
	counts := make(map[string]int)
	for _, s := range scripts {
		cat := categoryFromPath(s)
		if cat == "" {
			continue
		}
		counts[cat]++
	}
	return counts
}

func metadataPtr(metadata map[string]types.Metadata, name string) *types.Metadata {
	if meta, ok := metadata[name]; ok {
		m := meta
		return &m
	}
	return nil
}

func categoryDisplay(cat string) string {
	label := categoryNames[cat]
	if label == "" {
		icon := categoryIcons[cat]
		if icon == "" {
			icon = "🌐"
		}
		label = fmt.Sprintf("%s %s", icon, cat)
	}

	return label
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

func applyFilters(m Model) Model {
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

func (m Model) currentHelpContext() string {
	if m.confirm {
		return "confirm"
	}
	if m.variantSelection {
		return "variant"
	}
	if m.fullscreenDetails {
		return "fullscreen"
	}
	if m.search.Focused() {
		return "search"
	}
	return "main"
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
