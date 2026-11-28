package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		model.width, model.height = message.Width, message.Height
		model.ready = true
		model.resizeReader()
		model.ensureSourceVisible()
		model.ensureArticleVisible()
		model.updateSelected()
		return model, nil
	case localMsg:
		model.read = message.read
		model.remote = message.articles
		model.bookmarks = message.bookmarks
		model.firstLaunch = len(message.entries) == 0
		for id, entry := range message.entries {
			if current, exists := model.results[id]; exists && !current.FromCache && (current.Err == nil || len(current.Items) > 0) {
				continue
			}
			source := model.sourceByID(id)
			model.results[id] = feed.Result{Source: source, Items: entry.Items, UsedURL: entry.UsedURL, FetchedAt: entry.FetchedAt, ETag: entry.ETag, LastModified: entry.LastModified, FromCache: true}
		}
		model.rebuildItems(false)
		if model.globalActive {
			model.filterGlobal()
		}
		if message.err != nil {
			model.status = "Local data needs repair · run rsscli doctor · " + message.err.Error()
		} else if model.offline {
			model.status = ""
		} else {
			model.status = "Cached stories ready; live feeds are refreshing."
		}
		return model, nil
	case storageMsg:
		if message.err != nil {
			model.status = "Cache save failed · run rsscli doctor · " + message.err.Error()
		}
		return model, nil
	case fetchBatchMsg:
		commands := []tea.Cmd{}
		for _, message := range message.messages {
			updated, command := model.applyFetch(message)
			model = updated.(Model)
			if command != nil {
				commands = append(commands, command)
			}
		}
		return model, tea.Batch(commands...)
	case fetchMsg:
		return model.applyFetch(message)
	case sourcesEditedMsg:
		if message.err != nil {
			model.status = "Sources were not reloaded: " + message.err.Error()
			return model, nil
		}
		previousSources := model.sources
		activeSource := ""
		if model.sourceCursor > 0 && model.sourceCursor <= len(previousSources) {
			activeSource = previousSources[model.sourceCursor-1].ID
		}
		model.sources = message.sources
		model.sourceCursor = 0
		for index, source := range model.sources {
			if source.ID == activeSource {
				model.sourceCursor = index + 1
				break
			}
		}
		model.ensureSourceVisible()
		model.rebuildItems(true)
		return model, model.refreshChangedSources(previousSources)
	case remoteMsg:
		delete(model.remoteLoading, message.id)
		if message.err != nil {
			model.remoteErrors[message.id] = message.err.Error()
			model.status = "Publisher fetch failed · M retries · o opens link"
			return model, nil
		}
		delete(model.remoteErrors, message.id)
		model.remote[message.id] = message.article
		model.status = fmt.Sprintf("Publisher text downloaded · %d words · %s", len(strings.Fields(message.article.Text)), message.article.Duration.Round(time.Millisecond))
		if item, ok := model.currentItem(); ok && item.ID == message.id {
			model.showSummary = false
			model.updateSelected()
		}
		return model, model.saveRemote(message.id, message.article)
	case spinner.TickMsg:
		if model.still {
			return model, nil
		}
		if len(model.loading) > 0 || len(model.remoteLoading) > 0 {
			var command tea.Cmd
			model.spinner, command = model.spinner.Update(message)
			return model, command
		}
		return model, nil
	case copyMsg:
		if message.err != nil {
			model.status = "Could not copy URL: " + message.err.Error()
		} else {
			model.status = "Copied original URL; read state unchanged."
		}
		return model, nil
	case openMsg:
		if message.err != nil {
			model.status = "Could not open browser: " + message.err.Error()
		} else {
			model.setRead(message.id, true)
			model.status = "Opened the original article in your browser."
		}
		return model, nil
	case tea.KeyMsg:
		return model.handleKey(message)
	}
	return model, nil
}

