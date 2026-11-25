package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

func (model Model) View() string {
	if !model.ready {
		return baseStyle.Render("\n  Starting rsscli…\n")
	}
	if model.help {
		return model.helpView()
	}
	if model.globalActive {
		return model.globalSearchView()
	}
	header := model.headerView()
	footer := model.footerView()
	bodyHeight := max(6, model.height-lipgloss.Height(header)-lipgloss.Height(footer))
	body := model.bodyView(bodyHeight)
	return baseStyle.Render(header + "\n" + body + "\n" + footer)
}

func (model Model) headerView() string {
	if model.width < 90 || model.height < 25 {
		title := logoStyle.Render(" RSSCLI ") + mutedStyle.Render("  world news, cross-checked")
		return title + mutedStyle.Render(strings.Repeat(" ", max(1, model.width-lipgloss.Width(title)-1)))
	}
	logo := logoStyle.Render(joinLines(bigLogo))
	counts := fmt.Sprintf("%d stories  ·  %d sources", len(model.items), len(model.sources))
	status := "LIVE"
	if len(model.loading) > 0 {
		status = fmt.Sprintf("%s SYNCING %d", model.spinner.View(), len(model.loading))
	} else if model.failedCount() > 0 {
		status = fmt.Sprintf("%d FEEDS OFFLINE", model.failedCount())
	}
	right := titleStyle.Render("WORLD NEWS / MANY ANGLES") + "\n" +
		mutedStyle.Render("Wire reports · broadcasters · China & Asia") + "\n\n" +
		accentStyle.Render(status) + mutedStyle.Render("   "+counts)
	return lipgloss.JoinHorizontal(lipgloss.Top, "  ", logo, "   ", right)
}

func (model Model) bodyView(height int) string {
	if model.width >= 118 {
		sourcesWidth, articlesWidth := 26, 47
		readerWidth := max(30, model.width-sourcesWidth-articlesWidth)
		return lipgloss.JoinHorizontal(lipgloss.Top,
			model.sourcesView(sourcesWidth, height),
			model.articlesView(articlesWidth, height),
			model.readerView(readerWidth, height),
		)
	}
	if model.width >= 78 {
		if model.focus == readerPane {
			articlesWidth := min(43, model.width/2)
			return lipgloss.JoinHorizontal(lipgloss.Top,
				model.articlesView(articlesWidth, height),
				model.readerView(model.width-articlesWidth, height),
			)
		}
		sourcesWidth := min(28, model.width/3)
		return lipgloss.JoinHorizontal(lipgloss.Top,
			model.sourcesView(sourcesWidth, height),
			model.articlesView(model.width-sourcesWidth, height),
		)
	}
	switch model.focus {
	case sourcesPane:
		return model.sourcesView(model.width, height)
	case readerPane:
		return model.readerView(model.width, height)
	default:
		return model.articlesView(model.width, height)
	}
}

func panel(width, height int, focused bool, content string) string {
	style := panelStyle
	if focused {
		style = focusedPanelStyle
	}
	return style.Width(max(1, width-2)).Height(max(1, height-2)).Render(content)
}

func (model Model) sourcesView(width, height int) string {
	contentWidth := max(8, width-4)
	lines := []string{titleStyle.Render("SOURCES"), mutedStyle.Render("a: all · e: edit"), ""}
	visible := max(1, height-5)
	start := min(model.sourceOffset, len(model.sources))
	end := min(len(model.sources)+1, start+visible)
	for index := start; index < end; index++ {
		prefix := "  "
		if index == model.sourceCursor {
			prefix = "› "
		}
		var line string
		if index == 0 {
			line = prefix + pad("All sources", contentWidth-6) + fmt.Sprintf("%4d", model.totalCached())
		} else {
			source := model.sources[index-1]
			result := model.results[source.ID]
			symbol := "·"
			count := ""
			if model.loading[source.ID] {
				symbol = "↻"
			} else if result.Err != nil && len(result.Items) == 0 {
				symbol = "!"
			} else if len(result.Items) > 0 {
				symbol = "✓"
				count = fmt.Sprintf("%d", len(result.Items))
			}
			label := source.Name
			if source.Channel != "World" && source.Channel != "English" {
				label += " " + source.Channel
			}
			line = prefix + pad(symbol+" "+truncate(label, contentWidth-9), contentWidth-6) + fmt.Sprintf("%4s", count)
		}
		if index == model.sourceCursor {
			lines = append(lines, selectedStyle.Width(contentWidth).Render(line))
		} else {
			lines = append(lines, line)
		}
	}
	return panel(width, height, model.focus == sourcesPane, joinLines(lines))
}

