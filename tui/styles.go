package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

func PrintSuccess(line string) {
	fmt.Println(successStyle.Render(line))
}

func PrintError(line string) {
	fmt.Println(errorStyle.Render(line))
}

var successStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#005f73"))

var errorStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#ae2012"))
