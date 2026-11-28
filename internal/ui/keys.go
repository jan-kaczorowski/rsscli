package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type helpGroup int

const (
	navigationHelp helpGroup = iota
	actionHelp
)

type keyDefinition struct {
	keys                 string
	helpKeys             string
	description          string
	compactAction        string
	group                helpGroup
	footerActions        map[int]string
	compactFooterActions map[int]string
	footerWide           bool
	footerNarrow         bool
}

var keyboardDefinitions = []keyDefinition{
	{
		keys: "j/k", helpKeys: "j / k, ↑ / ↓", description: "Move or scroll", compactAction: "move", group: navigationHelp,
		footerActions:        map[int]string{sourcesPane: "select source", articlesPane: "select", readerPane: "scroll"},
		compactFooterActions: map[int]string{sourcesPane: "source"}, footerWide: true, footerNarrow: true,
	},
	{
		keys: "h/l", helpKeys: "h / l, ← / →", description: "Switch headlines / article", compactAction: "panes", group: navigationHelp,
		footerActions: map[int]string{readerPane: "headlines"}, compactFooterActions: map[int]string{readerPane: "back"}, footerWide: true, footerNarrow: true,
	},
	{
		keys: "Tab", helpKeys: "tab / shift-tab", description: "Cycle source tabs", compactAction: "source", group: navigationHelp,
		footerActions:        map[int]string{sourcesPane: "next source", articlesPane: "source"},
		compactFooterActions: map[int]string{sourcesPane: "next"}, footerWide: true, footerNarrow: true,
	},
	{keys: "1/2/3", helpKeys: "1 2 3", description: "Sources / headlines / article", compactAction: "focus", group: navigationHelp},
	{
		keys: "Enter", helpKeys: "enter", description: "Select tab / read story", compactAction: "read", group: navigationHelp,
		footerActions:        map[int]string{sourcesPane: "headlines", articlesPane: "read"},
		compactFooterActions: map[int]string{sourcesPane: "select"}, footerWide: true, footerNarrow: true,
	},
	{keys: "g/G", helpKeys: "g / G", description: "Top / bottom", compactAction: "top/bottom", group: navigationHelp},
	{keys: "[/]", helpKeys: "[ / ]", description: "Previous / next story", compactAction: "previous/next", group: navigationHelp},
	{
		keys: "s", helpKeys: "s", description: "Jump to a source", compactAction: "source", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "jump", articlesPane: "jump", readerPane: "jump"}, footerWide: true, footerNarrow: true,
	},
	{
		keys: ":", helpKeys: ":", description: "Open command palette", compactAction: "commands", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "commands", articlesPane: "commands", readerPane: "commands"}, footerWide: true,
	},
	{
		keys: "/", helpKeys: "/", description: "Global story search", compactAction: "global", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "search", articlesPane: "search", readerPane: "search"}, footerWide: true, footerNarrow: true,
	},
	{keys: "f", helpKeys: "f", description: "Filter current source", compactAction: "filter", group: actionHelp},
	{keys: "e", helpKeys: "e", description: "Manage sources in the app", compactAction: "manage", group: actionHelp},
	{keys: "E", helpKeys: "E", description: "Edit source JSON in $EDITOR", compactAction: "JSON", group: actionHelp},
	{keys: "a", helpKeys: "a", description: "All sources", compactAction: "all", group: actionHelp},
	{keys: "r", helpKeys: "r", description: "Refresh selected / all", compactAction: "refresh", group: actionHelp},
	{
		keys: "b", helpKeys: "b", description: "Bookmark / remove from reading list", compactAction: "bookmark", group: actionHelp,
		footerActions: map[int]string{articlesPane: "bookmark", readerPane: "bookmark"}, footerWide: true,
	},
	{
		keys: "B", helpKeys: "B", description: "Open durable reading list", compactAction: "reading list", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "reading list", articlesPane: "reading list", readerPane: "reading list"}, footerWide: true,
	},
	{
		keys: "v", helpKeys: "v", description: "Open saved views", compactAction: "views", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "views", articlesPane: "views", readerPane: "views"}, footerWide: true, footerNarrow: true,
	},
	{keys: "Ctrl-r", helpKeys: "ctrl-r", description: "Cycle recent global searches", compactAction: "recent search", group: actionHelp},
	{keys: "Ctrl-s", helpKeys: "ctrl-s", description: "Save current source / filter as a view", compactAction: "save view", group: actionHelp},
	{keys: "Ctrl-d", helpKeys: "ctrl-d", description: "Delete selected custom view", compactAction: "delete view", group: actionHelp},
	{
		keys: "p", helpKeys: "p / ctrl-t", description: "Pin / unpin (ctrl-t in search)", compactAction: "pin", group: actionHelp,
		footerActions: map[int]string{articlesPane: "pin", readerPane: "pin"}, footerWide: true,
	},
	{
		keys: "c", helpKeys: "c / ctrl-o", description: "Compare pinned stories (ctrl-o in search)", compactAction: "compare", group: actionHelp,
		footerActions: map[int]string{articlesPane: "compare", readerPane: "compare"}, footerWide: true,
	},
	{
		keys: "y", helpKeys: "y", description: "Copy original URL", compactAction: "copy URL", group: actionHelp,
		footerActions: map[int]string{articlesPane: "copy URL", readerPane: "copy URL"}, footerWide: true,
	},
	{
		keys: "o", helpKeys: "o", description: "Open original article", compactAction: "original", group: actionHelp,
		footerActions: map[int]string{articlesPane: "original", readerPane: "original"}, footerWide: true, footerNarrow: true,
	},
	{keys: "M", helpKeys: "M", description: "Fetch full article text", compactAction: "fetch", group: actionHelp},
	{
		keys: "m", helpKeys: "m", description: "Toggle full / feed summary", compactAction: "full/feed", group: actionHelp,
		footerActions: map[int]string{readerPane: "full/summary"}, compactFooterActions: map[int]string{readerPane: "view"}, footerWide: true, footerNarrow: true,
	},
	{keys: "u", helpKeys: "u", description: "Toggle read / unread", compactAction: "read/unread", group: actionHelp},
	{keys: "i", helpKeys: "i", description: "Toggle source notes", compactAction: "notes", group: actionHelp},
	{
		keys: "q", helpKeys: "q", description: "Quit", compactAction: "quit", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "quit", articlesPane: "quit", readerPane: "quit"}, footerWide: true, footerNarrow: true,
	},
	{
		keys: "?", helpKeys: "?", description: "Show keyboard help", compactAction: "help", group: actionHelp,
		footerActions: map[int]string{sourcesPane: "help", articlesPane: "help", readerPane: "help"}, footerWide: true, footerNarrow: true,
	},
}

