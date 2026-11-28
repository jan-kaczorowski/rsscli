package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

type viewOption struct {
	view        store.View
	description string
	builtin     bool
}

func builtinViews() []viewOption {
	return []viewOption{
		{view: store.View{ID: "all", Name: "All stories"}, description: "Every loaded story", builtin: true},
		{view: store.View{ID: "unread", Name: "Unread"}, description: "Your remaining reading queue", builtin: true},
		{view: store.View{ID: "reading-list", Name: "Reading list"}, description: "Bookmarked stories preserved beyond feed rollover", builtin: true},
		{view: store.View{ID: "today", Name: "Today"}, description: "Stories published today", builtin: true},
		{view: store.View{ID: "china-asia", Name: "China & Southeast Asia"}, description: "China, Hong Kong, and Singapore perspectives", builtin: true},
		{view: store.View{ID: "business", Name: "Business & Economics"}, description: "Business channels and economic reporting", builtin: true},
	}
}

func (model Model) openViews() (tea.Model, tea.Cmd) {
	model.viewActive = true
	model.viewSaving = false
	model.viewDraftSource = ""
	if model.sourceCursor > 0 {
		model.viewDraftSource = model.sources[model.sourceCursor-1].ID
	}
	model.viewDraftQuery = model.query
	model.viewInput.Prompt = "> "
	model.viewInput.Placeholder = "Find a view…"
	model.viewInput.SetValue("")
	model.viewCursor, model.viewOffset = 0, 0
	model.customViews, model.viewMessage = model.loadCustomViews()
	model.filterViews()
	return model, model.viewInput.Focus()
}

func (model Model) loadCustomViews() ([]store.View, string) {
	views, err := model.store.LoadViews()
	if err != nil {
		return nil, "Saved views unavailable: " + err.Error()
	}
	return views, ""
}

func (model Model) allViewOptions() []viewOption {
	options := builtinViews()
	for _, view := range model.customViews {
		description := "All sources"
		if view.SourceID != "" {
			source := model.sourceByID(view.SourceID)
			description = source.Name + " / " + source.Channel
		}
		if view.Query != "" {
			description += " · / " + view.Query
		}
		options = append(options, viewOption{view: view, description: description})
	}
	return options
}

func (model *Model) filterViews() {
	selectedID := ""
	if model.viewCursor >= 0 && model.viewCursor < len(model.viewOptions) {
		selectedID = model.viewOptions[model.viewCursor].view.ID
	}
	query := normalizeSearch(model.viewInput.Value())
	model.viewOptions = model.viewOptions[:0]
	for _, option := range model.allViewOptions() {
		haystack := normalizeSearch(option.view.Name + " " + option.description)
		matched := true
		for _, term := range strings.Fields(query) {
			if !strings.Contains(haystack, term) {
				matched = false
				break
			}
		}
		if matched {
			model.viewOptions = append(model.viewOptions, option)
		}
	}
	model.viewCursor = 0
	for index, option := range model.viewOptions {
		if option.view.ID == selectedID {
			model.viewCursor = index
			break
		}
	}
	model.ensureViewVisible()
}

func (model Model) currentViewName() string {
	for _, option := range model.allViewOptions() {
		if option.view.ID == model.activeViewID {
			return option.view.Name
		}
	}
	return model.activeViewID
}

func (model Model) matchesActiveView(item feed.Item, source feed.Source) bool {
	switch model.activeViewID {
	case "", "all":
		return true
	case "unread":
		return !model.read[item.ID]
	case "today":
		now := time.Now()
		return !item.Published.IsZero() && sameLocalDay(item.Published, now)
	case "china-asia":
		region := normalizeSearch(source.Region)
		return strings.Contains(region, "china") || region == "hong kong" || region == "singapore"
	case "business":
		text := normalizeSearch(source.Channel + " " + source.Name + " " + source.Delivery)
		return strings.Contains(text, "business") || strings.Contains(text, "econom")
	default:
		return true
	}
}

func sameLocalDay(first, second time.Time) bool {
	firstLocal, secondLocal := first.Local(), second.Local()
	return firstLocal.Year() == secondLocal.Year() && firstLocal.YearDay() == secondLocal.YearDay()
}

func (model Model) applyView(option viewOption) (tea.Model, tea.Cmd) {
	model.activeViewID = option.view.ID
	model.viewActive = false
	model.viewSaving = false
	model.viewInput.Blur()
	model.sourceCursor = 0
	model.query = ""
	model.search.SetValue("")
	if !option.builtin {
		model.query = option.view.Query
		model.search.SetValue(option.view.Query)
		if option.view.SourceID != "" {
			for index, source := range model.sources {
				if source.ID == option.view.SourceID {
					model.sourceCursor = index + 1
					break
				}
			}
		}
	}
	model.returnToGlobal = false
	model.focus = articlesPane
	model.status = "View: " + option.view.Name
	model.rebuildItems(false)
	return model, nil
}