func (model Model) articlesView(width, height int) string {
	contentWidth := max(12, width-4)
	title := "STORIES"
	if model.sourceCursor > 0 {
		source := model.sources[model.sourceCursor-1]
		title = strings.ToUpper(truncate(source.Name+" / "+source.Channel, contentWidth))
	}
	lines := []string{titleStyle.Render(title)}
	if model.query != "" {
		lines = append(lines, amberStyle.Render("filter: "+model.query))
	} else {
		lines = append(lines, mutedStyle.Render(fmt.Sprintf("%d stories · newest first", len(model.items))))
	}
	if len(model.items) == 0 {
		lines = append(lines, "", mutedStyle.Render("No stories to show."))
		if len(model.loading) > 0 {
			lines = append(lines, accentStyle.Render(model.spinner.View()+" Fetching feeds…"))
		} else {
			lines = append(lines, mutedStyle.Render("Try another source or press r."))
		}
		return panel(width, height, model.focus == articlesPane, joinLines(lines))
	}
	visible := max(1, (height-4)/3)
	start := min(model.articleOffset, len(model.items)-1)
	end := min(len(model.items), start+visible)
	for index := start; index < end; index++ {
		item := model.items[index]
		source := model.sourceByID(item.SourceID)
		unread := "•"
		if model.read[item.ID] {
			unread = " "
		}
		wrapped := wrap(item.Title, contentWidth-3)
		first, second := "", ""
		if len(wrapped) > 0 {
			first = wrapped[0]
		}
		if len(wrapped) > 1 {
			second = wrapped[1]
		}
		meta := truncate(source.Name+" · "+relativeTime(item.Published), contentWidth-3)
		row := accentStyle.Render(unread) + " " + articleTitleStyle.Render(first) + "\n" +
			"  " + articleTitleStyle.Render(second) + "\n" +
			"  " + mutedStyle.Render(meta)
		if index == model.articleCursor {
			row = selectedStyle.Width(contentWidth).Render(row)
		}
		lines = append(lines, row)
	}
	return panel(width, height, model.focus == articlesPane, joinLines(lines))
}

func (model Model) readerView(width, height int) string {
	model.reader.Width = max(1, width-4)
	model.reader.Height = max(1, height-4)
	content := titleStyle.Render("READER") + mutedStyle.Render("  M: full · o: original") + "\n" + model.reader.View()
	return panel(width, height, model.focus == readerPane, content)
}

func (model Model) articleText(item feed.Item) string {
	width := max(20, model.reader.Width-2)
	source := model.sourceByID(item.SourceID)
	lines := []string{accentStyle.Render(strings.ToUpper(source.Name + " / " + source.Channel)), ""}
	lines = append(lines, titleStyle.Render(joinLines(wrap(item.Title, width))))
	meta := relativeTime(item.Published)
	if !item.Published.IsZero() {
		meta = item.Published.Local().Format("Monday, 02 January 2006 · 15:04 MST")
	}
	if item.Author != "" {
		meta += " · " + item.Author
	}
	body := item.Content
	if body == "" {
		body = item.Summary
	}
	if full, cached := model.remote[item.ID]; cached {
		body = full.Text
		if full.Byline != "" {
			meta = strings.TrimSuffix(meta, " · "+item.Author) + " · " + full.Byline
		}
	}
	lines = append(lines, "", mutedStyle.Render(joinLines(wrap(meta, width))), "", mutedStyle.Render(strings.Repeat("─", min(width, 56))), "")
	if _, cached := model.remote[item.ID]; cached {
		lines = append(lines, accentStyle.Render("FULL ARTICLE · CACHED AFTER DOWNLOAD"), "")
	}
	if body != "" {
		lines = append(lines, joinLines(wrap(body, width)))
	} else {
		lines = append(lines, mutedStyle.Render("This feed supplies a headline only. Press M to fetch the full article."))
	}
	if model.remoteLoading[item.ID] {
		lines = append(lines, "", accentStyle.Render(model.spinner.View()+" Fetching full article from the publisher…"))
	}
	lines = append(lines, "", mutedStyle.Render(strings.Repeat("─", min(width, 56))), "", amberStyle.Render("ABOUT THIS SOURCE"))
	lines = append(lines, mutedStyle.Render(joinLines(wrap(source.Note, width))), "", mutedStyle.Render(joinLines(wrap(source.Delivery, width))))
	if item.Link != "" {
		lines = append(lines, "", accentStyle.Render("M: fetch full article · o: open original"))
	}
	return joinLines(lines)
}

