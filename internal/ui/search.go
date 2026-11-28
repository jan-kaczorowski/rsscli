package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rivo/uniseg"
	"golang.org/x/text/unicode/norm"

	"rsscli/internal/feed"
)

const globalSearchScope = "Loaded stories · headlines, summaries, authors, and source labels"

func normalizeSearch(value string) string {
	return strings.ToLower(norm.NFC.String(value))
}

func matchExcerpt(item feed.Item, source feed.Source, query string, width int) string {
	title := normalizeSearch(item.Title)
	fields := []struct {
		label string
		value string
	}{
		{"Summary", item.Summary},
		{"Author", item.Author},
		{"Source", source.Name + " / " + source.Channel},
	}
	for _, term := range strings.Fields(normalizeSearch(query)) {
		if strings.Contains(title, term) {
			continue
		}
		for _, field := range fields {
			if strings.Contains(normalizeSearch(field.value), term) {
				return field.label + ": " + excerptAround(field.value, term, max(1, width-lipgloss.Width(field.label)-2))
			}
		}
	}
	return ""
}

func excerptAround(text, term string, width int) string {
	text = norm.NFC.String(strings.Join(strings.Fields(text), " "))
	if width <= 0 || text == "" {
		return ""
	}
	runes := []rune(text)
	lower := []rune(strings.ToLower(text))
	needle := []rune(normalizeSearch(term))
	position := -1
	for index := 0; index+len(needle) <= len(lower); index++ {
		if string(lower[index:index+len(needle)]) == string(needle) {
			position = index
			break
		}
	}
	if position < 0 || uniseg.StringWidth(text) <= width {
		return truncate(text, width)
	}
	before := string(runes[:position])
	prefix := tailWidth(before, min(24, max(0, width/3)))
	excerpt := prefix + string(runes[position:])
	if prefix != before {
		excerpt = "…" + excerpt
	}
	return truncate(excerpt, width)
}

func tailWidth(text string, width int) string {
	if width <= 0 {
		return ""
	}
	clusters := []string{}
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		clusters = append(clusters, graphemes.Str())
	}
	used, start := 0, len(clusters)
	for start > 0 {
		clusterWidth := uniseg.StringWidth(clusters[start-1])
		if used+clusterWidth > width {
			break
		}
		used += clusterWidth
		start--
	}
	return strings.Join(clusters[start:], "")
}

func (model *Model) recordSearch(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		return
	}
	for index, previous := range model.searchHistory {
		if previous == query {
			model.searchHistory = append(model.searchHistory[:index], model.searchHistory[index+1:]...)
			break
		}
	}
	model.searchHistory = append([]string{query}, model.searchHistory...)
	if len(model.searchHistory) > 5 {
		model.searchHistory = model.searchHistory[:5]
	}
	model.searchHistoryCursor = -1
}

type matchRange struct {
	start int
	end   int
}

func matchRanges(text, query string) ([]matchRange, string) {
	text = norm.NFC.String(text)
	lower := []rune(strings.ToLower(text))
	ranges := []matchRange{}
	for _, term := range strings.Fields(normalizeSearch(query)) {
		needle := []rune(term)
		if len(needle) == 0 {
			continue
		}
		for start := 0; start+len(needle) <= len(lower); start++ {
			if string(lower[start:start+len(needle)]) != string(needle) {
				continue
			}
			ranges = append(ranges, matchRange{start: start, end: start + len(needle)})
			start += len(needle) - 1
		}
	}
	sort.Slice(ranges, func(first, second int) bool { return ranges[first].start < ranges[second].start })
	merged := ranges[:0]
	for _, current := range ranges {
		if len(merged) > 0 && current.start <= merged[len(merged)-1].end {
			merged[len(merged)-1].end = max(merged[len(merged)-1].end, current.end)
			continue
		}
		merged = append(merged, current)
	}
	return merged, text
}