func (model Model) applyFetch(message fetchMsg) (tea.Model, tea.Cmd) {
	if message.generation != model.fetchGeneration[message.result.Source.ID] {
		return model, nil
	}
	delete(model.loading, message.result.Source.ID)
	result := message.result
	if result.Err != nil {
		if previous, ok := model.results[result.Source.ID]; ok && len(previous.Items) > 0 {
			result.Items = previous.Items
			result.UsedURL = previous.UsedURL
			result.FetchedAt = previous.FetchedAt
			result.ETag = previous.ETag
			result.LastModified = previous.LastModified
			result.FromCache = previous.FromCache
		}
		model.status = result.Source.Name + ": " + result.Err.Error()
	} else {
		model.status = fmt.Sprintf("%s updated · %d stories · %s", result.Source.Name, len(result.Items), result.Duration.Round(time.Millisecond))
	}
	model.results[result.Source.ID] = result
	model.rebuildItems(true)
	if model.globalActive {
		model.filterGlobal()
	}
	if len(model.loading) == 0 && result.Err == nil {
		if model.failedCount() == 0 {
			model.status = ""
		} else {
			model.status = fmt.Sprintf("%d feeds unavailable; cached stories remain.", model.failedCount())
		}
	}
	if result.Err == nil {
		return model, model.saveFeed(result)
	}
	return model, nil
}

