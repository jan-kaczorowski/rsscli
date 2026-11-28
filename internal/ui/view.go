package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

var (
	liveStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color(colorGreen)).Bold(true)
	tabStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBackground)).Background(lipgloss.Color(colorBlue)).Bold(true)
	modeStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBackground)).Background(lipgloss.Color(colorBlue)).Bold(true)
	dividerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBorder))
)

func (model Model) View() string {
	if !model.ready {
		return baseStyle.Render("\n  Starting rsscli…\n")
	}
	if model.help {
		return model.helpView()
	}
	if model.managerActive {
		return model.managerView()
	}
	if model.compareActive {
		return model.comparisonView()
	}
	if model.viewActive {
		return model.viewSelectorView()
	}
	if model.commandActive {
		return model.commandPaletteView()
	}
	if model.globalActive {
		return model.globalSearchView()
	}
	if model.sourceActive {
		return model.sourceJumpView()
	}
	header := model.headerView()
	footer := model.footerView()
	status := model.statusView()
	if model.width < 68 {
		if model.focus == readerPane {
			readerHeight := max(5, model.height-lipgloss.Height(header)-lipgloss.Height(status)-1)
			return baseStyle.MaxWidth(model.width).Render(header + "\n" + model.readerView(model.width, readerHeight) + "\n" + status + footer)
		}
		return baseStyle.MaxWidth(model.width).Render(header + "\n" + model.storiesView() + "\n" + status + footer)
	}
	stories := model.storiesView()
	readerHeight := max(5, model.height-lipgloss.Height(header)-lipgloss.Height(stories)-lipgloss.Height(status)-1)
	reader := model.readerView(model.width, readerHeight)
	return baseStyle.MaxWidth(model.width).Render(header + "\n" + stories + "\n" + reader + "\n" + status + footer)
}

func (model Model) headerView() string {
	lines := []string{model.mastheadView(), model.sourceTabsView()}
	if model.activeViewID != "" && model.activeViewID != "all" {
		lines = append(lines, amberStyle.Render("VIEW "+model.currentViewName())+mutedStyle.Render("  v change · a all"))
	}
	if model.searching || model.query != "" {
		scope := "All sources"
		if model.sourceCursor > 0 {
			source := model.sources[model.sourceCursor-1]
			scope = source.Name + " / " + source.Channel
		}
		if model.searching {
			input := model.search
			input.Width = max(10, model.width-lipgloss.Width(scope)-22)
			lines = append(lines, amberStyle.Render("FILTER "+scope+"  ")+input.View()+mutedStyle.Render("  enter apply · esc clear"))
		} else {
			lines = append(lines, amberStyle.Render("FILTER "+scope+" / "+model.query)+mutedStyle.Render("  f edit · esc clear"))
		}
	}
	lines = append(lines, model.divider(model.width))
	return joinLines(lines)
}

func (model Model) headerLines() int {
	lines := 3
	if model.activeViewID != "" && model.activeViewID != "all" {
		lines++
	}
	if model.searching || model.query != "" {
		lines++
	}
	return lines
}

func (model Model) mastheadView() string {
	left := logoStyle.Render("rss.cli")
	status := liveStyle.Render(model.symbols.unread + " READY")
	if model.offline {
		status = amberStyle.Render(model.symbols.unread + " OFFLINE")
	} else if len(model.loading) > 0 {
		status = accentStyle.Render(fmt.Sprintf("%s SYNC %d", model.progress(), len(model.loading)))
	} else if model.failedCount() > 0 {
		status = amberStyle.Render(fmt.Sprintf("%s %d STALE", model.symbols.unread, model.failedCount()))
	}
	sourceLabel := "sources"
	if len(model.sources) == 1 {
		sourceLabel = "source"
	}
	rightText := fmt.Sprintf("%d stories · %d %s", model.totalCached(), len(model.sources), sourceLabel)
	if model.width < 60 {
		rightText = fmt.Sprintf("%d stories", model.totalCached())
	}
	right := status + mutedStyle.Render("  "+rightText)
	middleText := "WORLD NEWS / MANY ANGLES"
	if model.width >= 105 {
		middleText += "  wire reports · broadcasters · China & Asia"
	}
	available := model.width - lipgloss.Width(left) - lipgloss.Width(right) - 6
	if available < 0 {
		available = 0
	}
	middle := ""
	if available > 0 {
		middle = titleStyle.Render(truncate(middleText, available))
	}
	gap := max(1, model.width-lipgloss.Width(left)-lipgloss.Width(middle)-lipgloss.Width(right)-3)
	return " " + left + "  " + middle + strings.Repeat(" ", gap) + right
}

