package components

import (
	"fmt"
	"strings"

	"github.com/MeAshikeqbal/helper-scripts-tui/types"

	"github.com/charmbracelet/lipgloss"
)

var categoryIcons = map[string]string{
	"ct":   "CT",
	"vm":   "VM",
	"misc": "MISC",
}

// splitLongToken breaks a single token into chunks that fit width.
func splitLongToken(token string, width int) []string {
	if width <= 0 || token == "" {
		return []string{token}
	}

	var chunks []string
	var current string

	for _, r := range token {
		next := current + string(r)
		if lipgloss.Width(next) > width {
			if current != "" {
				chunks = append(chunks, current)
				current = string(r)
			} else {
				// Fallback for extremely narrow widths.
				chunks = append(chunks, string(r))
			}
		} else {
			current = next
		}
	}

	if current != "" {
		chunks = append(chunks, current)
	}

	if len(chunks) == 0 {
		return []string{""}
	}

	return chunks
}

// wrapText wraps text to the specified width, preserving explicit newlines.
func wrapText(text string, width int) string {
	if width <= 0 {
		return text
	}

	paragraphs := strings.Split(text, "\n")
	lines := make([]string, 0, len(paragraphs))

	for _, paragraph := range paragraphs {
		if strings.TrimSpace(paragraph) == "" {
			lines = append(lines, "")
			continue
		}

		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}

		currentLine := ""
		for _, word := range words {
			wordParts := splitLongToken(word, width)

			for i, part := range wordParts {
				if currentLine == "" {
					currentLine = part
				} else if lipgloss.Width(currentLine)+1+lipgloss.Width(part) <= width {
					currentLine += " " + part
				} else {
					lines = append(lines, currentLine)
					currentLine = part
				}

				// Continue wrapping for split pieces without forcing extra spaces.
				if i < len(wordParts)-1 {
					lines = append(lines, currentLine)
					currentLine = ""
				}
			}
		}

		if currentLine != "" {
			lines = append(lines, currentLine)
		}
	}

	return strings.Join(lines, "\n")
}

// truncateLine prevents terminal auto-wrap by clamping a line to panel width.
func truncateLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(line) <= width {
		return line
	}
	if width <= 3 {
		return strings.Repeat(".", width)
	}

	var out strings.Builder
	currentWidth := 0
	for _, r := range line {
		rw := lipgloss.Width(string(r))
		if currentWidth+rw > width-3 {
			break
		}
		out.WriteRune(r)
		currentWidth += rw
	}

	return out.String() + "..."
}

func RenderDetails(script types.Script, meta *types.Metadata, width, height int) string {
	title := lipgloss.NewStyle().
		Bold(true).
		Width(width).
		Align(lipgloss.Center).
		Render("Details")

	icon := categoryIcons[script.Category]
	if icon == "" {
		icon = "NET"
	}

	// Calculate usable width
	usableWidth := width - 2
	if usableWidth < 1 {
		usableWidth = 1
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
				osIcon := "OS"
				if defaultMethod.Resources.OS == "alpine" {
					osIcon = "ALP"
				}
				content += fmt.Sprintf("\nResources (%s):", defaultMethod.Resources.OS)
				if defaultMethod.Resources.CPU > 0 {
					content += fmt.Sprintf("\n  CPU: %d vCPU", defaultMethod.Resources.CPU)
				}
				if defaultMethod.Resources.RAM > 0 {
					content += fmt.Sprintf("\n  RAM: %d MB", defaultMethod.Resources.RAM)
				}
				if defaultMethod.Resources.HDD > 0 {
					content += fmt.Sprintf("\n  Disk: %d GB", defaultMethod.Resources.HDD)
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
			content += "\nVariants:"
			content += "\n  - Default"
			for _, variant := range script.Variants {
				content += fmt.Sprintf("\n  - %s", variant.Name)
			}
		}

		// Wrap and add description
		wrappedDesc := wrapText(meta.Description, usableWidth)
		content += fmt.Sprintf("\nDescription:\n%s", wrappedDesc)

		// Add badges
		badges := ""
		if meta.Updateable {
			badges += " updateable"
		}
		if meta.Privileged {
			badges += " privileged"
		}
		if badges != "" {
			content += fmt.Sprintf("\nTags:%s", badges)
		}

		// Add config path if available
		if meta.ConfigPath != "" {
			wrappedPath := wrapText(meta.ConfigPath, usableWidth)
			content += fmt.Sprintf("\nConfig:\n%s", wrappedPath)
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
			content += "\nNotes:"
			for _, note := range meta.Notes {
				var noteIcon string
				switch note.Type {
				case "info":
					noteIcon = "[i]"
				case "warning":
					noteIcon = "[!]"
				default:
					noteIcon = "[-]"
				}
				wrappedNote := wrapText(note.Text, usableWidth-3)
				// Indent wrapped lines
				indentedNote := strings.ReplaceAll(wrappedNote, "\n", "\n   ")
				content += fmt.Sprintf("\n  %s %s", noteIcon, indentedNote)
			}
		}
	} else {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s\nPath: %s\nMetadata loading in background...",
			script.Name,
			icon,
			script.Category,
			script.Path,
		)
	}

	// Limit content to available height with overflow indicator.
	rawLines := strings.Split(content, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		lines = append(lines, truncateLine(line, usableWidth))
	}

	maxLines := height - 1
	if maxLines < 1 {
		maxLines = 1
	}

	overflowLine := truncateLine("... (press 'd' for full view)", usableWidth)
	if len(lines) > maxLines {
		if maxLines == 1 {
			lines = []string{overflowLine}
		} else {
			lines = lines[:maxLines-1]
			lines = append(lines, overflowLine)
		}
	}
	content = strings.Join(lines, "\n")

	return title + "\n" + content
}