func (model Model) handleKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	if message.Type == tea.KeyCtrlC {
		return model, tea.Quit
	}
	if model.commandActive {
		return model.handleCommandKey(message)
	}
	if model.viewActive {
		return model.handleViewKey(message)
	}
	if model.compareActive {
		return model.handleComparisonKey(message)
	}
	if model.managerActive {
		return model.handleManagerKey(message)
	}
	if model.globalActive {
		return model.handleGlobalKey(message)
	}
	if model.sourceActive {
		return model.handleSourceJumpKey(message)
	}
	if model.searching {
		switch message.String() {
		case "esc":
			model.searching = false
			model.search.Blur()
			model.search.SetValue("")
			model.query = ""
			model.rebuildItems(false)
			return model, nil
		case "enter":
			model.searching = false
			model.search.Blur()
			return model, nil
		}
		var command tea.Cmd
		model.search, command = model.search.Update(message)
		model.query = strings.TrimSpace(model.search.Value())
		model.rebuildItems(false)
		return model, command
	}
	if model.help {
		if message.String() == "?" || message.String() == "esc" || message.String() == "q" {
			model.help = false
		}
		return model, nil
	}
	if message.String() == "esc" {
		if model.returnToGlobal && model.focus == readerPane {
			model.returnToGlobal = false
			model.globalActive = true
			model.globalInput.CursorEnd()
			return model, model.globalInput.Focus()
		}
		if model.query != "" {
			model.query = ""
			model.search.SetValue("")
			model.rebuildItems(true)
			return model, nil
		}
		if model.focus == readerPane {
			model.focus = articlesPane
			model.resizeReader()
			model.updateSelected()
		}
		return model, nil
	}
	if message.String() == "q" {
		return model, tea.Quit
	}
	if message.String() == "?" {
		model.help = true
		return model, nil
	}
	if message.String() == "b" {
		if item, ok := model.currentItem(); ok {
			model.toggleBookmark(item)
		}
		return model, nil
	}
	if message.String() == "B" {
		return model.openReadingList()
	}
	if message.String() == "v" {
		return model.openViews()
	}
	if message.String() == "p" {
		if item, ok := model.currentItem(); ok {
			model.toggleComparison(item)
		}
		return model, nil
	}
	if message.String() == "c" {
		return model.openComparison(false)
	}
	if message.String() == ":" {
		return model.openCommands()
	}
	if message.String() == "/" {
		model.globalActive = true
		model.globalInput.Placeholder = "Search every source, title, summary, and author…"
		if len(model.searchHistory) > 0 {
			model.globalInput.Placeholder = "Recent: " + strings.Join(model.searchHistory, " · ") + " (ctrl-r cycles)"
		}
		model.searchHistoryCursor = -1
		model.globalInput.CursorEnd()
		model.filterGlobal()
		return model, model.globalInput.Focus()
	}
	if message.String() == "s" {
		model.sourceActive = true
		model.sourceInput.SetValue("")
		model.sourceCursorPick, model.sourcePickOffset = 0, 0
		model.filterSources()
		return model, model.sourceInput.Focus()
	}
	if message.String() == "f" {
		model.searching = true
		model.focus = articlesPane
		model.search.SetValue(model.query)
		model.search.CursorEnd()
		return model, model.search.Focus()
	}
	if message.String() == "tab" {
		return model.cycleSource(1)
	}
	if message.String() == "shift+tab" {
		return model.cycleSource(-1)
	}
	if message.String() == "1" || message.String() == "2" || message.String() == "3" {
		model.focus = int(message.String()[0] - '1')
		model.resizeReader()
		model.updateSelected()
		return model, nil
	}
	if message.String() == "h" || message.Type == tea.KeyLeft {
		model.focus = max(0, model.focus-1)
		model.resizeReader()
		model.updateSelected()
		return model, nil
	}
	if message.String() == "l" || message.Type == tea.KeyRight {
		model.focus = min(2, model.focus+1)
		model.resizeReader()
		model.updateSelected()
		return model, nil
	}
	if message.String() == "e" {
		return model.openSourceManager()
	}
	if message.String() == "E" {
		model.status = "Editing source JSON… save and exit the editor to reload."
		return model, editSourceCatalog()
	}
	if message.String() == "a" {
		model.sourceCursor = 0
		model.returnToGlobal = false
		model.activeViewID = "all"
		model.query = ""
		model.search.SetValue("")
		model.sourceOffset = 0
		model.status = ""
		model.rebuildItems(false)
		model.focus = articlesPane
		return model, nil
	}
	if message.String() == "r" {
		if model.offline {
			model.status = "Offline mode · no network refresh requested"
			return model, nil
		}
		index := -1
		if model.sourceCursor > 0 {
			index = model.sourceCursor - 1
		}
		model.status = "Refreshing…"
		return model, tea.Batch(model.fetchCommands(index)...)
	}
	if message.String() == "y" {
		if item, ok := model.currentItem(); ok {
			command := model.copyOriginal(item)
			if command == nil {
				model.status = "This story has no article link."
			}
			return model, command
		}
		return model, nil
	}
	if message.String() == "o" {
		if item, ok := model.currentItem(); ok && item.Link != "" {
			link := item.Link
			if full, cached := model.remote[item.ID]; cached && full.URL != "" {
				link = full.URL
			}
			return model, openBrowser(link, item.ID)
		}
		model.status = "This story has no article link."
		return model, nil
	}
	if message.String() == "M" {
		if model.offline {
			model.status = "Offline mode · publisher downloads are disabled"
			return model, nil
		}
		if item, ok := model.currentItem(); ok && item.Link != "" {
			if _, cached := model.remote[item.ID]; cached {
				model.status = "Full article already cached."
				return model, nil
			}
			if model.remoteLoading[item.ID] {
				model.status = "Full article is already loading…"
				return model, nil
			}
			model.remoteLoading[item.ID] = true
			delete(model.remoteErrors, item.ID)
			model.status = "Fetching publisher text… feed content remains available"
			model.updateSelected()
			if model.still {
				return model, model.fetchRemote(item)
			}
			return model, tea.Batch(model.fetchRemote(item), model.spinner.Tick)
		}
		model.status = "This story has no article link."
		return model, nil
	}
	if message.String() == "m" {
		if item, ok := model.currentItem(); ok {
			if _, cached := model.remote[item.ID]; !cached {
				model.status = "No downloaded article yet. Press M to fetch it."
				return model, nil
			}
			model.showSummary = !model.showSummary
			model.updateSelected()
			model.reader.GotoTop()
			model.status = ""
			return model, nil
		}
		return model, nil
	}
	if message.String() == "u" {
		if item, ok := model.currentItem(); ok {
			model.status = ""
			return model, model.markCurrent(!model.read[item.ID])
		}
		return model, nil
	}
	if message.String() == "i" {
		model.sourceInfo = !model.sourceInfo
		return model, nil
	}
	if message.String() == "[" || message.String() == "]" {
		delta := -1
		if message.String() == "]" {
			delta = 1
		}
		return model.moveArticle(delta)
	}
	if message.String() == "enter" {
		if model.focus == sourcesPane {
			model.focus = articlesPane
			return model, nil
		}
		if model.focus == articlesPane {
			model.focus = readerPane
			model.resizeReader()
			model.updateSelected()
			return model, model.markCurrent(true)
		}
		return model, nil
	}
	if message.String() == "g" {
		switch model.focus {
		case sourcesPane:
			model.sourceCursor = 0
			model.sourceOffset = 0
			model.rebuildItems(false)
		case articlesPane:
			return model.setArticle(0)
		case readerPane:
			model.reader.GotoTop()
		}
		return model, nil
	}
	if message.String() == "G" {
		switch model.focus {
		case sourcesPane:
			model.sourceCursor = len(model.sources)
			model.ensureSourceVisible()
			model.rebuildItems(false)
		case articlesPane:
			return model.setArticle(len(model.items) - 1)
		case readerPane:
			model.reader.GotoBottom()
		}
		return model, nil
	}
	if message.String() == "j" || message.Type == tea.KeyDown {
		return model.move(1)
	}
	if message.String() == "k" || message.Type == tea.KeyUp {
		return model.move(-1)
	}
	if key.Matches(message, key.NewBinding(key.WithKeys("pgdown", "ctrl+f"))) && model.focus == readerPane {
		model.reader.HalfViewDown()
		return model, nil
	}
	if key.Matches(message, key.NewBinding(key.WithKeys("pgup", "ctrl+b"))) && model.focus == readerPane {
		model.reader.HalfViewUp()
		return model, nil
	}
	return model, nil
}