func highlightMatches(text, query string, base, highlight lipgloss.Style) string {
	ranges, normalized := matchRanges(text, query)
	if len(ranges) == 0 {
		return base.Render(normalized)
	}
	if background := base.GetBackground(); background != nil {
		highlight = highlight.Background(background)
	}
	runes := []rune(normalized)
	var output strings.Builder
	position := 0
	for _, match := range ranges {
		output.WriteString(base.Render(string(runes[position:match.start])))
		output.WriteString(highlight.Render(string(runes[match.start:match.end])))
		position = match.end
	}
	output.WriteString(base.Render(string(runes[position:])))
	return output.String()
}

func (model Model) handleGlobalKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch message.String() {
	case "ctrl+t":
		if model.globalCursor >= 0 && model.globalCursor < len(model.globalItems) {
			model.toggleComparison(model.globalItems[model.globalCursor])
		}
		return model, nil
	case "ctrl+o":
		return model.openComparison(true)
	case "esc":
		model.globalActive = false
		model.globalInput.Blur()
		return model, nil
	case "enter":
		return model.selectGlobalStory()
	case "ctrl+r":
		if len(model.searchHistory) > 0 {
			model.searchHistoryCursor = (model.searchHistoryCursor + 1) % len(model.searchHistory)
			model.globalInput.SetValue(model.searchHistory[model.searchHistoryCursor])
			model.globalInput.CursorEnd()
			model.filterGlobal()
		}
		return model, nil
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
	model.recordSearch(model.globalInput.Value())
	model.globalActive = false
	model.returnToGlobal = true
	model.globalInput.Blur()
	model.activeViewID = "all"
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

func (model Model) globalContentWidth() int {
	width := min(100, max(38, model.width-8))
	return max(20, width-4)
}

func (model Model) globalVisible() int {
	height := min(30, max(10, model.height-4))
	scopeRows := len(wrap(globalSearchScope, model.globalContentWidth()))
	return max(1, (height-8-scopeRows)/3)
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
	query := strings.TrimSpace(model.globalInput.Value())
	width := min(100, max(38, model.width-8))
	height := min(30, max(10, model.height-4))
	contentWidth := model.globalContentWidth()
	input := model.globalInput
	input.Width = contentWidth - 2
	lines := []string{
		titleStyle.Render("GLOBAL SEARCH") + mutedStyle.Render(fmt.Sprintf("  %d of %d matches · all sources", len(model.globalItems), model.globalTotal)),
		input.View(),
	}
	for _, scopeLine := range wrap(globalSearchScope, contentWidth) {
		lines = append(lines, mutedStyle.Render(scopeLine))
	}
	lines = append(lines, mutedStyle.Render(strings.Repeat(model.symbols.horizontal, contentWidth)))
	if len(model.globalItems) == 0 {
		lines = append(lines, "", mutedStyle.Render("No matching stories. Try fewer or different keywords."))
	}
	visible := model.globalVisible()
	start := min(model.globalOffset, len(model.globalItems))
	end := min(len(model.globalItems), start+visible)
	for index := start; index < end; index++ {
		item := model.globalItems[index]
		source := model.sourceByID(item.SourceID)
		titleText := item.Title
		if model.isBookmarked(item.ID) {
			titleText = model.symbols.bookmarked + " " + titleText
		}
		if model.isPinned(item.ID) {
			titleText = model.symbols.pinned + " " + titleText
		}
		title := truncate(titleText, contentWidth-2)
		meta := truncate(source.Name+" / "+source.Channel+" · "+relativeTime(item.Published), contentWidth-2)
		excerpt := matchExcerpt(item, source, query, contentWidth-4)
		row := highlightMatches(title, query, titleStyle, matchStyle) + "\n" + mutedStyle.Render(meta) + "\n" + highlightMatches(excerpt, query, mutedStyle, matchStyle)
		if index == model.globalCursor {
			selectedTitle := highlightMatches(model.symbols.selected+" "+title, query, selectedStyle, selectedMatchStyle)
			selectedExcerpt := highlightMatches("  "+excerpt, query, selectedStyle, selectedMatchStyle)
			row = selectedStyle.Width(contentWidth).Render(selectedTitle + "\n" + selectedStyle.Render("  "+meta) + "\n" + selectedExcerpt)
		}
		lines = append(lines, row)
	}
	lines = append(lines, "", mutedStyle.Render("↑↓ select · ctrl-t pin · ctrl-o compare · enter read · esc close"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}