func renderKeyHint(keys, action string) string {
	return accentStyle.Render(keys) + mutedStyle.Render(" "+action)
}

func (model Model) footerHints() string {
	available := max(0, model.width-22)
	if model.focus == readerPane {
		available = max(0, available-max(0, lipgloss.Width(model.footerPosition())-5))
	}
	narrow := model.width < 100
	help := ""
	for _, definition := range keyboardDefinitions {
		if definition.keys == "?" {
			help = renderKeyHint(definition.keys, definition.footerActions[model.focus])
		}
	}
	hints := []string{}
	used, spacing := 0, 2
	if narrow {
		spacing = 1
	}
	for _, definition := range keyboardDefinitions {
		action, exists := definition.footerActions[model.focus]
		if narrow {
			if compactAction, ok := definition.compactFooterActions[model.focus]; ok {
				action = compactAction
			}
		}
		if !exists || definition.keys == "?" || narrow && !definition.footerNarrow || !narrow && !definition.footerWide {
			continue
		}
		hint := renderKeyHint(definition.keys, action)
		width := lipgloss.Width(hint)
		if len(hints) > 0 {
			width += spacing
		}
		reserved := lipgloss.Width(help)
		if help != "" {
			reserved += spacing
		}
		if used+width+reserved > available {
			continue
		}
		hints = append(hints, hint)
		used += width
	}
	helpSpacing := 0
	if len(hints) > 0 {
		helpSpacing = spacing
	}
	if help != "" && used+lipgloss.Width(help)+helpSpacing <= available {
		hints = append(hints, help)
	}
	separator := "  "
	if narrow {
		separator = " "
	}
	return strings.Join(hints, separator)
}

func fullHelpGroup(group helpGroup) string {
	title := "NAVIGATE"
	if group == actionHelp {
		title = "ACTIONS"
	}
	lines := []string{title}
	for _, definition := range keyboardDefinitions {
		if definition.group == group {
			lines = append(lines, pad(definition.helpKeys, 18)+" "+definition.description)
		}
	}
	return strings.Join(lines, "\n")
}

func compactHelp(width int) string {
	lines := []string{}
	for _, group := range []helpGroup{navigationHelp, actionHelp} {
		title := "NAVIGATE"
		if group == actionHelp {
			title = "ACTIONS"
		}
		items := []string{}
		for _, definition := range keyboardDefinitions {
			if definition.group == group && definition.compactAction != "" {
				items = append(items, definition.keys+" "+definition.compactAction)
			}
		}
		lines = append(lines, title)
		lines = append(lines, wrap(strings.Join(items, " · "), width)...)
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
