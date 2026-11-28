package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/muesli/termenv"
)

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
	baseStyle          = lipgloss.NewStyle().Background(lipgloss.Color(colorBackground)).Foreground(lipgloss.Color(colorText))
	panelStyle         = lipgloss.NewStyle().Background(lipgloss.Color(colorPanel)).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(colorBorder))
	focusedPanelStyle  = panelStyle.BorderForeground(lipgloss.Color(colorBlue))
	titleStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBright)).Bold(true)
	mutedStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	accentStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAccent))
	amberStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAmber))
	errorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorRed))
	selectedStyle      = lipgloss.NewStyle().Background(lipgloss.Color(colorSelection)).Foreground(lipgloss.Color(colorBright))
	activeRowStyle     = lipgloss.NewStyle().Background(lipgloss.Color(colorBlue)).Foreground(lipgloss.Color(colorBackground)).Bold(true)
	articleTitleStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText)).Bold(true)
	matchStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAmber)).Bold(true)
	selectedMatchStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorAccent)).Bold(true)
	logoStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBlue)).Bold(true)
)

type symbolSet struct {
	selected, unread, read, ok, off, pinned, bookmarked string
	left, right, vertical, horizontal                   string
}

func newSymbolSet(ascii bool) symbolSet {
	if ascii {
		return symbolSet{selected: ">", unread: "*", read: ".", ok: "+", off: "x", pinned: "+", bookmarked: "B", left: "<", right: ">", vertical: "|", horizontal: "-"}
	}
	return symbolSet{selected: "›", unread: "●", read: "·", ok: "✓", off: "×", pinned: "◆", bookmarked: "★", left: "‹", right: "›", vertical: "│", horizontal: "─"}
}

func selectedSourceStyle(id string, background, fallback lipgloss.Color) lipgloss.Style {
	foreground, ok := sourceAccent(id).GetForeground().(lipgloss.Color)
	if !ok || colorContrast(string(foreground), string(background)) < 4.5 {
		foreground = fallback
	}
	return lipgloss.NewStyle().Foreground(foreground).Background(background).Bold(true)
}

func colorContrast(first, second string) float64 {
	firstColor, err := colorful.Hex(first)
	if err != nil {
		return 1
	}
	secondColor, err := colorful.Hex(second)
	if err != nil {
		return 1
	}
	luminance := func(color colorful.Color) float64 {
		r, g, b := color.LinearRgb()
		return 0.2126*r + 0.7152*g + 0.0722*b
	}
	firstLuminance, secondLuminance := luminance(firstColor), luminance(secondColor)
	if firstLuminance < secondLuminance {
		firstLuminance, secondLuminance = secondLuminance, firstLuminance
	}
	return (firstLuminance + 0.05) / (secondLuminance + 0.05)
}

func configureAccessibility() {
	ascii := os.Getenv("RSSCLI_ASCII") == "1" || os.Getenv("TERM") == "dumb"
	if _, noColor := os.LookupEnv("NO_COLOR"); noColor || os.Getenv("TERM") == "dumb" {
		lipgloss.DefaultRenderer().SetColorProfile(termenv.Ascii)
	}
	if ascii {
		panelStyle = panelStyle.Border(lipgloss.ASCIIBorder())
		focusedPanelStyle = panelStyle.BorderForeground(lipgloss.Color(colorBlue))
	}
	if os.Getenv("RSSCLI_HIGH_CONTRAST") == "1" {
		mutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#D5DEF5"))
		selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("#405A92")).Foreground(lipgloss.Color("#FFFFFF"))
		activeRowStyle = lipgloss.NewStyle().Background(lipgloss.Color("#A6C8FF")).Foreground(lipgloss.Color("#000000")).Bold(true)
		errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9E9E"))
	}
}
