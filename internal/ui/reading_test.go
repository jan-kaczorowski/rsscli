package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/article"
)

func TestCopyOriginalUsesResolvedURLWithoutReadState(t *testing.T) {
	model := newTestModel(t)
	item := model.items[0]
	model.remote[item.ID] = article.Article{URL: "https://publisher.example/resolved"}
	original := writeClipboard
	defer func() { writeClipboard = original }()
	copied := ""
	writeClipboard = func(text string) error {
		copied = text
		return nil
	}
	command := model.copyOriginal(item)
	message := command().(copyMsg)
	updated, _ := model.Update(message)
	model = updated.(Model)
	if copied != "https://publisher.example/resolved" || len(model.read) != 0 || !strings.Contains(model.status, "Copied") {
		t.Fatalf("copy behavior changed URL or read state: %q, %#v", copied, model.read)
	}
}

func TestCopyFailureIsVisible(t *testing.T) {
	model := newTestModel(t)
	updated, _ := model.Update(copyMsg{err: errors.New("clipboard unavailable")})
	model = updated.(Model)
	if !strings.Contains(model.status, "Could not copy URL") {
		t.Fatal("clipboard failure was hidden")
	}
}

func TestReadingEstimatesAndScrollProgress(t *testing.T) {
	if estimatedMinutes(1) != 1 || estimatedMinutes(200) != 1 || estimatedMinutes(201) != 2 {
		t.Fatal("reading estimates do not use 200 words per minute")
	}
	model := newTestModel(t)
	item := model.items[0]
	model.remote[item.ID] = article.Article{Text: strings.Repeat("word ", 401)}
	if model.readingWordCount(item) != 401 {
		t.Fatal("publisher text was not used for reading estimate")
	}
	model.showSummary = true
	if model.readingWordCount(item) != 2 {
		t.Fatal("feed summary toggle was not respected")
	}
	model.focus = readerPane
	model.width, model.height = 60, 20
	model.reader.Width = 56
	model.reader.SetContent(strings.Repeat("line\n", 100))
	model.reader.GotoBottom()
	if !strings.Contains(model.footerPosition(), "100%") {
		t.Fatalf("scroll progress missing: %q", model.footerPosition())
	}
}

func TestRecentSearchesCycleAndStaySessionOnly(t *testing.T) {
	model := newTestModel(t)
	model.recordSearch("first")
	model.recordSearch("second")
	model.recordSearch("first")
	if len(model.searchHistory) != 2 || model.searchHistory[0] != "first" {
		t.Fatalf("recent searches were not deduplicated: %#v", model.searchHistory)
	}
	model.globalActive = true
	updated, _ := model.handleGlobalKey(tea.KeyMsg{Type: tea.KeyCtrlR})
	model = updated.(Model)
	if model.globalInput.Value() != "first" {
		t.Fatal("ctrl-r did not recall the latest search")
	}
	updated, _ = model.handleGlobalKey(tea.KeyMsg{Type: tea.KeyCtrlR})
	model = updated.(Model)
	if model.globalInput.Value() != "second" {
		t.Fatal("ctrl-r did not cycle older searches")
	}
	for index := 0; index < 6; index++ {
		model.recordSearch(string(rune('a' + index)))
	}
	if len(model.searchHistory) != 5 {
		t.Fatalf("recent history exceeded five entries: %#v", model.searchHistory)
	}
}
