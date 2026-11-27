package ui

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"rsscli/internal/article"
	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	if os.Getenv("RSSCLI_ASCII") != "1" {
		t.Setenv("RSSCLI_ASCII", "0")
	}
	storage, err := store.NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := feed.Source{ID: "bbc", Name: "BBC", Channel: "World", URLs: []string{"https://example.com/feed"}}
	model := New("test", storage, []feed.Source{source}, false)
	model.results[source.ID] = feed.Result{Source: source, Items: []feed.Item{
		{ID: "one", SourceID: source.ID, Title: "First story", Summary: "First summary", Published: time.Now()},
		{ID: "two", SourceID: source.ID, Title: "Second story", Summary: "Second summary", Published: time.Now().Add(-time.Hour)},
	}, FetchedAt: time.Now()}
	model.status = ""
	model.rebuildItems(false)
	return model
}

func keyPress(t *testing.T, model Model, key tea.KeyMsg) Model {
	t.Helper()
	updated, _ := model.handleKey(key)
	return updated.(Model)
}

func persistedRead(t *testing.T, storage *store.Store) map[string]bool {
	t.Helper()
	read, err := storage.LoadRead()
	if err != nil {
		t.Fatal(err)
	}
	return read
}

func TestCursorMovementHasNoReadSideEffects(t *testing.T) {
	model := newTestModel(t)
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if len(model.read) != 0 || len(persistedRead(t, model.store)) != 0 {
		t.Fatal("cursor movement persisted read state")
	}
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if !model.read["two"] || len(persistedRead(t, model.store)) != 1 {
		t.Fatal("deliberate opening did not persist exactly one read story")
	}
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if model.read["two"] || len(persistedRead(t, model.store)) != 0 {
		t.Fatal("explicit unread toggle did not persist")
	}
}

func TestStorageFailuresAreVisible(t *testing.T) {
	model := newTestModel(t)
	if err := os.WriteFile(model.store.ReadPath(), []byte(`{"broken":`), 0o600); err != nil {
		t.Fatal(err)
	}
	updated, _ := model.Update(model.loadLocal())
	model = updated.(Model)
	if !strings.Contains(model.status, "rsscli doctor") || !strings.Contains(model.status, model.store.ReadPath()) {
		t.Fatalf("local corruption was not actionable: %q", model.status)
	}
	updated, _ = model.Update(storageMsg{err: errors.New("disk full")})
	model = updated.(Model)
	if !strings.Contains(model.status, "Cache save failed") || !strings.Contains(model.status, "disk full") {
		t.Fatalf("save failure was hidden: %q", model.status)
	}
}

func TestBrowserSuccessControlsReadState(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.Update(openMsg{id: "one", err: errors.New("failed")})
	model = updated.(Model)
	if model.read["one"] {
		t.Fatal("failed browser handoff marked story read")
	}
	updated, _ = model.Update(openMsg{id: "one"})
	model = updated.(Model)
	if !model.read["one"] {
		t.Fatal("successful browser handoff did not mark story read")
	}
}

func TestFailedRefreshPreservesLastGoodAndStaleResponsesAreIgnored(t *testing.T) {
	model := newTestModel(t)
	model.fetchGeneration["bbc"] = 1
	model.loading["bbc"] = true
	updated, _ := model.applyFetch(fetchMsg{generation: 1, result: feed.Result{Source: model.sources[0], Err: errors.New("timeout")}})
	model = updated.(Model)
	if len(model.items) != 2 || model.selectedID != "one" || model.results["bbc"].Err == nil {
		t.Fatalf("last-good state was not preserved: %#v", model.results["bbc"])
	}
	updated, _ = model.Update(localMsg{
		entries: map[string]store.Entry{"bbc": {Items: model.results["bbc"].Items}},
		read:    map[string]bool{}, articles: map[string]article.Article{},
	})
	model = updated.(Model)
	if model.results["bbc"].Err == nil {
		t.Fatal("late cache load cleared the refresh error")
	}
	model.fetchGeneration["bbc"] = 2
	updated, _ = model.applyFetch(fetchMsg{generation: 1, result: feed.Result{Source: model.sources[0], Items: []feed.Item{{ID: "stale", SourceID: "bbc", Title: "Stale"}}}})
	model = updated.(Model)
	if len(model.results["bbc"].Items) != 2 || model.selectedID != "one" {
		t.Fatal("stale response replaced current content")
	}
}

