package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

func (model Model) handleGlobalKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "esc":
		model.globalActive = false
		model.globalInput.Blur()
		return model, nil
	case "enter":
		return model.selectGlobalStory()
	case "up", "ctrl+p", "ctrl+k":
		model.globalCursor = max(0, model.globalCursor-1)
		model.ensureGlobalVisible()
		return model, nil
	case "down", "ctrl+n", "ctrl+j":
		model.globalCursor = min(max(0, len(model.globalItems)-1), model.globalCursor+1)
		model.ensureGlobalVisible()
		return model, nil
	case "pgup":
		model.globalCursor = max(0, model.globalCursor-model.globalVisible())
		model.ensureGlobalVisible()
		return model, nil
	case "pgdown":
		model.globalCursor = min(max(0, len(model.globalItems)-1), model.globalCursor+model.globalVisible())
		model.ensureGlobalVisible()
		return model, nil
	}
	var command tea.Cmd
	model.globalInput, command = model.globalInput.Update(message)
	model.filterGlobal()
	return model, command
}

func (model *Model) filterGlobal() {
	selectedID := ""
	if model.globalCursor >= 0 && model.globalCursor < len(model.globalItems) {
		selectedID = model.globalItems[model.globalCursor].ID
	}
	query := strings.TrimSpace(model.globalInput.Value())
	items := make([]feed.Item, 0, 200)
	seen := map[string]bool{}
	for _, source := range model.sources {
		result, exists := model.results[source.ID]
		if !exists {
			continue
		}
		for _, item := range result.Items {
			if seen[item.ID] || query != "" && !matches(item, source, query) {
				continue
			}
			seen[item.ID] = true
			items = append(items, item)
		}
	}
	feed.Sort(items)
	model.globalTotal = len(items)
	if len(items) > 200 {
		items = items[:200]
	}
	model.globalItems = items
	model.globalCursor = 0
	if selectedID != "" {
		for index, item := range items {
			if item.ID == selectedID {
				model.globalCursor = index
				break
			}
		}
	}
	model.ensureGlobalVisible()
}

func (model Model) selectGlobalStory() (tea.Model, tea.Cmd) {
	if model.globalCursor < 0 || model.globalCursor >= len(model.globalItems) {
		return model, nil
	}
	item := model.globalItems[model.globalCursor]
	model.globalActive = false
	model.returnToGlobal = true
	model.globalInput.Blur()
	model.query = ""
	model.search.SetValue("")
	for index, source := range model.sources {
		if source.ID == item.SourceID {
			model.sourceCursor = index + 1
			break
		}
	}
	model.rebuildItems(false)
	for index, candidate := range model.items {
		if candidate.ID == item.ID {
			model.articleCursor = index
			break
		}
	}
	model.ensureSourceVisible()
	model.ensureArticleVisible()
	model.focus = readerPane
	model.resizeReader()
	model.updateSelected()
	return model, model.markCurrent(true)
}

func (model Model) globalVisible() int {
	height := min(30, max(10, model.height-4))
	return max(1, (height-8)/2)
}

func (model *Model) ensureGlobalVisible() {
	visible := model.globalVisible()
	if model.globalCursor < model.globalOffset {
		model.globalOffset = model.globalCursor
	}
	if model.globalCursor >= model.globalOffset+visible {
		model.globalOffset = model.globalCursor - visible + 1
	}
	maxOffset := max(0, len(model.globalItems)-visible)
	model.globalOffset = max(0, min(maxOffset, model.globalOffset))
}

func (model Model) globalSearchView() string {
	width := min(100, max(38, model.width-8))
	height := min(30, max(10, model.height-4))
	contentWidth := max(20, width-4)
	input := model.globalInput
	input.Width = contentWidth - 2
	lines := []string{
		titleStyle.Render("GLOBAL SEARCH") + mutedStyle.Render(fmt.Sprintf("  %d of %d matches · loaded stories, all sources", len(model.globalItems), model.globalTotal)),
		input.View(),
		mutedStyle.Render(strings.Repeat(model.symbols.horizontal, contentWidth)),
	}
	if len(model.globalItems) == 0 {
		lines = append(lines, "", mutedStyle.Render("No matching stories. Try fewer or different keywords."))
	}
	visible := model.globalVisible()
	start := min(model.globalOffset, len(model.globalItems))
	end := min(len(model.globalItems), start+visible)
	for index := start; index < end; index++ {
		item := model.globalItems[index]
		source := model.sourceByID(item.SourceID)
		title := truncate(item.Title, contentWidth-2)
		meta := truncate(source.Name+" / "+source.Channel+" · "+relativeTime(item.Published), contentWidth-2)
		row := titleStyle.Render(title) + "\n" + mutedStyle.Render(meta)
		if index == model.globalCursor {
			row = selectedStyle.Width(contentWidth).Render(model.symbols.selected + " " + title + "\n  " + meta)
		}
		lines = append(lines, row)
	}
	lines = append(lines, "", mutedStyle.Render("↑↓ / ctrl-n,p select · enter read · esc close"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}
