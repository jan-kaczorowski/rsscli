package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestTruncatePreservesGraphemeClusters(t *testing.T) {
	input := "A👩‍💻B"
	if got := truncate(input, 4); got != input {
		t.Fatalf("truncated text that fits: %q", got)
	}
	if got := truncate(input, 3); got != "A…" {
		t.Fatalf("split grapheme cluster: %q", got)
	}
	if got := truncate("e\u0301x", 1); got != "…" {
		t.Fatalf("split combining character: %q", got)
	}
}

func TestASCIIAccessibilityMode(t *testing.T) {
	t.Setenv("RSSCLI_ASCII", "1")
	model := newTestModel(t)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model = updated.(Model)
	view := ansi.Strip(model.View())
	if !strings.Contains(view, ">*") || strings.Contains(view, "›●") {
		t.Fatal("ASCII selection/read markers were not applied")
	}
	if strings.Contains(view, "─") || strings.Contains(view, "│") {
		t.Fatal("Unicode rules remained in ASCII mode")
	}
}

func TestSelectedSourceUsesContrastSafeColor(t *testing.T) {
	style := selectedSourceStyle("straits-world", lipgloss.Color(colorBlue), lipgloss.Color(colorBackground))
	foreground, ok := style.GetForeground().(lipgloss.Color)
	if !ok || foreground != lipgloss.Color(colorBackground) {
		t.Fatalf("same-color source text was not replaced: %v", style.GetForeground())
	}
}

func TestSelectedUnreadPinnedAndBookmarkedStatesStayDistinct(t *testing.T) {
	model := newTestModel(t)
	model.width = 100
	model.toggleComparison(model.items[0])
	model.toggleBookmark(model.items[0])
	model.read["two"] = true
	view := ansi.Strip(model.storiesView())
	if !strings.Contains(view, "›●") || !strings.Contains(view, "◆ ★ First story") {
		t.Fatalf("selected/unread/pinned/bookmarked cues were lost:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[2], "·") {
		t.Fatalf("read state was not distinct: %q", lines)
	}
}

func TestReducedMotionUsesStaticProgressMarker(t *testing.T) {
	t.Setenv("RSSCLI_NO_MOTION", "1")
	model := newTestModel(t)
	model.loading["bbc"] = true
	if model.progress() != model.symbols.unread {
		t.Fatalf("unexpected static progress marker %q", model.progress())
	}
	updated, command := model.Update(spinner.TickMsg{})
	if command != nil || updated.(Model).still != true {
		t.Fatal("reduced-motion mode scheduled spinner animation")
	}
}
