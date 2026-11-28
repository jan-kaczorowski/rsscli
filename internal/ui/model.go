package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/article"
	"rsscli/internal/feed"
	"rsscli/internal/store"
)

const (
	sourcesPane = iota
	articlesPane
	readerPane
)

type Model struct {
	version       string
	offline       bool
	client        *feed.Client
	articleClient *article.Client
	store         *store.Store
	sources       []feed.Source

	results         map[string]feed.Result
	loading         map[string]bool
	fetchGeneration map[string]uint64
	remote          map[string]article.Article
	remoteLoading   map[string]bool
	remoteErrors    map[string]string
	read            map[string]bool
	items           []feed.Item

	focus         int
	sourceCursor  int
	sourceOffset  int
	articleCursor int
	articleOffset int
	selectedID    string

	reader               viewport.Model
	search               textinput.Model
	globalInput          textinput.Model
	sourceInput          textinput.Model
	spinner              spinner.Model
	searching            bool
	globalActive         bool
	sourceActive         bool
	sourceItems          []int
	sourceCursorPick     int
	sourcePickOffset     int
	globalItems          []feed.Item
	globalTotal          int
	globalCursor         int
	globalOffset         int
	searchHistory        []string
	searchHistoryCursor  int
	returnToGlobal       bool
	compareItems         []feed.Item
	compareActive        bool
	compareCursor        int
	compareScroll        int
	compareReturnGlobal  bool
	compareReturnFocus   int
	viewActive           bool
	viewSaving           bool
	viewInput            textinput.Model
	viewOptions          []viewOption
	viewCursor           int
	viewOffset           int
	customViews          []store.View
	bookmarks            []store.Bookmark
	activeViewID         string
	viewDraftSource      string
	viewDraftQuery       string
	viewMessage          string
	commandActive        bool
	commandInput         textinput.Model
	commandOptions       []commandOption
	commandCursor        int
	commandOffset        int
	query                string
	showSummary          bool
	sourceInfo           bool
	managerActive        bool
	managerEditing       bool
	managerSources       []feed.Source
	managerCursor        int
	managerOffset        int
	managerInputs        []textinput.Model
	managerField         int
	managerEditIndex     int
	managerMessage       string
	managerConfirmDelete bool
	managerAdvanced      bool
	managerDirty         bool
	managerOriginal      []feed.Source
	help                 bool
	ready                bool
	width                int
	height               int
	status               string
	firstLaunch          bool
	symbols              symbolSet
	still                bool
}

type localMsg struct {
	entries   map[string]store.Entry
	read      map[string]bool
	articles  map[string]article.Article
	bookmarks []store.Bookmark
	err       error
}

type storageMsg struct{ err error }

type fetchMsg struct {
	result     feed.Result
	generation uint64
}
type fetchBatchMsg struct{ messages []fetchMsg }
type remoteMsg struct {
	id      string
	article article.Article
	err     error
}
type openMsg struct {
	id  string
	err error
}

func New(version string, storage *store.Store, sources []feed.Source, offline bool) Model {
	input := textinput.New()
	input.Placeholder = "Filter the current source…"
	input.Prompt = "/ "
	input.CharLimit = 120
	input.TextStyle = titleStyle
	globalInput := textinput.New()
	globalInput.Placeholder = "Search every source, title, summary, and author…"
	globalInput.Prompt = "> "
	globalInput.CharLimit = 120
	globalInput.TextStyle = titleStyle
	sourceInput := textinput.New()
	sourceInput.Placeholder = "Jump to a source by name, topic, or region…"
	sourceInput.Prompt = "> "
	sourceInput.CharLimit = 100
	sourceInput.TextStyle = titleStyle
	viewInput := textinput.New()
	viewInput.Placeholder = "Find a view…"
	viewInput.Prompt = "> "
	viewInput.CharLimit = 100
	viewInput.TextStyle = titleStyle
	commandInput := textinput.New()
	commandInput.Placeholder = "Search actions by name or shortcut…"
	commandInput.Prompt = ": "
	commandInput.CharLimit = 120
	commandInput.TextStyle = titleStyle
	reader := viewport.New(60, 20)
	reader.YPosition = 0
	spin := spinner.New()
	spin.Spinner = spinner.Dot
	spin.Style = accentStyle
	ascii := os.Getenv("RSSCLI_ASCII") == "1" || os.Getenv("TERM") == "dumb"
	if ascii {
		spin.Spinner = spinner.Line
	}
	return Model{
		version: version, offline: offline, client: feed.NewClient(), articleClient: article.NewClient(), store: storage, sources: sources,
		results: make(map[string]feed.Result), loading: make(map[string]bool), fetchGeneration: make(map[string]uint64), remote: make(map[string]article.Article),
		remoteLoading: make(map[string]bool), remoteErrors: make(map[string]string), read: make(map[string]bool),
		focus: articlesPane, reader: reader, search: input, globalInput: globalInput, sourceInput: sourceInput, viewInput: viewInput, commandInput: commandInput, activeViewID: "all", spinner: spin,
		status: "Loading cached stories and refreshing feeds…", firstLaunch: true,
		symbols: newSymbolSet(ascii), still: os.Getenv("RSSCLI_NO_MOTION") == "1",
	}
}

