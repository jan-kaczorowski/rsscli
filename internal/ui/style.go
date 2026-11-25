package ui

import "github.com/charmbracelet/lipgloss"

const (
	colorBackground = "#16161E"
	colorPanel      = "#1A1B26"
	colorBorder     = "#3B4261"
	colorText       = "#C0CAF5"
	colorMuted      = "#7982A9"
	colorAccent     = "#7DCFFF"
	colorBright     = "#C0CAF5"
	colorAmber      = "#E0AF68"
	colorRed        = "#F7768E"
	colorBlue       = "#7AA2F7"
	colorPurple     = "#BB9AF7"
	colorGreen      = "#9ECE6A"
	colorSelection  = "#283457"
)

var (
	baseStyle         = lipgloss.NewStyle().Background(lipgloss.Color(colorBackground)).Foreground(lipgloss.Color(colorText))
	panelStyle        = lipgloss.NewStyle().Background(lipgloss.Color(colorPanel)).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(colorBorder))
	focusedPanelStyle = panelStyle.BorderForeground(lipgloss.Color(colorBlue))
	titleStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBright)).Bold(true)
	mutedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	accentStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAccent))
	amberStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAmber))
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorRed))
	selectedStyle     = lipgloss.NewStyle().Background(lipgloss.Color(colorSelection)).Foreground(lipgloss.Color(colorBright))
	activeRowStyle    = lipgloss.NewStyle().Background(lipgloss.Color(colorBlue)).Foreground(lipgloss.Color(colorBackground)).Bold(true)
	articleTitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText)).Bold(true)
	logoStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBlue)).Bold(true)
)
