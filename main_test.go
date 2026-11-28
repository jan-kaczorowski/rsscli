package main

import (
	"strings"
	"testing"
	"time"

	"rsscli/internal/feed"
)

func TestMarkdownArticleExport(t *testing.T) {
	source := feed.Source{Name: "Example", Channel: "World"}
	item := feed.Item{Title: "A story", Author: "Reporter", Published: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC), Link: "https://example.com/story"}
	output := formatArticleMarkdown(source, item, "First paragraph.\n\nSecond paragraph.")
	for _, expected := range []string{"# A story", "**Example — World**", "By Reporter", "Second paragraph.", "[Original article](https://example.com/story)"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("Markdown export omitted %q:\n%s", expected, output)
		}
	}
}
