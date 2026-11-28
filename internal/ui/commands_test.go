package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestCommandPaletteUsesSharedMainActions(t *testing.T) {
	commands := commandDefinitions()
	for _, definition := range keyboardDefinitions {
		if definition.group != actionHelp || strings.Contains(definition.keys, "Ctrl") || definition.keys == ":" {
			continue
		}
		found := false
		for _, command := range commands {
			if command.id == "key:"+definition.keys && command.shortcut == definition.keys && command.name == definition.description {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("shared action %q missing from palette", definition.keys)
		}
	}
}

func TestCommandSearchAndExecution(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.openCommands()
	model = updated.(Model)
	for _, char := range "bookmark" {
		updated, _ = model.handleCommandKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
		model = updated.(Model)
	}
	if model.commandInput.Value() != "bookmark" || len(model.commandOptions) == 0 {
		t.Fatal("command text search failed")
	}
	updated, _ = model.handleCommandKey(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.commandActive || !model.isBookmarked("one") {
		t.Fatal("palette command did not reuse bookmark behavior")
	}
}

func TestOfflineAndOnlineCommands(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.executeCommand(commandOption{id: "offline"})
	model = updated.(Model)
	if !model.offline {
		t.Fatal("offline command did not disable network mode")
	}
	updated, _ = model.executeCommand(commandOption{id: "online"})
	model = updated.(Model)
	if model.offline || len(model.loading) != 1 {
		t.Fatal("online command did not enable and refresh feeds")
	}
}

func TestStatusAndHintsRemainVisibleAtTargetSizes(t *testing.T) {
	for _, size := range []struct{ width, height int }{{80, 24}, {60, 20}} {
		model := newTestModel(t)
		model.status = "Could not save read state: disk full"
		updated, _ := model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		model = updated.(Model)
		view := ansi.Strip(model.View())
		if !strings.Contains(view, "Could not save") || !strings.Contains(view, "s jump") || !strings.Contains(view, "? help") {
			t.Fatalf("%dx%d hid status or hints:\n%s", size.width, size.height, view)
		}
		if lipgloss.Height(view) > size.height {
			t.Fatalf("%dx%d status layout overflowed: %d", size.width, size.height, lipgloss.Height(view))
		}
	}
}

func TestCommandPaletteFitsNarrowLayout(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.openCommands()
	model = updated.(Model)
	model.width, model.height = 60, 20
	view := ansi.Strip(model.commandPaletteView())
	if lipgloss.Height(view) > 20 {
		t.Fatalf("command palette overflowed: %d", lipgloss.Height(view))
	}
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Fatalf("command line overflowed: %q", line)
		}
	}
}