func (model Model) sourceTabsView() string {
	if len(model.sources) == 0 {
		return ""
	}
	start := max(0, min(model.sourceOffset, len(model.sources)))
	used := 0
	parts := []string{}
	if start > 0 {
		parts = append(parts, mutedStyle.Render(model.symbols.left))
		used = 2
	}
	end := start
	reserve := 12
	for index := start; index < len(model.sources)+1; index++ {
		label := model.sourceTabLabel(index)
		width := lipgloss.Width(label) + 2
		if used+width > model.width-reserve && len(parts) > 0 {
			break
		}
		rendered := mutedStyle.Render(" " + label + " ")
		if index == model.sourceCursor {
			rendered = tabStyle.Render(" " + label + " ")
		}
		parts = append(parts, rendered)
		used += width + 2
		end = index + 1
	}
	hidden := len(model.sources) + 1 - end
	if hidden > 0 {
		parts = append(parts, mutedStyle.Render(fmt.Sprintf("+%d more %s", hidden, model.symbols.right)))
	}
	return strings.Join(parts, "  ")
}

func (model Model) sourceTabLabel(index int) string {
	if index == 0 {
		return fmt.Sprintf("All %d", model.totalCached())
	}
	source := model.sources[index-1]
	name := source.Name
	duplicates := 0
	for _, candidate := range model.sources {
		if candidate.Name == source.Name {
			duplicates++
		}
	}
	if duplicates > 1 {
		name += " " + source.Channel
	}
	result := model.results[source.ID]
	stale := ""
	if result.Err != nil {
		stale = " !"
	}
	return fmt.Sprintf("%s %d%s", name, len(result.Items), stale)
}

func (model Model) tabVisible(index, start int) bool {
	if index < start {
		return false
	}
	if index == start {
		return true
	}
	available := max(10, model.width-12)
	if start > 0 {
		available -= 2
	}
	used := 0
	for current := start; current <= index; current++ {
		used += lipgloss.Width(model.sourceTabLabel(current)) + 4
	}
	return used <= available
}

func (model Model) storyRows() int {
	if model.width < 68 && model.focus != readerPane {
		return max(4, model.height-model.headerLines()-lipgloss.Height(model.statusView())-3)
	}
	return max(4, min(12, model.height/4))
}

const ageColumnWidth = 6

func (model Model) storiesView() string {
	sourceWidth := 20
	if model.width < 130 {
		sourceWidth = 16
	}
	if model.width < 90 {
		sourceWidth = 12
	}
	titleWidth := max(10, model.width-sourceWidth-11)
	lines := []string{mutedStyle.Render("  " + fmt.Sprintf("%6s", "AGE") + "  " + pad("SOURCE", sourceWidth) + " TITLE")}
	if len(model.items) == 0 {
		message := "No stories in this view. Press r to refresh or / to search every source."
		if len(model.loading) > 0 {
			message = model.progress() + " Fetching feeds…"
		}
		lines = append(lines, mutedStyle.Render("  "+message))
	}
	start := min(model.articleOffset, max(0, len(model.items)-1))
	end := min(len(model.items), start+model.storyRows())
	for index := start; index < end; index++ {
		item := model.items[index]
		source := model.sourceByID(item.SourceID)
		dot := mutedStyle.Render(model.symbols.read) + " "
		if !model.read[item.ID] {
			dot = accentStyle.Render(model.symbols.unread) + " "
		}
		age := mutedStyle.Render(fmt.Sprintf("%6s", compactTime(item)))
		sourceLabel := sourceAccent(source.ID).Render(pad(source.Name, sourceWidth))
		titleText := item.Title
		if model.isBookmarked(item.ID) {
			titleText = model.symbols.bookmarked + " " + titleText
		}
		if model.isPinned(item.ID) {
			titleText = model.symbols.pinned + " " + titleText
		}
		title := articleTitleStyle.Render(truncate(titleText, titleWidth))
		row := dot + age + "  " + sourceLabel + " " + title
		if index == model.articleCursor {
			unread := model.symbols.read
			if !model.read[item.ID] {
				unread = model.symbols.unread
			}
			background := lipgloss.Color(colorSelection)
			foreground := lipgloss.Color(colorBright)
			style := selectedStyle
			if model.focus == articlesPane {
				background = lipgloss.Color(colorBlue)
				foreground = lipgloss.Color(colorBackground)
				style = activeRowStyle
			}
			if value, ok := style.GetBackground().(lipgloss.Color); ok {
				background = value
			}
			if value, ok := style.GetForeground().(lipgloss.Color); ok {
				foreground = value
			}
			segmentStyle := lipgloss.NewStyle().Foreground(foreground).Background(background).Bold(true)
			selected := segmentStyle.Render(model.symbols.selected+unread+fmt.Sprintf("%6s", compactTime(item))+"  ") +
				selectedSourceStyle(source.ID, background, foreground).Render(pad(source.Name, sourceWidth)) +
				segmentStyle.Render(" ") +
				articleTitleStyle.Foreground(foreground).Background(background).Render(truncate(titleText, titleWidth))
			row = style.Width(model.width).Render(selected)
		}
		lines = append(lines, row)
	}
	for len(lines) < model.storyRows()+1 {
		lines = append(lines, "")
	}
	lines = append(lines, model.divider(model.width))
	return joinLines(lines)
}

