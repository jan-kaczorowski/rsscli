package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"rsscli/internal/feed"
)

func TestMatchExcerptIdentifiesNonTitleFields(t *testing.T) {
	source := feed.Source{Name: "Example News", Channel: "World"}
	item := feed.Item{
		Title:   "Markets open higher",
		Summary: "A long summary with a monetary policy detail near the end.",
		Author:  "Ada Reporter",
	}
	tests := []struct {
		query string
		label string
	}{
		{"monetary", "Summary:"},
		{"ada", "Author:"},
		{"example", "Source:"},
		{"markets monetary", "Summary:"},
	}
	for _, test := range tests {
		if excerpt := matchExcerpt(item, source, test.query, 80); !strings.HasPrefix(excerpt, test.label) {
			t.Fatalf("query %q returned %q, expected %s", test.query, excerpt, test.label)
		}
	}
	if excerpt := matchExcerpt(item, source, "markets", 80); excerpt != "" {
		t.Fatalf("title-only match produced an excerpt: %q", excerpt)
	}
}

func TestMatchExcerptSupportsUnicodeAndGraphemeSafeClipping(t *testing.T) {
	source := feed.Source{Name: "上海 Daily", Channel: "World"}
	item := feed.Item{Title: "Daily briefing", Summary: strings.Repeat("Earlier context ", 8) + "Café 上海 analysis follows."}
	for _, query := range []string{"CAFÉ", "Cafe\u0301", "上海"} {
		if !matches(item, source, query) {
			t.Fatalf("Unicode query %q did not match", query)
		}
		excerpt := matchExcerpt(item, source, query, 42)
		if !strings.Contains(excerpt, "Summary:") || !strings.Contains(excerpt, "Café") && query != "上海" {
			t.Fatalf("query %q returned irrelevant excerpt %q", query, excerpt)
		}
		if width := uniseg.StringWidth(excerpt); width > 42 {
			t.Fatalf("excerpt exceeded width: %d > 42: %q", width, excerpt)
		}
	}
	long := strings.Repeat("e\u0301", 80) + "needle"
	if excerpt := excerptAround(long, "needle", 30); uniseg.StringWidth(excerpt) > 30 || !strings.Contains(excerpt, "needle") {
		t.Fatalf("combining-character excerpt was clipped incorrectly: %q", excerpt)
	}
}

func TestGlobalSearchTextEntryAcceptsShortcutLetters(t *testing.T) {
	model := newTestModel(t)
	model.globalActive = true
	model.globalInput.Focus()
	for _, char := range "cap" {
		updated, _ := model.handleGlobalKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
		model = updated.(Model)
	}
	if model.globalInput.Value() != "cap" || len(model.compareItems) != 0 || model.compareActive {
		t.Fatalf("text entry triggered comparison shortcuts: %q", model.globalInput.Value())
	}
}

func TestMatchHighlightingPreservesUnicodeAndMergesOverlaps(t *testing.T) {
	text := "Cafe\u0301 and café CAFÉ"
	ranges, normalized := matchRanges(text, "café cafe")
	if normalized != "Café and café CAFÉ" || len(ranges) != 3 {
		t.Fatalf("unexpected Unicode match ranges: %#v for %q", ranges, normalized)
	}
	for _, style := range []struct {
		base      lipgloss.Style
		highlight lipgloss.Style
	}{{titleStyle, matchStyle}, {selectedStyle, selectedMatchStyle}} {
		rendered := highlightMatches(normalized, "café", style.base, style.highlight)
		if ansi.Strip(rendered) != normalized {
			t.Fatalf("highlighting changed text: %q", ansi.Strip(rendered))
		}
	}
}

func TestGlobalSearchShowsScopeAndExcerptWithinNarrowLayout(t *testing.T) {
	model := newTestModel(t)
	model.results["bbc"].Items[0].Summary = "A unique keyword appears here"
	model.globalInput.SetValue("keyword")
	model.filterGlobal()
	model.globalActive = true
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model = updated.(Model)
	view := ansi.Strip(model.View())
	if !strings.Contains(view, globalSearchScope) || !strings.Contains(view, "Summary:") || !strings.Contains(view, "unique keyword") {
		t.Fatalf("search scope or excerpt missing:\n%s", view)
	}
	if lipgloss.Height(view) > 24 {
		t.Fatalf("search overflowed 80x24: %d lines", lipgloss.Height(view))
	}
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 80 {
			t.Fatalf("search line exceeded 80 cells: %q", line)
		}
	}
}

func TestGlobalSearchScopeWrapsAtSixtyColumns(t *testing.T) {
	model := newTestModel(t)
	model.globalInput.SetValue("story")
	model.filterGlobal()
	model.globalActive = true
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	model = updated.(Model)
	view := ansi.Strip(model.View())
	for _, word := range []string{"headlines", "summaries", "authors", "source labels"} {
		if !strings.Contains(view, word) {
			t.Fatalf("60-column search scope omitted %q:\n%s", word, view)
		}
	}
	if lipgloss.Height(view) > 20 {
		t.Fatalf("search overflowed 60x20: %d lines", lipgloss.Height(view))
	}
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Fatalf("search line exceeded 60 cells: %q", line)
		}
	}
}

func TestSearchRoundTripRestoresExcerptAndCursor(t *testing.T) {
	model := newTestModel(t)
	model.width, model.height = 80, 24
	model.results["bbc"].Items[0].Summary = "First searchable detail"
	model.results["bbc"].Items[1].Summary = "Second searchable detail"
	model.globalInput.SetValue("searchable")
	model.filterGlobal()
	model.globalCursor = 1
	updated, _ := model.selectGlobalStory()
	model = updated.(Model)
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	view := ansi.Strip(model.globalSearchView())
	if !model.globalActive || model.globalCursor != 1 || model.globalInput.Value() != "searchable" || !strings.Contains(view, "Second searchable detail") {
		t.Fatalf("search context or excerpt was not restored: active=%v cursor=%d query=%q\n%s", model.globalActive, model.globalCursor, model.globalInput.Value(), view)
	}
}
