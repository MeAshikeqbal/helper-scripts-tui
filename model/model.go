package model

import "github.com/MeAshikeqbal/helper-scripts-tui/types"

type Model struct {
	Width  int
	Height int

	Scripts  []types.Script
	Filtered []types.Script

	Categories []string
	Category   int

	Cursor int
}