func compactTime(item feed.Item) string {
	if item.Published.IsZero() {
		return "none"
	}
	relative := strings.TrimSuffix(relativeTime(item.Published), " ago")
	if len(relative) > ageColumnWidth {
		return item.Published.Local().Format("02 Jan")
	}
	return relative
}

func (model Model) readerView(width, height int) string {
	if width < 92 || height < 18 {
		model.reader.Width = max(10, width-2)
		model.reader.Height = max(1, height)
		return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 1).Render(model.reader.View())
	}
	leftWidth := width * 2 / 3
	rightWidth := width - leftWidth - 1
	model.reader.Width = max(20, leftWidth-2)
	model.reader.Height = max(1, height)
	left := lipgloss.NewStyle().Width(leftWidth).Height(height).Padding(0, 1).Render(model.reader.View())
	divider := dividerStyle.Render(strings.Repeat(model.symbols.vertical+"\n", max(1, height-1)) + model.symbols.vertical)
	right := model.metadataView(rightWidth, height)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, divider, right)
}

func (model Model) metadataView(width, height int) string {
	contentWidth := max(12, width-4)
	item, ok := model.currentItem()
	if !ok {
		content := titleStyle.Render("ARTICLE") + "\n\n" +
			mutedStyle.Render(joinLines(wrap("Select a story, or press / for global search.\n\nM downloads full text when available. e edits the source catalog.", contentWidth)))
		return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 2).Render(content)
	}
	source := model.sourceByID(item.SourceID)
	result := model.results[item.SourceID]
	delivery := deliveryRoute(result.UsedURL)
	if !result.FetchedAt.IsZero() {
		delivery += " · " + relativeTime(result.FetchedAt)
	}
	lines := []string{
		mutedStyle.Render("SOURCE"),
		sourceAccent(source.ID).Render(joinLines(wrap(source.Name, contentWidth))), "",
		mutedStyle.Render("FEED"),
		joinLines(wrap(source.Channel, contentWidth)), "",
		mutedStyle.Render("DELIVERY"),
		joinLines(wrap(delivery, contentWidth)), "",
		mutedStyle.Render("PUBLISHED"),
	}
	published := "Undated"
	if !item.Published.IsZero() {
		published = item.Published.Local().Format("Mon 02 Jan 2006 · 15:04 MST")
	}
	lines = append(lines, joinLines(wrap(published, contentWidth)), "", mutedStyle.Render("CONTENT"))
	if full, cached := model.remote[item.ID]; cached {
		lines = append(lines, liveStyle.Render(model.symbols.ok+" Publisher text · cached"))
		if full.SiteName != "" && full.SiteName != source.Name {
			lines = append(lines, mutedStyle.Render(truncate(full.SiteName, contentWidth)))
		}
	} else if model.remoteLoading[item.ID] {
		lines = append(lines, accentStyle.Render(model.progress()+" Publisher text pending"))
	} else if failure := model.remoteErrors[item.ID]; failure != "" {
		lines = append(lines, errorStyle.Render("Download failed"), errorStyle.Render(joinLines(wrap(failure, contentWidth))))
	} else if item.Content != "" {
		lines = append(lines, mutedStyle.Render("Feed article text"))
	} else if item.Summary != "" {
		lines = append(lines, mutedStyle.Render("Feed summary"))
	} else {
		lines = append(lines, mutedStyle.Render("Headline only"))
	}
	if words := model.readingWordCount(item); words > 0 {
		lines = append(lines, "", mutedStyle.Render("READING"), mutedStyle.Render(fmt.Sprintf("%d words · %d min", words, estimatedMinutes(words))))
	}
	lines = append(lines, "", "", accentStyle.Render("o")+mutedStyle.Render("  open original"))
	if _, cached := model.remote[item.ID]; cached {
		action := "  show publisher text"
		if !model.showSummary {
			action = "  show feed text"
		}
		lines = append(lines, accentStyle.Render("m")+mutedStyle.Render(action))
	} else {
		lines = append(lines, accentStyle.Render("M")+mutedStyle.Render("  fetch publisher text"))
	}
	readAction := "  mark read"
	if model.read[item.ID] {
		readAction = "  mark unread"
	}
	lines = append(lines, accentStyle.Render("u")+mutedStyle.Render(readAction), "", accentStyle.Render("i")+mutedStyle.Render("  source notes"))
	if model.sourceInfo {
		lines = append(lines, "", mutedStyle.Render("PERSPECTIVE"), joinLines(wrap(source.Note, contentWidth)))
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	content := joinLines(lines)
	return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 2).Render(content)
}