func Run(version string, offline bool) error {
	configureAccessibility()
	storage, err := store.New()
	if err != nil {
		return fmt.Errorf("initialize local storage: %w", err)
	}
	sources, err := feed.LoadCatalog()
	if err != nil {
		return fmt.Errorf("load sources: %w", err)
	}
	program := tea.NewProgram(New(version, storage, sources, offline), tea.WithAltScreen())
	_, err = program.Run()
	return err
}

func (model Model) Init() tea.Cmd {
	if model.offline {
		return model.loadLocal
	}
	commands := []tea.Cmd{model.loadLocal}
	if !model.still {
		commands = append(commands, model.spinner.Tick)
	}
	commands = append(commands, model.fetchCommands(-1)...)
	return tea.Batch(commands...)
}

func (model Model) loadLocal() tea.Msg {
	entries, feedErr := model.store.LoadFeeds()
	read, readErr := model.store.LoadRead()
	articles, articleErr := model.store.LoadArticles()
	bookmarks, bookmarkErr := model.store.LoadBookmarks()
	return localMsg{entries: entries, read: read, articles: articles, bookmarks: bookmarks, err: errors.Join(feedErr, readErr, articleErr, bookmarkErr)}
}

func (model *Model) fetchCommands(sourceIndex int) []tea.Cmd {
	jobs := []fetchMsg{}
	for index, source := range model.sources {
		if sourceIndex >= 0 && sourceIndex != index {
			continue
		}
		model.loading[source.ID] = true
		model.fetchGeneration[source.ID]++
		jobs = append(jobs, fetchMsg{result: feed.Result{Source: source}, generation: model.fetchGeneration[source.ID]})
	}
	if len(jobs) == 0 {
		return nil
	}
	workerCount := min(4, len(jobs))
	commands := make([]tea.Cmd, 0, workerCount)
	for worker := 0; worker < workerCount; worker++ {
		workerJobs := []fetchMsg{}
		for index := worker; index < len(jobs); index += workerCount {
			workerJobs = append(workerJobs, jobs[index])
		}
		commands = append(commands, func() tea.Msg {
			messages := make([]fetchMsg, 0, len(workerJobs))
			for _, job := range workerJobs {
				source := job.result.Source
				messages = append(messages, fetchMsg{
					result: model.client.Fetch(source, model.results[source.ID]), generation: job.generation,
				})
			}
			return fetchBatchMsg{messages: messages}
		})
	}
	return commands
}

func (model Model) progress() string {
	if model.still {
		return model.symbols.unread
	}
	return model.spinner.View()
}

func (model Model) saveFeed(result feed.Result) tea.Cmd {
	return func() tea.Msg {
		return storageMsg{err: model.store.SaveFeed(result)}
	}
}

func (model Model) fetchRemote(item feed.Item) tea.Cmd {
	return func() tea.Msg {
		full, err := model.articleClient.Fetch(item.Link)
		return remoteMsg{id: item.ID, article: full, err: err}
	}
}

