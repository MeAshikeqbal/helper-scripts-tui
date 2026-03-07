package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/MeAshikeqbal/helper-scripts-tui/ui"

	tea "github.com/charmbracelet/bubbletea"
)

// version can be injected at build time via:
// go build -ldflags "-X main.version=v0.1.0"
var version = "dev"

func resolveVersion() string {
	if version != "" && version != "dev" {
		return version
	}

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}

	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}

	var rev string
	var dirty bool

	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if len(s.Value) > 7 {
				rev = s.Value[:7]
			} else {
				rev = s.Value
			}
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}

	if rev == "" {
		return "dev"
	}
	if dirty {
		return "dev+" + rev + "-dirty"
	}

	return "dev+" + rev
}

func parseArgs(args []string) (showVersion bool, debugMode bool) {
	for _, arg := range args[1:] {
		switch arg {
		case "--version", "-v":
			showVersion = true
		case "--debug":
			debugMode = true
		}
	}

	return showVersion, debugMode
}

func main() {
	showVersion, debugMode := parseArgs(os.Args)
	resolvedVersion := resolveVersion()

	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "helper-scripts-tui crashed: %v\n", r)
			if debugMode {
				fmt.Fprintln(os.Stderr, string(debug.Stack()))
			}
			os.Exit(1)
		}
	}()

	if showVersion {
		fmt.Println(resolvedVersion)
		return
	}

	if debugMode {
		fmt.Fprintf(os.Stderr, "[debug] version=%s args=%v\n", resolvedVersion, os.Args[1:])
	}

	p := tea.NewProgram(ui.NewModel(resolvedVersion), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