func deliveryRoute(rawURL string) string {
	switch {
	case strings.Contains(rawURL, "news.google.com"):
		return "Google News fallback"
	case strings.Contains(rawURL, "rsshub"):
		return "RSSHub fallback"
	case rawURL != "":
		return "Publisher RSS"
	default:
		return "No successful delivery yet"
	}
}

func estimatedMinutes(words int) int {
	return max(1, (words+199)/200)
}

func (model Model) readingWordCount(item feed.Item) int {
	body := item.Content
	if body == "" {
		body = item.Summary
	}
	if full, cached := model.remote[item.ID]; cached && !model.showSummary {
		body = full.Text
	}
	return len(strings.Fields(body))
}

func (model Model) articleText(item feed.Item) string {
	width := max(20, model.reader.Width-2)
	source := model.sourceByID(item.SourceID)
	lines := []string{mutedStyle.Render(strings.ToUpper(source.Name + " / " + source.Channel))}
	lines = append(lines, titleStyle.Render(joinLines(wrap(item.Title, width))))
	compact := model.width < 92 || model.reader.Height < 18
	if compact {
		author := item.Author
		if full, cached := model.remote[item.ID]; cached && full.Byline != "" {
			author = full.Byline
		}
		published := "Undated"
		if !item.Published.IsZero() {
			published = item.Published.Local().Format("02 Jan 2006 · 15:04 MST")
		}
		if author != "" {
			published += " · " + author
		}
		if words := model.readingWordCount(item); words > 0 {
			published += fmt.Sprintf(" · %d min", estimatedMinutes(words))
		}
		lines = append(lines, mutedStyle.Render(joinLines(wrap(published, width))))
	}
	lines = append(lines, "")
	feedBody := item.Content
	if feedBody == "" {
		feedBody = item.Summary
	}
	body := feedBody
	if full, cached := model.remote[item.ID]; cached && !model.showSummary {
		body = full.Text
	}
	if body != "" {
		lines = append(lines, joinLines(wrap(body, width)))
	} else if _, cached := model.remote[item.ID]; cached && model.showSummary {
		lines = append(lines, mutedStyle.Render("This feed supplies a headline only. Press m for the downloaded article."))
	} else {
		lines = append(lines, mutedStyle.Render("This feed supplies a headline only. Press M to fetch the full article."))
	}
	if failure := model.remoteErrors[item.ID]; failure != "" && compact {
		lines = append(lines, "", errorStyle.Render(joinLines(wrap("Publisher text failed: "+failure+" · M retries · o opens link", width))))
	}
	if model.remoteLoading[item.ID] {
		lines = append(lines, "", accentStyle.Render(model.progress()+" Fetching publisher text; feed content remains available…"))
	}
	if model.sourceInfo && compact {
		lines = append(lines, "", amberStyle.Render("PERSPECTIVE"), mutedStyle.Render(joinLines(wrap(source.Note, width))))
	}
	return joinLines(lines)
}

