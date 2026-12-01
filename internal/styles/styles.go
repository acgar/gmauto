package styles

import (
	"charm.land/lipgloss/v2"
)

var Yellow = lipgloss.NewStyle().Foreground(lipgloss.BrightYellow)
var Grey = lipgloss.NewStyle().Foreground(lipgloss.Darken(lipgloss.White, 0.2))

var OK = lipgloss.NewStyle().
	Bold(true).
	Background(lipgloss.Darken(lipgloss.Green, 0.3)).
	Foreground(lipgloss.White).
	SetString("OK!")

var Error = lipgloss.NewStyle().
	Bold(true).
	Background(lipgloss.Darken(lipgloss.Red, 0.3)).
	Foreground(lipgloss.White).
	SetString("Error:")

var Warning = lipgloss.NewStyle().
	Bold(true).
	Background(lipgloss.Darken(lipgloss.Yellow, 0.2)).
	Foreground(lipgloss.White).
	SetString("Warning:")

var Title = lipgloss.NewStyle().
	Border(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Blue).
	Padding(0, 2).
	Width(64)

var ListEl = lipgloss.NewStyle().
	Margin(0, 0, 0, 2).
	Padding(0, 0, 0, 1).
	BorderStyle(lipgloss.Border{Left: ">"}).
	BorderBottom(false).BorderTop(false).BorderRight(false).BorderLeft(true).
	Inherit(Grey)

var TaskContent = lipgloss.NewStyle().
	Inherit(Grey).
	Margin(1, 0, 1, 4)
