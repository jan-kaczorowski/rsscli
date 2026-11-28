package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (model Model) handleSourceJumpKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "esc":
		model.sourceActive = false
		model.sourceInput.Blur()
		return model, nil
	case "enter":
		return model.selectSourceJump()
	case "up", "ctrl+p", "ctrl+k":
		model.sourceCursorPick = max(0, model.sourceCursorPick-1)
		model.ensureSourcePickVisible()
		return model, nil
	case "down", "ctrl+n", "ctrl+j":
		model.sourceCursorPick = min(max(0, len(model.sourceItems)-1), model.sourceCursorPick+1)
		model.ensureSourcePickVisible()
		return model, nil
	}
	var command tea.Cmd
	model.sourceInput, command = model.sourceInput.Update(message)
	model.filterSources()
	return model, command
}

func (model *Model) filterSources() {
	selected := -1
	if model.sourceCursorPick >= 0 && model.sourceCursorPick < len(model.sourceItems) {
		selected = model.sourceItems[model.sourceCursorPick]
	}
	query := strings.ToLower(strings.TrimSpace(model.sourceInput.Value()))
	model.sourceItems = model.sourceItems[:0]
	for index := 0; index <= len(model.sources); index++ {
		haystack := "all sources every feed"
		if index > 0 {
			source := model.sources[index-1]
			haystack = strings.ToLower(strings.Join([]string{source.ID, source.Name, source.Channel, source.Region, source.Note, source.Delivery}, " "))
		}
		matched := true
		for _, word := range strings.Fields(query) {
			if !strings.Contains(haystack, word) {
				matched = false
				break
			}
		}
		if matched {
			model.sourceItems = append(model.sourceItems, index)
		}
	}
	model.sourceCursorPick = 0
	for index, sourceIndex := range model.sourceItems {
		if sourceIndex == selected {
			model.sourceCursorPick = index
			break
		}
	}
	model.ensureSourcePickVisible()
}

func (model Model) selectSourceJump() (tea.Model, tea.Cmd) {
	if model.sourceCursorPick < 0 || model.sourceCursorPick >= len(model.sourceItems) {
		return model, nil
	}
	model.sourceCursor = model.sourceItems[model.sourceCursorPick]
	model.sourceActive = false
	model.returnToGlobal = false
	model.activeViewID = "all"
	model.query = ""
	model.search.SetValue("")
	model.sourceInput.Blur()
	model.ensureSourceVisible()
	model.rebuildItems(false)
	model.focus = articlesPane
	model.status = ""
	return model, nil
}

func (model Model) sourcePickVisible() int {
	height := min(26, max(10, model.height-6))
	return max(1, (height-7)/2)
}

func (model *Model) ensureSourcePickVisible() {
	visible := model.sourcePickVisible()
	if model.sourceCursorPick < model.sourcePickOffset {
		model.sourcePickOffset = model.sourceCursorPick
	}
	if model.sourceCursorPick >= model.sourcePickOffset+visible {
		model.sourcePickOffset = model.sourceCursorPick - visible + 1
	}
	model.sourcePickOffset = max(0, min(model.sourcePickOffset, max(0, len(model.sourceItems)-visible)))
}

func (model Model) sourceJumpView() string {
	width := min(82, max(38, model.width-10))
	height := min(26, max(10, model.height-6))
	contentWidth := max(20, width-4)
	input := model.sourceInput
	input.Width = contentWidth - 2
	lines := []string{
		titleStyle.Render("JUMP TO SOURCE") + mutedStyle.Render(fmt.Sprintf("  %d matches", len(model.sourceItems))),
		input.View(),
		mutedStyle.Render(strings.Repeat(model.symbols.horizontal, contentWidth)),
	}
	start := min(model.sourcePickOffset, len(model.sourceItems))
	end := min(len(model.sourceItems), start+model.sourcePickVisible())
	for row := start; row < end; row++ {
		index := model.sourceItems[row]
		name := "All sources"
		meta := "Every enabled feed"
		count := model.totalCached()
		if index > 0 {
			source := model.sources[index-1]
			name = source.Name
			meta = source.Channel + " · " + source.Region
			result := model.results[source.ID]
			if !result.FetchedAt.IsZero() {
				meta += " · updated " + relativeTime(result.FetchedAt)
			}
			count = len(result.Items)
		}
		title := truncate(fmt.Sprintf("%s  %d", name, count), contentWidth-2)
		rowText := titleStyle.Render(title) + "\n" + mutedStyle.Render(truncate(meta, contentWidth-2))
		if row == model.sourceCursorPick {
			rowText = selectedStyle.Width(contentWidth).Render(model.symbols.selected + " " + title + "\n  " + meta)
		}
		lines = append(lines, rowText)
	}
	if len(model.sourceItems) == 0 {
		lines = append(lines, "", mutedStyle.Render("No sources match this search."))
	}
	lines = append(lines, "", mutedStyle.Render("↑↓ select · enter jump · esc close"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}
