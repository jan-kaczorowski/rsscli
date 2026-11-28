package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"rsscli/internal/feed"
)

func TestComparisonTrayLimitsAndTogglesPins(t *testing.T) {
	model := newTestModel(t)
	for index, title := range []string{"one", "two", "three"} {
		model.toggleComparison(feed.Item{ID: title, Title: title})
		if len(model.compareItems) != index+1 {
			t.Fatalf("pin %d was not retained", index+1)
		}
	}
	model.toggleComparison(feed.Item{ID: "four", Title: "four"})
	if len(model.compareItems) != 3 || model.isPinned("four") {
		t.Fatal("comparison tray exceeded its three-story limit")
	}
	model.toggleComparison(model.compareItems[1])
	if len(model.compareItems) != 2 || model.isPinned("two") {
		t.Fatal("unpin did not remove the selected story")
	}
}

func TestComparisonRequiresTwoStories(t *testing.T) {
	model := newTestModel(t)
	model.toggleComparison(model.items[0])
	updated, _ := model.openComparison(false)
	model = updated.(Model)
	if model.compareActive || !strings.Contains(model.status, "at least two") {
		t.Fatal("single-story comparison should explain how to pin another story")
	}
}

func TestComparisonReturnsToExactGlobalSearch(t *testing.T) {
	model := newTestModel(t)
	model.globalInput.SetValue("story")
	model.filterGlobal()
	model.globalCursor = 1
	model.compareItems = append(model.compareItems, model.globalItems[0], model.globalItems[1])
	model.globalActive = true
	updated, _ := model.openComparison(true)
	model = updated.(Model)
	if !model.compareActive || model.globalActive {
		t.Fatal("comparison did not replace global search")
	}
	updated, _ = model.handleComparisonKey(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)
	if !model.globalActive || model.globalCursor != 1 || model.globalInput.Value() != "story" {
		t.Fatalf("search context was not restored: active=%v cursor=%d query=%q", model.globalActive, model.globalCursor, model.globalInput.Value())
	}
}

func TestComparisonWideAndNarrowLayouts(t *testing.T) {
	model := newTestModel(t)
	result := model.results["bbc"]
	result.UsedURL = "https://example.com/feed"
	model.results["bbc"] = result
	model.compareItems = append(model.compareItems, model.items[0], model.items[1])
	model.compareActive = true
	model.width, model.height = 120, 36
	wide := ansi.Strip(model.comparisonView())
	if !strings.Contains(wide, "First story") || !strings.Contains(wide, "Second story") || !strings.Contains(wide, "Publisher RSS") {
		t.Fatalf("wide comparison omitted stories or provenance:\n%s", wide)
	}
	model.width, model.height = 60, 20
	narrow := ansi.Strip(model.comparisonView())
	if !strings.Contains(narrow, "First story") || strings.Contains(narrow, "Second story") {
		t.Fatalf("narrow comparison should show one story:\n%s", narrow)
	}
	updated, _ := model.handleComparisonKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	model = updated.(Model)
	if model.compareCursor != 1 || !strings.Contains(ansi.Strip(model.comparisonView()), "Second story") {
		t.Fatal("narrow comparison did not switch stories")
	}
	for _, line := range strings.Split(narrow, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Fatalf("comparison line overflowed: %q", line)
		}
	}
}

func TestComparisonUsesSideBySideOnlyWhenWidthSupportsIt(t *testing.T) {
	model := newTestModel(t)
	model.compareItems = append(model.compareItems, model.items[0], model.items[1])
	model.width, model.height = 109, 30
	if view := ansi.Strip(model.comparisonView()); strings.Contains(view, "Second story") {
		t.Fatal("109-column comparison crowded in a second story")
	}
	model.width = 110
	if view := ansi.Strip(model.comparisonView()); !strings.Contains(view, "Second story") {
		t.Fatal("110-column comparison did not use the supported side-by-side layout")
	}
}

func TestComparisonScrollsWithoutChangingReadOrFetchState(t *testing.T) {
	model := newTestModel(t)
	first, second := model.items[0], model.items[1]
	first.Content = strings.Repeat("comparison paragraph ", 100)
	model.compareItems = []feed.Item{first, second}
	model.compareActive = true
	model.width, model.height = 60, 20
	if model.maxComparisonScroll() == 0 {
		t.Fatal("long comparison was not scrollable")
	}
	updated, _ := model.handleComparisonKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	model = updated.(Model)
	if model.compareScroll != 1 || len(model.read) != 0 || len(model.remoteLoading) != 0 {
		t.Fatal("comparison scrolling caused read or network side effects")
	}
}
