package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

const comparisonLimit = 3

func (model *Model) toggleComparison(item feed.Item) {
	for index, candidate := range model.compareItems {
		if candidate.ID == item.ID {
			model.compareItems = append(model.compareItems[:index], model.compareItems[index+1:]...)
			model.status = "Removed from comparison · " + model.comparisonCount()
			return
		}
	}
	if len(model.compareItems) >= comparisonLimit {
		model.status = "Comparison holds three stories; unpin one with p first."
		return
	}
	model.compareItems = append(model.compareItems, item)
	model.status = "Pinned for comparison · " + model.comparisonCount() + " · c compares"
}

func (model Model) comparisonCount() string {
	return fmt.Sprintf("%d/%d pinned", len(model.compareItems), comparisonLimit)
}

func (model Model) isPinned(id string) bool {
	for _, item := range model.compareItems {
		if item.ID == id {
			return true
		}
	}
	return false
}

func (model Model) openComparison(fromGlobal bool) (tea.Model, tea.Cmd) {
	if len(model.compareItems) < 2 {
		model.status = "Pin at least two stories with p, then press c to compare."
		return model, nil
	}
	model.compareReturnGlobal = fromGlobal
	if fromGlobal {
		model.globalActive = false
		model.globalInput.Blur()
	}
	model.compareReturnFocus = model.focus
	model.compareActive = true
	model.compareCursor = 0
	model.compareScroll = 0
	return model, nil
}

func (model Model) closeComparison() (tea.Model, tea.Cmd) {
	model.compareActive = false
	if model.compareReturnGlobal {
		model.globalActive = true
		model.globalInput.CursorEnd()
		return model, model.globalInput.Focus()
	}
	model.focus = model.compareReturnFocus
	model.resizeReader()
	model.updateSelected()
	return model, nil
}

func (model Model) handleComparisonKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "esc", "c":
		return model.closeComparison()
	case "q":
		return model, tea.Quit
	case "p":
		if len(model.compareItems) > 0 {
			model.toggleComparison(model.compareItems[model.compareCursor])
			model.compareCursor = max(0, min(model.compareCursor, len(model.compareItems)-1))
			model.compareScroll = 0
		}
		return model, nil
	case "h", "left", "[":
		if len(model.compareItems) > 0 {
			model.compareCursor = (model.compareCursor - 1 + len(model.compareItems)) % len(model.compareItems)
			model.compareScroll = 0
		}
		return model, nil
	case "l", "right", "]", "tab":
		if len(model.compareItems) > 0 {
			model.compareCursor = (model.compareCursor + 1) % len(model.compareItems)
			model.compareScroll = 0
		}
		return model, nil
	case "j", "down":
		model.compareScroll = min(model.maxComparisonScroll(), model.compareScroll+1)
		return model, nil
	case "k", "up":
		model.compareScroll = max(0, model.compareScroll-1)
		return model, nil
	case "pgdown", "ctrl+f":
		model.compareScroll = min(model.maxComparisonScroll(), model.compareScroll+model.comparisonHeight()/2)
		return model, nil
	case "pgup", "ctrl+b":
		model.compareScroll = max(0, model.compareScroll-model.comparisonHeight()/2)
		return model, nil
	case "g":
		model.compareScroll = 0
		return model, nil
	case "G":
		model.compareScroll = model.maxComparisonScroll()
		return model, nil
	case "o":
		if len(model.compareItems) > 0 {
			item := model.compareItems[model.compareCursor]
			link := item.Link
			if full, cached := model.remote[item.ID]; cached && full.URL != "" {
				link = full.URL
			}
			if link != "" {
				return model, openBrowser(link, item.ID)
			}
		}
		return model, nil
	}
	return model, nil
}

func (model Model) comparisonHeight() int {
	return max(5, model.height-5)
}

func (model Model) maxComparisonScroll() int {
	if len(model.compareItems) == 0 {
		return 0
	}
	width := model.width - 4
	if model.width >= 110 && len(model.compareItems) > 1 {
		width = (model.width-3)/2 - 4
	}
	lines := model.comparisonArticleLines(model.compareItems[model.compareCursor], max(12, width))
	return max(0, len(lines)-model.comparisonHeight()+2)
}

func (model Model) comparisonArticleLines(item feed.Item, width int) []string {
	source := model.sourceByID(item.SourceID)
	result := model.results[item.SourceID]
	lines := []string{strings.ToUpper(source.Name + " / " + source.Channel)}
	lines = append(lines, wrap(item.Title, width)...)
	byline := item.Author
	body := item.Content
	contentType := "Feed article text"
	if body == "" {
		body = item.Summary
		contentType = "Feed summary"
	}
	if full, cached := model.remote[item.ID]; cached {
		body = full.Text
		contentType = "Publisher text · cached"
		if full.Byline != "" {
			byline = full.Byline
		}
	}
	published := "Undated"
	if !item.Published.IsZero() {
		published = item.Published.Local().Format("02 Jan 2006 · 15:04 MST")
	}
	lines = append(lines, "")
	lines = append(lines, wrap(published, width)...)
	if byline != "" {
		lines = append(lines, wrap("By "+byline, width)...)
	}
	lines = append(lines, wrap(deliveryRoute(result.UsedURL)+" · "+contentType, width)...)
	if source.Note != "" {
		lines = append(lines, "", "PERSPECTIVE")
		lines = append(lines, wrap(source.Note, width)...)
	}
	lines = append(lines, "")
	if body == "" {
		lines = append(lines, wrap("Headline only. Press o to open the original.", width)...)
	} else {
		lines = append(lines, wrap(body, width)...)
	}
	return lines
}

func (model Model) comparisonColumn(item feed.Item, width, height int, selected bool) string {
	lines := model.comparisonArticleLines(item, max(12, width-4))
	start := min(model.compareScroll, max(0, len(lines)-1))
	end := min(len(lines), start+max(1, height-2))
	content := joinLines(lines[start:end])
	style := panelStyle
	if selected {
		style = focusedPanelStyle
	}
	return style.Width(max(12, width-2)).Height(max(3, height-2)).Render(content)
}

func (model Model) comparisonView() string {
	if len(model.compareItems) == 0 {
		return baseStyle.Width(model.width).Height(model.height).Render("No pinned stories. Press Esc to return.")
	}
	header := logoStyle.Render(" COMPARE ") + mutedStyle.Render(fmt.Sprintf("  %d stories · %d / %d", len(model.compareItems), model.compareCursor+1, len(model.compareItems)))
	hints := mutedStyle.Render("h/l switch · j/k scroll · p unpin · o original · c/Esc return")
	height := model.comparisonHeight()
	var content string
	if model.width >= 110 && len(model.compareItems) > 1 {
		leftWidth := (model.width - 1) / 2
		rightWidth := model.width - 1 - leftWidth
		left := model.comparisonColumn(model.compareItems[model.compareCursor], leftWidth, height, true)
		right := model.comparisonColumn(model.compareItems[(model.compareCursor+1)%len(model.compareItems)], rightWidth, height, false)
		content = lipgloss.JoinHorizontal(lipgloss.Top, left, dividerStyle.Render(strings.Repeat(model.symbols.vertical+"\n", height-1)+model.symbols.vertical), right)
	} else {
		content = model.comparisonColumn(model.compareItems[model.compareCursor], model.width, height, true)
	}
	return baseStyle.Width(model.width).Height(model.height).Render(header + "\n" + hints + "\n" + content)
}