func (model Model) saveCurrentView() (tea.Model, tea.Cmd) {
	name := strings.TrimSpace(model.viewInput.Value())
	if name == "" {
		model.viewMessage = "Give this view a name."
		return model, nil
	}
	view := store.View{ID: uniqueSourceID("", name, nil), Name: name, SourceID: model.viewDraftSource, Query: model.viewDraftQuery}
	if err := model.store.SaveView(view); err != nil {
		model.viewMessage = "Could not save view: " + err.Error()
		return model, nil
	}
	for index, existing := range model.customViews {
		if existing.ID == view.ID {
			model.customViews[index] = view
			return model.applyView(viewOption{view: view, description: "Saved view"})
		}
	}
	model.customViews = append(model.customViews, view)
	return model.applyView(viewOption{view: view, description: "Saved view"})
}

func (model Model) handleViewKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.viewSaving {
		switch message.String() {
		case "esc":
			model.viewSaving = false
			model.viewInput.Prompt = "> "
			model.viewInput.SetValue("")
			model.filterViews()
			return model, nil
		case "enter":
			return model.saveCurrentView()
		default:
			var command tea.Cmd
			model.viewInput, command = model.viewInput.Update(message)
			return model, command
		}
	}
	switch message.String() {
	case "esc":
		model.viewActive = false
		model.viewInput.Blur()
		return model, nil
	case "enter":
		if model.viewCursor >= 0 && model.viewCursor < len(model.viewOptions) {
			return model.applyView(model.viewOptions[model.viewCursor])
		}
		return model, nil
	case "up", "ctrl+p", "ctrl+k":
		model.viewCursor = max(0, model.viewCursor-1)
		model.ensureViewVisible()
		return model, nil
	case "down", "ctrl+n", "ctrl+j":
		model.viewCursor = min(max(0, len(model.viewOptions)-1), model.viewCursor+1)
		model.ensureViewVisible()
		return model, nil
	case "ctrl+s":
		model.viewSaving = true
		model.viewMessage = "Save the source and filter that were active before opening this view."
		model.viewInput.Prompt = "Save as: "
		model.viewInput.Placeholder = "View name"
		name := model.viewDraftQuery
		if model.viewDraftSource != "" {
			source := model.sourceByID(model.viewDraftSource)
			name = strings.TrimSpace(source.Name + " " + model.viewDraftQuery)
		}
		if name == "" {
			name = "My view"
		}
		model.viewInput.SetValue(name)
		model.viewInput.CursorEnd()
		return model, model.viewInput.Focus()
	case "ctrl+d":
		if model.viewCursor >= 0 && model.viewCursor < len(model.viewOptions) && !model.viewOptions[model.viewCursor].builtin {
			option := model.viewOptions[model.viewCursor]
			if err := model.store.DeleteView(option.view.ID); err != nil {
				model.viewMessage = "Could not delete view: " + err.Error()
				return model, nil
			}
			for index, view := range model.customViews {
				if view.ID == option.view.ID {
					model.customViews = append(model.customViews[:index], model.customViews[index+1:]...)
					break
				}
			}
			if model.activeViewID == option.view.ID {
				model.activeViewID = "all"
				model.rebuildItems(true)
			}
			model.viewMessage = "Deleted " + option.view.Name
			model.filterViews()
		}
		return model, nil
	}
	var command tea.Cmd
	model.viewInput, command = model.viewInput.Update(message)
	model.filterViews()
	return model, command
}

func (model Model) viewVisible() int {
	height := min(24, max(10, model.height-6))
	return max(1, (height-7)/2)
}

func (model *Model) ensureViewVisible() {
	visible := model.viewVisible()
	if model.viewCursor < model.viewOffset {
		model.viewOffset = model.viewCursor
	}
	if model.viewCursor >= model.viewOffset+visible {
		model.viewOffset = model.viewCursor - visible + 1
	}
	model.viewOffset = max(0, min(model.viewOffset, max(0, len(model.viewOptions)-visible)))
}

func (model Model) viewSelectorView() string {
	width := min(82, max(38, model.width-10))
	height := min(24, max(10, model.height-6))
	contentWidth := max(20, width-4)
	input := model.viewInput
	input.Width = contentWidth - lipgloss.Width(input.Prompt) - 1
	lines := []string{
		titleStyle.Render("SAVED VIEWS") + mutedStyle.Render(fmt.Sprintf("  %d available", len(model.viewOptions))),
		input.View(),
		mutedStyle.Render(strings.Repeat(model.symbols.horizontal, contentWidth)),
	}
	start := min(model.viewOffset, len(model.viewOptions))
	end := min(len(model.viewOptions), start+model.viewVisible())
	for row := start; row < end; row++ {
		option := model.viewOptions[row]
		name := option.view.Name
		if option.view.ID == model.activeViewID {
			name = model.symbols.ok + " " + name
		}
		title := truncate(name, contentWidth-2)
		meta := truncate(option.description, contentWidth-2)
		rowText := titleStyle.Render(title) + "\n" + mutedStyle.Render(meta)
		if row == model.viewCursor {
			rowText = selectedStyle.Width(contentWidth).Render(model.symbols.selected + " " + title + "\n  " + meta)
		}
		lines = append(lines, rowText)
	}
	if model.viewMessage != "" {
		lines = append(lines, "", amberStyle.Render(joinLines(wrap(model.viewMessage, contentWidth))))
	}
	lines = append(lines, "", mutedStyle.Render("enter apply · ctrl-s save current · ctrl-d delete custom · esc close"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}
