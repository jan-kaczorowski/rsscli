package ui

import "github.com/charmbracelet/lipgloss"

const (
	colorBackground = "#0D1117"
	colorPanel      = "#131820"
	colorBorder     = "#293241"
	colorText       = "#E6EDF3"
	colorMuted      = "#8B98A9"
	colorAccent     = "#63C7B2"
	colorBright     = "#A4E8D7"
	colorAmber      = "#D6B56E"
	colorRed        = "#E58E8E"
	colorBlue       = "#8FB8DE"
	colorSelection  = "#173E3C"
)

var (
	baseStyle         = lipgloss.NewStyle().Background(lipgloss.Color(colorBackground)).Foreground(lipgloss.Color(colorText))
	panelStyle        = lipgloss.NewStyle().Background(lipgloss.Color(colorPanel)).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(colorBorder))
	focusedPanelStyle = panelStyle.BorderForeground(lipgloss.Color(colorAccent))
	titleStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBright)).Bold(true)
	mutedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	accentStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAccent))
	amberStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAmber))
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorRed))
	selectedStyle     = lipgloss.NewStyle().Background(lipgloss.Color(colorSelection)).Foreground(lipgloss.Color(colorBright))
	articleTitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText)).Bold(true)
	logoStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAccent)).Bold(true)
	keyStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBackground)).Background(lipgloss.Color(colorAccent)).Bold(true)
)

var bigLogo = []string{
	"█▀▀█ █▀▀ █▀▀   █▀▀ █   █",
	"█▀▄▀ ▀▀█ ▀▀█   █   █   █",
	"▀ ▀▀ ▀▀▀ ▀▀▀   ▀▀▀ ▀▀▀ ▀",
}