func (model Model) cycleSource(delta int) (tea.Model, tea.Cmd) {
	count := len(model.sources) + 1
	model.sourceCursor = (model.sourceCursor + delta + count) % count
	model.returnToGlobal = false
	model.activeViewID = "all"
	model.query = ""
	model.search.SetValue("")
	model.ensureSourceVisible()
	model.rebuildItems(false)
	model.focus = articlesPane
	model.status = ""
	return model, nil
}

func (model Model) move(delta int) (tea.Model, tea.Cmd) {
	switch model.focus {
	case sourcesPane:
		model.sourceCursor = max(0, min(len(model.sources), model.sourceCursor+delta))
		model.returnToGlobal = false
		model.activeViewID = "all"
		model.query = ""
		model.search.SetValue("")
		model.ensureSourceVisible()
		model.status = ""
		model.rebuildItems(false)
		return model, nil
	case articlesPane:
		return model.moveArticle(delta)
	case readerPane:
		if delta > 0 {
			model.reader.LineDown(1)
		} else {
			model.reader.LineUp(1)
		}
	}
	return model, nil
}

func (model Model) moveArticle(delta int) (tea.Model, tea.Cmd) {
	updated, _ := model.setArticle(model.articleCursor + delta)
	next := updated.(Model)
	if next.focus == readerPane {
		return next, next.markCurrent(true)
	}
	return next, nil
}

func (model Model) setArticle(index int) (tea.Model, tea.Cmd) {
	if len(model.items) == 0 {
		return model, nil
	}
	model.articleCursor = max(0, min(len(model.items)-1, index))
	model.status = ""
	model.ensureArticleVisible()
	model.updateSelected()
	return model, nil
}

func (model *Model) resizeReader() {
	if model.width < 68 && model.focus == readerPane {
		model.reader.Width = max(20, model.width-4)
		model.reader.Height = max(5, model.height-model.headerLines()-lipgloss.Height(model.statusView())-1)
		return
	}
	height := max(5, model.height-model.storyRows()-model.headerLines()-lipgloss.Height(model.statusView())-3)
	width := max(20, model.width-4)
	if model.width >= 92 && height >= 18 {
		width = max(30, model.width*2/3-4)
	}
	model.reader.Width = width
	model.reader.Height = height
}

func (model *Model) ensureSourceVisible() {
	model.sourceOffset = max(0, min(model.sourceOffset, model.sourceCursor))
	for !model.tabVisible(model.sourceCursor, model.sourceOffset) {
		model.sourceOffset++
	}
}

func (model *Model) ensureArticleVisible() {
	visible := model.storyRows()
	if model.articleCursor < model.articleOffset {
		model.articleOffset = model.articleCursor
	}
	if model.articleCursor >= model.articleOffset+visible {
		model.articleOffset = model.articleCursor - visible + 1
	}
}
