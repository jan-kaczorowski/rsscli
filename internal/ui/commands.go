package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type commandOption struct {
	id          string
	name        string
	shortcut    string
	description string
}

func commandDefinitions() []commandOption {
	commands := []commandOption{
		{id: "offline", name: "Go offline", shortcut: "", description: "Use cached stories and prevent new network requests"},
		{id: "online", name: "Go online and refresh", shortcut: "", description: "Enable requests and refresh all enabled feeds"},
		{id: "diagnostics", name: "Diagnostics commands", shortcut: "", description: "Local: rsscli doctor · live: rsscli doctor --online"},
	}
	for _, definition := range keyboardDefinitions {
		if definition.group != actionHelp || strings.Contains(definition.keys, "Ctrl") || definition.keys == ":" {
			continue
		}
		commands = append(commands, commandOption{
			id: "key:" + definition.keys, name: definition.description, shortcut: definition.keys,
			description: "Keyboard action · " + definition.compactAction,
		})
	}
	return commands
}

func (model Model) openCommands() (tea.Model, tea.Cmd) {
	model.commandActive = true
	model.commandInput.SetValue("")
	model.commandCursor, model.commandOffset = 0, 0
	model.filterCommands()
	return model, model.commandInput.Focus()
}

func (model *Model) filterCommands() {
	selectedID := ""
	if model.commandCursor >= 0 && model.commandCursor < len(model.commandOptions) {
		selectedID = model.commandOptions[model.commandCursor].id
	}
	query := normalizeSearch(model.commandInput.Value())
	model.commandOptions = model.commandOptions[:0]
	for _, command := range commandDefinitions() {
		haystack := normalizeSearch(command.name + " " + command.shortcut + " " + command.description)
		matched := true
		for _, term := range strings.Fields(query) {
			if !strings.Contains(haystack, term) {
				matched = false
				break
			}
		}
		if matched {
			model.commandOptions = append(model.commandOptions, command)
		}
	}
	model.commandCursor = 0
	for index, command := range model.commandOptions {
		if command.id == selectedID {
			model.commandCursor = index
			break
		}
	}
	model.ensureCommandVisible()
}

func (model Model) executeCommand(command commandOption) (tea.Model, tea.Cmd) {
	model.commandActive = false
	model.commandInput.Blur()
	switch command.id {
	case "offline":
		model.offline = true
		model.status = "Offline · cached stories only; new network requests are disabled"
		return model, nil
	case "online":
		model.offline = false
		model.status = "Online · refreshing enabled feeds"
		return model, tea.Batch(model.fetchCommands(-1)...)
	case "diagnostics":
		model.status = "Local diagnostics: rsscli doctor · live checks: rsscli doctor --online"
		return model, nil
	default:
		key := strings.TrimPrefix(command.id, "key:")
		return model.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	}
}

func (model Model) handleCommandKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "esc":
		model.commandActive = false
		model.commandInput.Blur()
		return model, nil
	case "enter":
		if model.commandCursor >= 0 && model.commandCursor < len(model.commandOptions) {
			return model.executeCommand(model.commandOptions[model.commandCursor])
		}
		return model, nil
	case "up", "ctrl+p", "ctrl+k":
		model.commandCursor = max(0, model.commandCursor-1)
		model.ensureCommandVisible()
		return model, nil
	case "down", "ctrl+n", "ctrl+j":
		model.commandCursor = min(max(0, len(model.commandOptions)-1), model.commandCursor+1)
		model.ensureCommandVisible()
		return model, nil
	}
	var command tea.Cmd
	model.commandInput, command = model.commandInput.Update(message)
	model.filterCommands()
	return model, command
}

func (model Model) commandVisible() int {
	height := min(28, max(10, model.height-4))
	return max(1, (height-7)/2)
}

func (model *Model) ensureCommandVisible() {
	visible := model.commandVisible()
	if model.commandCursor < model.commandOffset {
		model.commandOffset = model.commandCursor
	}
	if model.commandCursor >= model.commandOffset+visible {
		model.commandOffset = model.commandCursor - visible + 1
	}
	model.commandOffset = max(0, min(model.commandOffset, max(0, len(model.commandOptions)-visible)))
}

func (model Model) commandPaletteView() string {
	width := min(88, max(38, model.width-8))
	height := min(28, max(10, model.height-4))
	contentWidth := max(20, width-4)
	input := model.commandInput
	input.Width = contentWidth - 3
	lines := []string{
		titleStyle.Render("COMMAND PALETTE") + mutedStyle.Render(fmt.Sprintf("  %d actions", len(model.commandOptions))),
		input.View(),
		mutedStyle.Render(strings.Repeat(model.symbols.horizontal, contentWidth)),
	}
	start := min(model.commandOffset, len(model.commandOptions))
	end := min(len(model.commandOptions), start+model.commandVisible())
	for index := start; index < end; index++ {
		command := model.commandOptions[index]
		shortcut := command.shortcut
		if shortcut == "" {
			shortcut = "command"
		}
		title := truncate(command.name+"  "+shortcut, contentWidth-2)
		meta := truncate(command.description, contentWidth-2)
		row := titleStyle.Render(title) + "\n" + mutedStyle.Render(meta)
		if index == model.commandCursor {
			row = selectedStyle.Width(contentWidth).Render(model.symbols.selected + " " + title + "\n  " + meta)
		}
		lines = append(lines, row)
	}
	if len(model.commandOptions) == 0 {
		lines = append(lines, "", mutedStyle.Render("No actions match."))
	}
	lines = append(lines, "", mutedStyle.Render("enter run · esc close"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}
