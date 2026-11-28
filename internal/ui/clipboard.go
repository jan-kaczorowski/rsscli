package ui

import (
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/feed"
)

var writeClipboard = clipboard.WriteAll

type copyMsg struct {
	err error
}

func (model Model) copyOriginal(item feed.Item) tea.Cmd {
	link := item.Link
	if full, cached := model.remote[item.ID]; cached && full.URL != "" {
		link = full.URL
	}
	if link == "" {
		return nil
	}
	return func() tea.Msg {
		return copyMsg{err: writeClipboard(link)}
	}
}
