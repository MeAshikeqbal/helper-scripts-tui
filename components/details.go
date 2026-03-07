package components

import (
	"fmt"
	"strings"

	"helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

var categoryIcons = map[string]string{
	"ct":   "📦",
	"vm":   "💻",
	"misc": "⚙",
}

// wrapText wraps text to the specified width
func wrapText(text string, width int) string {
	if width <= 0 {
		return text
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return text
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " " + word
		} else {
			testLine = word
		}

		if len(testLine) <= width {
			currentLine = testLine
		} else {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return strings.Join(lines, "\n")
}

func RenderDetails(script types.Script, meta *types.Metadata, width, height int) string {
	icon := categoryIcons[script.Category]
	if icon == "" {
		icon = "🌐"
	}

	// Calculate usable width (accounting for padding)
	usableWidth := width - 4
	if usableWidth < 20 {
		usableWidth = 20
	}

	var content string
	if meta != nil && meta.Description != "" {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s",
			script.Name,
			icon,
			script.Category,
		)

		// Show install methods with resources
		if len(meta.InstallMethods) > 0 {
			defaultMethod := meta.InstallMethods[0]
			if defaultMethod.Resources.CPU > 0 || defaultMethod.Resources.RAM > 0 {
				osIcon := "🐧"
				if defaultMethod.Resources.OS == "alpine" {
					osIcon = "🏔️"
				}
				content += fmt.Sprintf("\n\nResources (%s):", defaultMethod.Resources.OS)
				if defaultMethod.Resources.CPU > 0 {
					content += fmt.Sprintf("\n  ⚡ %d vCPU", defaultMethod.Resources.CPU)
				}
				if defaultMethod.Resources.RAM > 0 {
					content += fmt.Sprintf("\n  💾 %d MB RAM", defaultMethod.Resources.RAM)
				}
				if defaultMethod.Resources.HDD > 0 {
					content += fmt.Sprintf("\n  📦 %d GB Disk", defaultMethod.Resources.HDD)
				}
				if defaultMethod.Resources.OS != "" {
					content += fmt.Sprintf("\n  %s %s", osIcon, defaultMethod.Resources.OS)
					if defaultMethod.Resources.Version != "" {
						content += fmt.Sprintf(" %s", defaultMethod.Resources.Version)
					}
				}
			}
		}

		// Show variants if available
		if len(script.Variants) > 0 {
			content += "\n\nVariants:"
			content += "\n  • Default"
			for _, variant := range script.Variants {
				content += fmt.Sprintf("\n  • %s", variant.Name)
			}
		}

		// Wrap and add description
		wrappedDesc := wrapText(meta.Description, usableWidth)
		content += fmt.Sprintf("\n\nDescription:\n%s", wrappedDesc)

		// Add badges
		badges := ""
		if meta.Updateable {
			badges += " 🔄updateable"
		}
		if meta.Privileged {
			badges += " 🔐privileged"
		}
		if badges != "" {
			content += fmt.Sprintf("\n\nTags:%s", badges)
		}

		// Add config path if available
		if meta.ConfigPath != "" {
			wrappedPath := wrapText(meta.ConfigPath, usableWidth)
			content += fmt.Sprintf("\n\nConfig:\n%s", wrappedPath)
		}

		// Add port if available
		if meta.InterfacePort > 0 {
			content += fmt.Sprintf("\nPort: %d", meta.InterfacePort)
		}

		// Add website if available
		if meta.Website != "" {
			wrappedWebsite := wrapText(meta.Website, usableWidth)
			content += fmt.Sprintf("\nWebsite:\n%s", wrappedWebsite)
		}

		// Add notes if available
		if len(meta.Notes) > 0 {
			content += "\n\nNotes:"
			for _, note := range meta.Notes {
				var noteIcon string
				switch note.Type {
				case "info":
					noteIcon = "ℹ️"
				case "warning":
					noteIcon = "⚠️"
				default:
					noteIcon = "📝"
				}
				wrappedNote := wrapText(note.Text, usableWidth-3)
				// Indent wrapped lines
				indentedNote := strings.ReplaceAll(wrappedNote, "\n", "\n   ")
				content += fmt.Sprintf("\n  %s %s", noteIcon, indentedNote)
			}
		}
	} else {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s\nPath: %s\n\nMetadata loading in background...",
			script.Name,
			icon,
			script.Category,
			script.Path,
		)
	}

	// Limit content to available height with overflow indicator
	lines := strings.Split(content, "\n")
	maxLines := height - 2 // Account for padding
	if maxLines < 5 {
		maxLines = 5
	}

	if len(lines) > maxLines {
		lines = lines[:maxLines-1]
		lines = append(lines, "... (press 'd' for full view)")
	}
	content = strings.Join(lines, "\n")

	style := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Padding(1)

	return style.Render(content)
}