func (model Model) welcomeText() string {
	width := max(20, model.reader.Width-2)
	text := "Choose a source or browse all stories. The reader shows feed text; press M to download the publisher's full article when available, or o to open it in a browser."
	if model.query != "" {
		text = "No stories match “" + model.query + "”. Press f and then Esc to clear the filter."
	}
	lines := []string{titleStyle.Render("BUILD YOUR FACT BASELINE"), "", joinLines(wrap(text, width)), "", amberStyle.Render("A BETTER READING HABIT"), ""}
	lines = append(lines, mutedStyle.Render(joinLines(wrap("Start with Reuters or AP for what happened. Compare BBC or DW for international framing, then add Sixth Tone, Caixin, SCMP, or The Straits Times for detail and regional perspective. No source is bias-free.", width))))
	return joinLines(lines)
}

func (model Model) footerView() string {
	width := max(20, model.width)
	var status string
	if model.searching {
		status = model.search.View() + mutedStyle.Render("  enter: apply · esc: clear")
	} else {
		status = mutedStyle.Render(truncate(model.status, width-2))
	}
	keys := keyStyle.Render(" ? ") + mutedStyle.Render(" help  ") +
		keyStyle.Render(" / ") + mutedStyle.Render(" global  ") +
		keyStyle.Render(" o ") + mutedStyle.Render(" open  ") +
		keyStyle.Render(" r ") + mutedStyle.Render(" refresh  ") +
		keyStyle.Render(" q ") + mutedStyle.Render(" quit")
	return status + "\n" + keys
}

func (model Model) helpView() string {
	left := `NAVIGATE
j / k, ↑ / ↓     Move or scroll
h / l, ← / →     Switch panes
tab, 1 2 3       Cycle / jump to pane
enter            Select feed / read story
g / G            Top / bottom
[ / ]            Previous / next story

ACTIONS
/                Global story search
f                Filter current source
e                Edit sources in $EDITOR
a                All sources
r                Refresh selected / all
o                Open original article
M                Fetch full article text
m                Toggle read state
pgup / pgdn      Scroll reader faster
q                Quit`
	right := `READING WELL
Reuters & AP     Factual wire baseline
BBC & DW         Public-broadcaster view
Economist        Analysis with a stance
Sixth Tone       Chinese society detail
Caixin           Chinese business detail
SCMP             Hong Kong / China view
Straits Times    Southeast Asian view
CMP              Chinese media analysis

M downloads full text when the publisher permits it.
A failed live refresh leaves cached stories available.
Source notes appear beneath every article.`
	if model.width < 100 {
		content := logoStyle.Render(" RSSCLI / FIELD GUIDE ") + "\n\n" + left +
			"\n\n" + accentStyle.Render("Press ?, Esc, or q to return.")
		return baseStyle.Width(model.width).Height(model.height).Padding(0, 1).Render(content)
	}
	content := logoStyle.Render(" RSSCLI / FIELD GUIDE ") + "\n\n" +
		lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", 5), mutedStyle.Render(right)) +
		"\n\n" + accentStyle.Render("Press ?, Esc, or q to return.")
	return baseStyle.Width(model.width).Height(model.height).Padding(1, 2).Render(content)
}

func (model Model) failedCount() int {
	count := 0
	for _, source := range model.sources {
		if result := model.results[source.ID]; result.Err != nil {
			count++
		}
	}
	return count
}

func (model Model) totalCached() int {
	total := 0
	for _, source := range model.sources {
		total += len(model.results[source.ID].Items)
	}
	return total
}
