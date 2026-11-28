package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func applyNamedView(t *testing.T, model Model, id string) Model {
	t.Helper()
	for _, option := range model.allViewOptions() {
		if option.view.ID == id {
			updated, _ := model.applyView(option)
			return updated.(Model)
		}
	}
	t.Fatalf("unknown view %q", id)
	return model
}

func TestUnreadViewUpdatesAfterDeliberateRead(t *testing.T) {
	model := newTestModel(t)
	model = applyNamedView(t, model, "unread")
	if len(model.items) != 2 || !strings.Contains(model.headerView(), "VIEW Unread") {
		t.Fatal("unread view was not applied")
	}
	model.setRead("one", true)
	if len(model.items) != 1 || model.items[0].ID != "two" {
		t.Fatalf("read story remained in unread view: %#v", model.items)
	}
	model.setRead("one", false)
	if len(model.items) != 2 {
		t.Fatal("unread story did not return to the unread view")
	}
}

func TestTodayAndRegionalViews(t *testing.T) {
	model := newTestModel(t)
	model.results["bbc"].Items[1].Published = time.Now().Add(-72 * time.Hour)
	model = applyNamedView(t, model, "today")
	if len(model.items) != 1 || model.items[0].ID != "one" {
		t.Fatalf("today view included an old story: %#v", model.items)
	}
	china := feed.Source{ID: "sixth-tone", Name: "Sixth Tone", Channel: "Society", Region: "China"}
	business := feed.Source{ID: "reuters-business", Name: "Reuters", Channel: "Business", Region: "Global"}
	model.sources = append(model.sources, china, business)
	model.results[china.ID] = feed.Result{Source: china, Items: []feed.Item{{ID: "china-story", SourceID: china.ID, Title: "China"}}}
	model.results[business.ID] = feed.Result{Source: business, Items: []feed.Item{{ID: "business-story", SourceID: business.ID, Title: "Business"}}}
	model = applyNamedView(t, model, "china-asia")
	if len(model.items) != 1 || model.items[0].ID != "china-story" {
		t.Fatalf("regional view selected the wrong stories: %#v", model.items)
	}
	model = applyNamedView(t, model, "business")
	if len(model.items) != 1 || model.items[0].ID != "business-story" {
		t.Fatalf("business view selected the wrong stories: %#v", model.items)
	}
}

func TestCustomViewRoundTripPersistsAndRestoresContext(t *testing.T) {
	model := newTestModel(t)
	model.sourceCursor = 1
	model.query = "First"
	model.search.SetValue("First")
	updated, _ := model.openViews()
	model = updated.(Model)
	updated, _ = model.handleViewKey(tea.KeyMsg{Type: tea.KeyCtrlS})
	model = updated.(Model)
	model.viewInput.SetValue("Morning world")
	updated, _ = model.handleViewKey(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.viewActive || model.activeViewID != "morning-world" || len(model.items) != 1 || model.query != "First" {
		t.Fatalf("custom view was not applied: view=%q items=%d query=%q", model.activeViewID, len(model.items), model.query)
	}
	views, err := model.store.LoadViews()
	if err != nil || len(views) != 1 || views[0].SourceID != "bbc" {
		t.Fatalf("custom view was not durable: %#v, %v", views, err)
	}
	updated, _ = model.openViews()
	model = updated.(Model)
	model.viewInput.SetValue("Morning")
	model.filterViews()
	if !strings.Contains(ansi.Strip(model.viewSelectorView()), "Morning world") {
		t.Fatal("saved view was not available after reopening")
	}
	updated, _ = model.cycleSource(1)
	model = updated.(Model)
	if model.activeViewID != "all" {
		t.Fatal("ordinary source navigation retained a custom view unexpectedly")
	}
}

func TestViewSearchAcceptsDeleteShortcutLetter(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.openViews()
	model = updated.(Model)
	updated, _ = model.handleViewKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	model = updated.(Model)
	if model.viewInput.Value() != "d" {
		t.Fatalf("view search intercepted a text character: %q", model.viewInput.Value())
	}
}

func TestDeleteCustomView(t *testing.T) {
	model := newTestModel(t)
	view := store.View{ID: "custom", Name: "Custom", Query: "story"}
	if err := model.store.SaveView(view); err != nil {
		t.Fatal(err)
	}
	updated, _ := model.openViews()
	model = updated.(Model)
	model.viewInput.SetValue("Custom")
	model.filterViews()
	updated, _ = model.handleViewKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	model = updated.(Model)
	views, err := model.store.LoadViews()
	if err != nil || len(views) != 0 {
		t.Fatalf("custom view was not deleted: %#v, %v", views, err)
	}
}

func TestViewSelectorFitsNarrowLayout(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.openViews()
	model = updated.(Model)
	model.width, model.height = 60, 20
	view := ansi.Strip(model.viewSelectorView())
	if lipgloss.Height(view) > 20 {
		t.Fatalf("view selector overflowed: %d lines", lipgloss.Height(view))
	}
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Fatalf("view selector line overflowed: %q", line)
		}
	}
}
