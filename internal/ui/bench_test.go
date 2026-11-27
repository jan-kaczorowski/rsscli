package ui

import (
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func benchmarkWireModel(b *testing.B) Model {
	b.Helper()
	storage, err := store.NewAt(b.TempDir(), b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	source := feed.Source{ID: "source", Name: "Source", Channel: "World"}
	items := make([]feed.Item, 1000)
	for index := range items {
		items[index] = feed.Item{
			ID: fmt.Sprintf("story-%d", index), SourceID: source.ID,
			Title:   fmt.Sprintf("Report %d with a sufficiently realistic headline for rendering", index),
			Summary: "A concise summary of the report.", Published: time.Now().Add(-time.Duration(index) * time.Minute),
		}
	}
	model := New("benchmark", storage, []feed.Source{source}, false)
	model.results[source.ID] = feed.Result{Source: source, Items: items, FetchedAt: time.Now()}
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	model = updated.(Model)
	model.status = ""
	model.rebuildItems(false)
	return model
}

func BenchmarkRebuild1000Stories(b *testing.B) {
	model := benchmarkWireModel(b)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		model.rebuildItems(true)
	}
}

func BenchmarkWireView1000Stories(b *testing.B) {
	model := benchmarkWireModel(b)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		_ = model.View()
	}
}