func TestGlobalSearchRoundTripRestoresQueryAndCursor(t *testing.T) {
	model := newTestModel(t)
	model.globalInput.SetValue("story")
	model.filterGlobal()
	model.globalCursor = 1
	updated, _ := model.selectGlobalStory()
	model = updated.(Model)
	if !model.returnToGlobal || model.selectedID != "two" {
		t.Fatal("search result did not open correctly")
	}
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if !model.globalActive || model.globalInput.Value() != "story" || model.globalCursor != 1 {
		t.Fatalf("search context was not restored: active=%v query=%q cursor=%d", model.globalActive, model.globalInput.Value(), model.globalCursor)
	}
}

func TestLocalFilterIsVisibleAndClearsOnSourceChange(t *testing.T) {
	model := newTestModel(t)
	model.sources = append(model.sources, feed.Source{ID: "ap", Name: "AP", Channel: "World", URLs: []string{"https://example.com/ap"}})
	model.width, model.height = 80, 24
	model.query = "First"
	if !strings.Contains(model.headerView(), "FILTER") || !strings.Contains(model.headerView(), "First") {
		t.Fatal("active filter was not rendered")
	}
	updated, _ := model.cycleSource(1)
	model = updated.(Model)
	if model.query != "" {
		t.Fatal("source change retained local filter")
	}
}

func TestTargetLayoutsStayWithinCellBudget(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 36}, {80, 24}, {60, 20}} {
		model := newTestModel(t)
		updated, _ := model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		model = updated.(Model)
		model.status = ""
		view := model.View()
		if lipgloss.Height(view) > size.height {
			t.Fatalf("%dx%d list overflowed: %d lines", size.width, size.height, lipgloss.Height(view))
		}
		for _, line := range strings.Split(view, "\n") {
			if lipgloss.Width(line) > size.width {
				t.Fatalf("%dx%d line overflowed: %d cells: %q", size.width, size.height, lipgloss.Width(line), line)
			}
		}
		if !strings.Contains(view, "›●") {
			t.Fatalf("%dx%d did not distinguish selected unread story", size.width, size.height)
		}
		if !strings.Contains(ansi.Strip(model.footerView()), "s jump") {
			t.Fatalf("%dx%d footer did not advertise source jump", size.width, size.height)
		}
	}
	model := newTestModel(t)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	model = updated.(Model)
	model = keyPress(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	if !strings.Contains(model.View(), "ARTICLE") || lipgloss.Height(model.View()) > 20 {
		t.Fatal("60-column focused article layout failed")
	}
}

func TestHeadlineColumnsStayAlignedAcrossReadStateAndOldDates(t *testing.T) {
	model := newTestModel(t)
	model.width = 100
	model.read["two"] = true
	model.results["bbc"].Items[1].Published = time.Now().Add(-30 * 24 * time.Hour)
	model.rebuildItems(false)
	lines := strings.Split(ansi.Strip(model.storiesView()), "\n")
	first, second := lines[1], lines[2]
	firstSource, secondSource := strings.Index(first, "BBC"), strings.Index(second, "BBC")
	if lipgloss.Width(first[:firstSource]) != lipgloss.Width(second[:secondSource]) {
		t.Fatalf("source columns differ: %q vs %q", first, second)
	}
	firstTitle, secondTitle := strings.Index(first, "First story"), strings.Index(second, "Second story")
	if lipgloss.Width(first[:firstTitle]) != lipgloss.Width(second[:secondTitle]) {
		t.Fatalf("title columns differ: %q vs %q", first, second)
	}
	if !strings.HasPrefix(first, "›●") || !strings.HasPrefix(second, "·") {
		t.Fatalf("read markers are not visible: %q vs %q", first, second)
	}
}

func TestRefreshPoolIsBounded(t *testing.T) {
	storage, err := store.NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sources := make([]feed.Source, 14)
	for index := range sources {
		sources[index] = feed.Source{ID: string(rune('a' + index)), Name: "Test", URLs: []string{"https://example.com"}}
	}
	model := New("test", storage, sources, false)
	commands := model.fetchCommands(-1)
	if len(commands) != 4 || len(model.loading) != 14 {
		t.Fatalf("got %d workers and %d loading feeds", len(commands), len(model.loading))
	}
}

func TestSourceIDGenerationAndChangedOnlyRefresh(t *testing.T) {
	model := newTestModel(t)
	if got := uniqueSourceID("", "My Test Feed", nil); got != "my-test-feed" {
		t.Fatalf("unexpected generated ID %q", got)
	}
	if command := model.refreshChangedSources(model.sources); command != nil {
		t.Fatal("unchanged sources triggered refresh")
	}
	previous := append([]feed.Source(nil), model.sources...)
	model.sources[0].URLs = []string{"https://example.com/changed"}
	if command := model.refreshChangedSources(previous); command == nil {
		t.Fatal("changed endpoint did not trigger refresh")
	}
}