func (model Model) saveRemote(id string, full article.Article) tea.Cmd {
	return func() tea.Msg {
		return storageMsg{err: model.store.SaveArticle(id, full)}
	}
}

func openBrowser(url, itemID string) tea.Cmd {
	return func() tea.Msg {
		var command *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			command = exec.Command("open", url)
		case "windows":
			command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		default:
			command = exec.Command("xdg-open", url)
		}
		return openMsg{id: itemID, err: command.Run()}
	}
}

func (model *Model) rebuildItems(keepSelection bool) {
	previousID := model.selectedID
	model.items = model.items[:0]
	if model.activeViewID == "reading-list" {
		for _, bookmark := range model.bookmarks {
			item, source := bookmark.Item, bookmark.Source
			if model.query != "" && !matches(item, source, model.query) {
				continue
			}
			model.items = append(model.items, item)
		}
	} else {
		for _, source := range model.sources {
			result, exists := model.results[source.ID]
			if !exists || result.Err != nil && len(result.Items) == 0 {
				continue
			}
			if model.sourceCursor > 0 && model.sources[model.sourceCursor-1].ID != result.Source.ID {
				continue
			}
			for _, item := range result.Items {
				if model.query != "" && !matches(item, source, model.query) {
					continue
				}
				if !model.matchesActiveView(item, source) {
					continue
				}
				model.items = append(model.items, item)
			}
		}
	}
	feed.Sort(model.items)
	if !keepSelection {
		model.articleCursor = 0
		model.articleOffset = 0
		model.selectedID = ""
	} else if previousID != "" {
		for index, item := range model.items {
			if item.ID == previousID {
				model.articleCursor = index
				break
			}
		}
	}
	if model.articleCursor >= len(model.items) {
		model.articleCursor = max(0, len(model.items)-1)
	}
	model.ensureArticleVisible()
	model.updateSelected()
}

func matches(item feed.Item, source feed.Source, query string) bool {
	haystack := normalizeSearch(strings.Join([]string{item.Title, item.Summary, item.Author, source.Name, source.Channel}, " "))
	for _, word := range strings.Fields(normalizeSearch(query)) {
		if !strings.Contains(haystack, word) {
			return false
		}
	}
	return true
}

func (model *Model) updateSelected() {
	if len(model.items) == 0 {
		model.selectedID = ""
		model.reader.SetContent(model.welcomeText())
		return
	}
	item := model.items[model.articleCursor]
	changed := model.selectedID != item.ID
	model.selectedID = item.ID
	model.reader.SetContent(model.articleText(item))
	if changed {
		model.showSummary = false
		model.sourceInfo = false
		model.reader.GotoTop()
	}
}

func (model Model) sourceByID(id string) feed.Source {
	for _, source := range model.sources {
		if source.ID == id {
			return source
		}
	}
	for _, bookmark := range model.bookmarks {
		if bookmark.Item.SourceID == id {
			return bookmark.Source
		}
	}
	return feed.Source{ID: id, Name: id}
}

func (model Model) currentItem() (feed.Item, bool) {
	if model.articleCursor < 0 || model.articleCursor >= len(model.items) {
		return feed.Item{}, false
	}
	return model.items[model.articleCursor], true
}

func (model *Model) setRead(id string, read bool) {
	if read {
		model.read[id] = true
	} else {
		delete(model.read, id)
	}
	if err := model.store.SetRead(id, read); err != nil {
		model.status = "Could not save read state: " + err.Error()
	}
	if model.activeViewID == "unread" {
		model.rebuildItems(true)
	}
}

func (model *Model) markCurrent(read bool) tea.Cmd {
	if item, ok := model.currentItem(); ok {
		model.setRead(item.ID, read)
	}
	return nil
}

func relativeTime(value time.Time) string {
	if value.IsZero() {
		return "undated"
	}
	elapsed := time.Since(value)
	if elapsed < 0 {
		return value.Local().Format("02 Jan 15:04")
	}
	switch {
	case elapsed < time.Minute:
		return "now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	case elapsed < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(elapsed.Hours()/24))
	default:
		return value.Local().Format("02 Jan 2006")
	}
}