// RenderFullDetails renders complete script details without height truncation for scrollable view
func RenderFullDetails(script types.Script, meta *types.Metadata, width int) string {
	icon := categoryIcons[script.Category]
	if icon == "" {
		icon = "NET"
	}

	// Calculate usable width
	usableWidth := width - 2
	if usableWidth < 1 {
		usableWidth = 1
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
				osIcon := "OS"
				if defaultMethod.Resources.OS == "alpine" {
					osIcon = "ALP"
				}
				content += fmt.Sprintf("\nResources (%s):", defaultMethod.Resources.OS)
				if defaultMethod.Resources.CPU > 0 {
					content += fmt.Sprintf("\n  CPU: %d vCPU", defaultMethod.Resources.CPU)
				}
				if defaultMethod.Resources.RAM > 0 {
					content += fmt.Sprintf("\n  RAM: %d MB", defaultMethod.Resources.RAM)
				}
				if defaultMethod.Resources.HDD > 0 {
					content += fmt.Sprintf("\n  Disk: %d GB", defaultMethod.Resources.HDD)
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
			content += "\nVariants:"
			content += "\n  - Default"
			for _, variant := range script.Variants {
				content += fmt.Sprintf("\n  - %s", variant.Name)
			}
		}

		// Wrap and add description
		wrappedDesc := wrapText(meta.Description, usableWidth)
		content += fmt.Sprintf("\nDescription:\n%s", wrappedDesc)

		// Add badges
		badges := ""
		if meta.Updateable {
			badges += " updateable"
		}
		if meta.Privileged {
			badges += " privileged"
		}
		if badges != "" {
			content += fmt.Sprintf("\nTags:%s", badges)
		}

		// Add config path if available
		if meta.ConfigPath != "" {
			wrappedPath := wrapText(meta.ConfigPath, usableWidth)
			content += fmt.Sprintf("\nConfig:\n%s", wrappedPath)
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
			content += "\nNotes:"
			for _, note := range meta.Notes {
				var noteIcon string
				switch note.Type {
				case "info":
					noteIcon = "[i]"
				case "warning":
					noteIcon = "[!]"
				default:
					noteIcon = "[-]"
				}
				wrappedNote := wrapText(note.Text, usableWidth-3)
				// Indent wrapped lines
				indentedNote := strings.ReplaceAll(wrappedNote, "\n", "\n   ")
				content += fmt.Sprintf("\n  %s %s", noteIcon, indentedNote)
			}
		}
	} else {
		content = fmt.Sprintf(
			"Name: %s\nCategory: %s %s\nPath: %s\nMetadata loading in background...",
			script.Name,
			icon,
			script.Category,
			script.Path,
		)
	}

	return content
}
