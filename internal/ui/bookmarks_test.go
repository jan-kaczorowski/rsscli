package ui

import (
	"strings"
	"testing"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func TestReadingListSurvivesFeedRolloverAndSourceRemoval(t *testing.T) {
	model := newTestModel(t)
	item := model.items[0]
	model.toggleBookmark(item)
	if !model.isBookmarked(item.ID) || len(model.bookmarks) != 1 {
		t.Fatal("story was not bookmarked")
	}
	model.results = map[string]feed.Result{}
	model.sources = nil
	updated, _ := model.openReadingList()
	model = updated.(Model)
	if len(model.items) != 1 || model.items[0].ID != item.ID {
		t.Fatalf("reading list depended on live feeds: %#v", model.items)
	}
	if source := model.sourceByID(item.SourceID); source.Name != "BBC" || source.Channel != "World" {
		t.Fatalf("bookmark source snapshot was lost: %#v", source)
	}
	if !strings.Contains(model.readerView(60, 20), item.Summary) {
		t.Fatal("saved feed text is not readable after feed rollover")
	}
	model.toggleBookmark(item)
	if len(model.items) != 0 || model.isBookmarked(item.ID) {
		t.Fatal("removing a bookmark did not update the reading list")
	}
}

func TestBookmarkLoadFailureDoesNotChangeState(t *testing.T) {
	model := newTestModel(t)
	model.toggleBookmark(model.items[0])
	model.bookmarks = []store.Bookmark{}
	model.results = map[string]feed.Result{}
	message := model.loadLocal().(localMsg)
	updated, _ := model.Update(message)
	model = updated.(Model)
	if message.err != nil || len(model.bookmarks) != 1 {
		t.Fatalf("stored bookmark was not loaded: %#v, %v", model.bookmarks, message.err)
	}
}
