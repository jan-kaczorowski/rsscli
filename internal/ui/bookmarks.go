package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func (model Model) isBookmarked(id string) bool {
	for _, bookmark := range model.bookmarks {
		if bookmark.Item.ID == id {
			return true
		}
	}
	return false
}

func (model *Model) toggleBookmark(item feed.Item) {
	source := model.sourceByID(item.SourceID)
	if model.isBookmarked(item.ID) {
		if err := model.store.DeleteBookmark(item.ID); err != nil {
			model.status = "Could not update reading list: " + err.Error()
			return
		}
		for index, bookmark := range model.bookmarks {
			if bookmark.Item.ID == item.ID {
				model.bookmarks = append(model.bookmarks[:index], model.bookmarks[index+1:]...)
				break
			}
		}
		model.status = "Removed from reading list."
		if model.activeViewID == "reading-list" {
			model.rebuildItems(true)
		}
		return
	}
	bookmark := store.Bookmark{Item: item, Source: source}
	if err := model.store.SaveBookmark(bookmark.Item, bookmark.Source); err != nil {
		model.status = "Could not update reading list: " + err.Error()
		return
	}
	model.bookmarks = append([]store.Bookmark{bookmark}, model.bookmarks...)
	model.status = "Saved to reading list · B opens it"
}

func (model Model) openReadingList() (tea.Model, tea.Cmd) {
	for _, option := range builtinViews() {
		if option.view.ID == "reading-list" {
			return model.applyView(option)
		}
	}
	return model, nil
}
