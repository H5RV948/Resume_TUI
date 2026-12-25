package tui

import "charm.land/lipgloss/v2"

var (
	accent      = lipgloss.Color("#8FB5B5")
	selection   = lipgloss.Color("#394242")
	text        = lipgloss.Color("#DCE0E5")
	muted       = lipgloss.Color("#BCB1A9")
	dim         = lipgloss.Color("#989087")
	border      = lipgloss.Color("#454441")
	borderFocus = lipgloss.Color("#8FB5B5")
	surface     = lipgloss.Color("#252525")
	warm        = lipgloss.Color("#BF956A")
)

var titleStyle = lipgloss.NewStyle().Foreground(accent).Bold(true)
var mutedStyle = lipgloss.NewStyle().Foreground(muted)
var dimStyle = lipgloss.NewStyle().Foreground(dim)

var paneStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(border)
var textStyle = lipgloss.NewStyle().Foreground(text)
