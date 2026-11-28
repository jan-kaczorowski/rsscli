package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestWideFooterHintsUseSharedDefinitions(t *testing.T) {
	model := newTestModel(t)
	model.width = 240
	for _, focus := range []int{sourcesPane, articlesPane, readerPane} {
		model.focus = focus
		footer := ansi.Strip(model.footerHints())
		for _, definition := range keyboardDefinitions {
			action, exists := definition.footerActions[focus]
			if !exists || !definition.footerWide {
				continue
			}
			if !strings.Contains(footer, definition.keys+" "+action) {
				t.Fatalf("footer for pane %d omitted %q: %q", focus, definition.keys+" "+action, footer)
			}
		}
	}
}

func TestHelpUsesEverySharedDefinition(t *testing.T) {
	model := newTestModel(t)
	model.width, model.height = 120, 40
	full := ansi.Strip(model.helpView())
	for _, definition := range keyboardDefinitions {
		if !strings.Contains(full, definition.helpKeys) || !strings.Contains(full, definition.description) {
			t.Fatalf("full help omitted %q / %q", definition.helpKeys, definition.description)
		}
	}
	compact := compactHelp(56)
	for _, definition := range keyboardDefinitions {
		if !strings.Contains(compact, definition.keys) || !strings.Contains(compact, definition.compactAction) {
			t.Fatalf("compact help omitted %q / %q", definition.keys, definition.compactAction)
		}
	}
}

func TestCompactHelpAndFootersFitTargetLayouts(t *testing.T) {
	for _, width := range []int{60, 80, 100, 120} {
		for _, focus := range []int{sourcesPane, articlesPane, readerPane} {
			model := newTestModel(t)
			model.width, model.height, model.focus = width, 24, focus
			footer := ansi.Strip(model.footerHints())
			if lipgloss.Width(footer) > max(0, width-22) {
				t.Fatalf("%dx%d pane %d footer overflowed: %q", width, 24, focus, footer)
			}
			if !strings.Contains(footer, "s jump") || !strings.Contains(footer, "? help") {
				t.Fatalf("%dx%d pane %d lost essential hints: %q", width, 24, focus, footer)
			}
			if width >= 80 && !strings.Contains(footer, "/ search") {
				t.Fatalf("%dx%d pane %d lost global search: %q", width, 24, focus, footer)
			}
		}
	}
	model := newTestModel(t)
	model.width, model.height = 120, 36
	if view := ansi.Strip(model.helpView()); lipgloss.Height(view) > 36 {
		t.Fatalf("help overflowed 120x36: %d lines", lipgloss.Height(view))
	}
	model.width, model.height = 60, 20
	view := ansi.Strip(model.helpView())
	if lipgloss.Height(view) > 20 {
		t.Fatalf("compact help overflowed 60x20: %d lines\n%s", lipgloss.Height(view), view)
	}
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Fatalf("compact help overflowed 60 cells: %q", line)
		}
	}
}