// RenderFullDetails renders complete script details without height truncation for scrollable view
func RenderFullDetails(script types.Script, meta *types.Metadata, width int) string {
	icon := categoryIcons[script.Category]
	if icon == "" {
		icon = "🌐"
	}

	// Calculate usable width (accounting for padding)
	usableWidth := width - 4
	if usableWidth < 20 {
		usableWidth = 20
	}

	var content string
	if meta != nil && meta.Description != "" {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s",
			script.Name,
			icon,
			script.Category,
		)

		// Show install methods with resources
		if len(meta.InstallMethods) > 0 {
			defaultMethod := meta.InstallMethods[0]
			if defaultMethod.Resources.CPU > 0 || defaultMethod.Resources.RAM > 0 {
				osIcon := "🐧"
				if defaultMethod.Resources.OS == "alpine" {
					osIcon = "🏔️"
				}
				content += fmt.Sprintf("\n\nResources (%s):", defaultMethod.Resources.OS)
				if defaultMethod.Resources.CPU > 0 {
					content += fmt.Sprintf("\n  ⚡ %d vCPU", defaultMethod.Resources.CPU)
				}
				if defaultMethod.Resources.RAM > 0 {
					content += fmt.Sprintf("\n  💾 %d MB RAM", defaultMethod.Resources.RAM)
				}
				if defaultMethod.Resources.HDD > 0 {
					content += fmt.Sprintf("\n  📦 %d GB Disk", defaultMethod.Resources.HDD)
				}
				if defaultMethod.Resources.OS != "" {
					content += fmt.Sprintf("\n  %s %s", osIcon, defaultMethod.Resources.OS)
					if defaultMethod.Resources.Version != "" {
						content += fmt.Sprintf(" %s", defaultMethod.Resources.Version)
					}
				}
			}
		}

		// Show variants if available
		if len(script.Variants) > 0 {
			content += "\n\nVariants:"
			content += "\n  • Default"
			for _, variant := range script.Variants {
				content += fmt.Sprintf("\n  • %s", variant.Name)
			}
		}

		// Wrap and add description
		wrappedDesc := wrapText(meta.Description, usableWidth)
		content += fmt.Sprintf("\n\nDescription:\n%s", wrappedDesc)

		// Add badges
		badges := ""
		if meta.Updateable {
			badges += " 🔄updateable"
		}
		if meta.Privileged {
			badges += " 🔐privileged"
		}
		if badges != "" {
			content += fmt.Sprintf("\n\nTags:%s", badges)
		}

		// Add config path if available
		if meta.ConfigPath != "" {
			wrappedPath := wrapText(meta.ConfigPath, usableWidth)
			content += fmt.Sprintf("\n\nConfig:\n%s", wrappedPath)
		}

		// Add port if available
		if meta.InterfacePort > 0 {
			content += fmt.Sprintf("\nPort: %d", meta.InterfacePort)
		}

		// Add website if available
		if meta.Website != "" {
			wrappedWebsite := wrapText(meta.Website, usableWidth)
			content += fmt.Sprintf("\nWebsite:\n%s", wrappedWebsite)
		}

		// Add notes if available
		if len(meta.Notes) > 0 {
			content += "\n\nNotes:"
			for _, note := range meta.Notes {
				var noteIcon string
				switch note.Type {
				case "info":
					noteIcon = "ℹ️"
				case "warning":
					noteIcon = "⚠️"
				default:
					noteIcon = "📝"
				}
				wrappedNote := wrapText(note.Text, usableWidth-3)
				// Indent wrapped lines
				indentedNote := strings.ReplaceAll(wrappedNote, "\n", "\n   ")
				content += fmt.Sprintf("\n  %s %s", noteIcon, indentedNote)
			}
		}
	} else {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s\nPath: %s\n\nMetadata loading in background...",
			script.Name,
			icon,
			script.Category,
			script.Path,
		)
	}

	return content
}