func (model Model) welcomeText() string {
	width := max(20, model.reader.Width-2)
	text := "Select a story to read. Press M to download publisher text when available, or o to open the publisher."
	if model.firstLaunch {
		text = "Welcome. j/k selects headlines · Enter reads · / searches all sources · s jumps to a source · e manages feeds. Start on All, then open a story when you are ready to mark it read."
	}
	if model.query != "" {
		text = "No stories match “" + model.query + "”. Press f and then Esc to clear the filter."
	}
	lines := []string{titleStyle.Render("BUILD YOUR FACT BASELINE"), "", joinLines(wrap(text, width)), "", amberStyle.Render("A BETTER READING HABIT"), ""}
	lines = append(lines, mutedStyle.Render(joinLines(wrap("Start with Reuters or AP for what happened. Compare BBC or DW for international framing, then add Sixth Tone, Caixin, SCMP, or The Straits Times for detail and regional perspective. No source is bias-free.", width))))
	return joinLines(lines)
}

func (model Model) statusView() string {
	if model.status == "" {
		return ""
	}
	style := amberStyle
	lower := normalizeSearch(model.status)
	if strings.Contains(lower, "fail") || strings.Contains(lower, "corrupt") || strings.Contains(lower, "could not") {
		style = errorStyle
	}
	return style.Render(" "+truncate(model.status, max(8, model.width-2))) + "\n"
}

func (model Model) footerPosition() string {
	if len(model.items) == 0 {
		return fmt.Sprintf("0 / %d", len(model.items))
	}
	if model.focus == readerPane {
		return fmt.Sprintf("%d%%", int(model.reader.ScrollPercent()*100))
	}
	return fmt.Sprintf("%d / %d", model.articleCursor+1, len(model.items))
}

func (model Model) footerView() string {
	mode := "HEADLINES"
	if model.focus == readerPane {
		mode = "ARTICLE"
	} else if model.focus == sourcesPane {
		mode = "SOURCES"
	}
	left := modeStyle.Render(" " + mode + " ")
	position := model.footerPosition()
	center := model.footerHints()
	gap := max(1, model.width-lipgloss.Width(left)-lipgloss.Width(center)-lipgloss.Width(position)-4)
	return left + "  " + center + strings.Repeat(" ", gap) + mutedStyle.Render(position)
}

func (model Model) divider(width int) string {
	return dividerStyle.Render(strings.Repeat(model.symbols.horizontal, max(1, width)))
}

func sourceAccent(id string) lipgloss.Style {
	colors := map[string]string{
		"reuters-world": colorAccent, "reuters-business": colorAccent,
		"ap-top": colorRed, "bbc-world": colorPurple, "economist-week": colorAmber,
		"dw-world": colorGreen, "sixth-tone": colorGreen, "caixin-global": colorPurple,
		"scmp-china": colorAmber, "scmp-business": colorAmber,
		"straits-asia": colorBlue, "straits-world": colorBlue, "straits-business": colorBlue,
		"china-media-project": colorAccent,
	}
	color, ok := colors[id]
	if !ok {
		palette := []string{colorAccent, colorBlue, colorPurple, colorGreen, colorAmber}
		hash := 0
		for _, char := range id {
			hash = (hash*31 + int(char)) % len(palette)
		}
		color = palette[hash]
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

func panel(width, height int, focused bool, content string) string {
	style := panelStyle
	if focused {
		style = focusedPanelStyle
	}
	return style.Width(max(1, width-2)).Height(max(1, height-2)).Render(content)
}

func (model Model) helpView() string {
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
m switches downloaded text and the original feed text.
A failed live refresh leaves cached stories available.
Source notes are available with i.`
	if model.width < 100 || model.height < 32 {
		content := logoStyle.Render(" RSSCLI / FIELD GUIDE ") + "\n\n" + compactHelp(max(20, model.width-4)) +
			"\n" + accentStyle.Render("Press ?, Esc, or q to return.")
		return baseStyle.Width(model.width).Height(model.height).Padding(0, 1).Render(content)
	}
	left := fullHelpGroup(navigationHelp) + "\n\n" + fullHelpGroup(actionHelp)
	content := logoStyle.Render(" RSSCLI / FIELD GUIDE ") + "\n\n" +
		lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", 5), mutedStyle.Render(right)) +
		"\n\n" + accentStyle.Render("Press ?, Esc, or q to return.")
	if lipgloss.Height(content)+2 > model.height {
		content = logoStyle.Render(" RSSCLI / FIELD GUIDE ") + "\n\n" + compactHelp(max(20, model.width-4)) +
			"\n" + accentStyle.Render("Press ?, Esc, or q to return.")
		return baseStyle.Width(model.width).Height(model.height).Padding(0, 1).Render(content)
	}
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
