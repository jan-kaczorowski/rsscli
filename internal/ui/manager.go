package ui

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rsscli/internal/feed"
)

var sourceFormFields = []struct {
	label       string
	placeholder string
	limit       int
}{
	{"ID", "auto-generated", 60},
	{"Name", "Publisher or source name", 100},
	{"Channel", "World, Business, Technology…", 100},
	{"Region", "Global, China, Europe…", 100},
	{"Feed URL", "https://feed.xml ; https://fallback.xml", 1200},
	{"Delivery", "Official RSS; summaries", 180},
	{"Source note", "Perspective, ownership, and reading context", 700},
}

func (model Model) openSourceManager() (tea.Model, tea.Cmd) {
	sources, err := feed.LoadAllSources()
	if err != nil {
		model.status = "Open source manager: " + err.Error()
		return model, nil
	}
	model.managerActive = true
	model.managerEditing = false
	model.managerSources = sources
	model.managerOriginal = append([]feed.Source(nil), sources...)
	model.managerCursor = 0
	model.managerOffset = 0
	model.managerDirty = false
	model.managerMessage = "Changes save immediately. Esc returns; only new or changed feeds refresh."
	return model, nil
}

func (model Model) handleManagerKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.managerEditing {
		return model.handleSourceFormKey(message)
	}
	if model.managerConfirmDelete {
		switch message.String() {
		case "y":
			if model.managerCursor >= 0 && model.managerCursor < len(model.managerSources) {
				candidate := append([]feed.Source(nil), model.managerSources[:model.managerCursor]...)
				candidate = append(candidate, model.managerSources[model.managerCursor+1:]...)
				if model.saveManagerSources(candidate) {
					model.managerCursor = max(0, min(model.managerCursor, len(candidate)-1))
					model.managerMessage = "Source deleted."
				}
			}
			model.managerConfirmDelete = false
			return model, nil
		case "n", "esc":
			model.managerConfirmDelete = false
			model.managerMessage = "Deletion cancelled."
			return model, nil
		}
		return model, nil
	}
	switch message.String() {
	case "E":
		model.managerActive = false
		return model, editSourceCatalog()
	case "esc":
		model.managerActive = false
		if !model.managerDirty {
			return model, nil
		}
		return model, model.refreshChangedSources(model.managerOriginal)
	case "up", "k":
		model.managerCursor = max(0, model.managerCursor-1)
		model.ensureManagerVisible()
		return model, nil
	case "down", "j":
		model.managerCursor = min(max(0, len(model.managerSources)-1), model.managerCursor+1)
		model.ensureManagerVisible()
		return model, nil
	case "enter":
		if len(model.managerSources) > 0 {
			return model.startSourceForm(model.managerCursor)
		}
		return model, nil
	case "a":
		return model.startSourceForm(-1)
	case "d":
		if len(model.managerSources) > 0 {
			model.managerConfirmDelete = true
			model.managerMessage = "Delete " + model.managerSources[model.managerCursor].Name + "? y confirm · n cancel"
		}
		return model, nil
	case " ", "space":
		if len(model.managerSources) > 0 {
			candidate := append([]feed.Source(nil), model.managerSources...)
			candidate[model.managerCursor].Disabled = !candidate[model.managerCursor].Disabled
			if model.saveManagerSources(candidate) {
				model.managerMessage = "Source enabled/disabled."
			}
		}
		return model, nil
	case "J", "K":
		delta := -1
		if message.String() == "J" {
			delta = 1
		}
		target := model.managerCursor + delta
		if target >= 0 && target < len(model.managerSources) {
			candidate := append([]feed.Source(nil), model.managerSources...)
			candidate[model.managerCursor], candidate[target] = candidate[target], candidate[model.managerCursor]
			if model.saveManagerSources(candidate) {
				model.managerCursor = target
				model.ensureManagerVisible()
				model.managerMessage = "Source order updated."
			}
		}
		return model, nil
	}
	return model, nil
}

func (model Model) refreshChangedSources(previous []feed.Source) tea.Cmd {
	if model.offline {
		model.status = "Sources saved · offline mode retained cached content"
		return nil
	}
	old := make(map[string]feed.Source, len(previous))
	for _, source := range previous {
		old[source.ID] = source
	}
	commands := []tea.Cmd{}
	for index, source := range model.sources {
		previousSource, exists := old[source.ID]
		if !exists || previousSource.Disabled || !slices.Equal(previousSource.URLs, source.URLs) {
			commands = append(commands, model.fetchCommands(index)...)
		}
	}
	if len(commands) == 0 {
		model.status = "Sources saved; existing content retained."
		return nil
	}
	model.status = "Refreshing new or changed feeds…"
	commands = append([]tea.Cmd{model.loadLocal}, commands...)
	return tea.Batch(commands...)
}

func (model *Model) saveManagerSources(candidate []feed.Source) bool {
	if err := feed.SaveSources(candidate); err != nil {
		model.managerMessage = err.Error()
		return false
	}
	model.managerSources = candidate
	model.managerDirty = true
	model.applyManagerSources()
	return true
}

func (model *Model) applyManagerSources() {
	activeSource := ""
	if model.sourceCursor > 0 && model.sourceCursor <= len(model.sources) {
		activeSource = model.sources[model.sourceCursor-1].ID
	}
	enabled := make([]feed.Source, 0, len(model.managerSources))
	for _, source := range model.managerSources {
		if !source.Disabled {
			enabled = append(enabled, source)
		}
	}
	model.sources = enabled
	model.sourceCursor = 0
	if activeSource != "" {
		for index, source := range enabled {
			if source.ID == activeSource {
				model.sourceCursor = index + 1
				break
			}
		}
	}
	model.ensureSourceVisible()
	model.rebuildItems(true)
}

func (model Model) startSourceForm(index int) (tea.Model, tea.Cmd) {
	source := feed.Source{}
	if index >= 0 {
		source = model.managerSources[index]
	}
	values := []string{
		source.ID, source.Name, source.Channel, source.Region,
		strings.Join(source.URLs, " ; "), source.Delivery, source.Note,
	}
	model.managerInputs = make([]textinput.Model, len(sourceFormFields))
	for i, field := range sourceFormFields {
		input := textinput.New()
		input.Placeholder = field.placeholder
		input.CharLimit = field.limit
		input.TextStyle = titleStyle
		input.Prompt = ""
		input.SetValue(values[i])
		model.managerInputs[i] = input
	}
	model.managerEditing = true
	model.managerAdvanced = false
	model.managerEditIndex = index
	model.managerField = 0
	model.managerMessage = "Add a feed URL and name. F2 shows advanced fields; Ctrl-s saves."
	return model, model.focusManagerField(0)
}

func (model Model) managerFormIndices() []int {
	if model.managerAdvanced {
		return []int{4, 1, 0, 2, 3, 5, 6}
	}
	return []int{4, 1}
}

func (model Model) focusManagerField(position int) tea.Cmd {
	indices := model.managerFormIndices()
	for i := range model.managerInputs {
		model.managerInputs[i].Blur()
	}
	return model.managerInputs[indices[position]].Focus()
}

func (model Model) handleSourceFormKey(message tea.KeyMsg) (tea.Model, tea.Cmd) {
	indices := model.managerFormIndices()
	switch message.String() {
	case "esc":
		model.managerEditing = false
		for i := range model.managerInputs {
			model.managerInputs[i].Blur()
		}
		model.managerMessage = "Edit cancelled; previous changes remain saved."
		return model, nil
	case "f2":
		model.managerAdvanced = !model.managerAdvanced
		model.managerField = min(model.managerField, len(model.managerFormIndices())-1)
		if model.managerAdvanced {
			model.managerMessage = "Advanced: custom ID, channel, region, fallback URLs, delivery, and notes."
		} else {
			model.managerMessage = "Simple mode: feed URL and name. F2 shows advanced fields."
		}
		return model, model.focusManagerField(model.managerField)
	case "ctrl+s":
		return model.saveSourceForm()
	case "tab", "down":
		model.managerField = (model.managerField + 1) % len(indices)
		return model, model.focusManagerField(model.managerField)
	case "shift+tab", "up":
		model.managerField = (model.managerField + len(indices) - 1) % len(indices)
		return model, model.focusManagerField(model.managerField)
	case "enter":
		if model.managerField == len(indices)-1 {
			return model.saveSourceForm()
		}
		model.managerField++
		return model, model.focusManagerField(model.managerField)
	}
	var command tea.Cmd
	field := indices[model.managerField]
	model.managerInputs[field], command = model.managerInputs[field].Update(message)
	return model, command
}

func (model Model) saveSourceForm() (tea.Model, tea.Cmd) {
	values := make([]string, len(model.managerInputs))
	for i := range model.managerInputs {
		values[i] = strings.TrimSpace(model.managerInputs[i].Value())
	}
	if strings.ContainsAny(values[0], " \t") {
		model.managerMessage = "ID must not contain spaces; use lowercase words and dashes."
		return model, nil
	}
	source := feed.Source{
		ID: values[0], Name: values[1], Channel: values[2], Region: values[3],
		URLs:     strings.FieldsFunc(values[4], func(r rune) bool { return r == ';' || r == '\n' }),
		Delivery: values[5], Note: values[6],
	}
	for i := range source.URLs {
		source.URLs[i] = strings.TrimSpace(source.URLs[i])
	}
	candidate := append([]feed.Source(nil), model.managerSources...)
	target := len(candidate)
	if model.managerEditIndex >= 0 {
		source.Disabled = candidate[model.managerEditIndex].Disabled
		target = model.managerEditIndex
	} else {
		source.ID = uniqueSourceID(source.ID, source.Name, candidate)
	}
	if !model.saveManagerSources(candidateForSource(candidate, target, source, model.managerEditIndex)) {
		return model, nil
	}
	model.managerEditing = false
	model.managerCursor = target
	model.ensureManagerVisible()
	model.managerMessage = "Saved " + source.ID + "."
	for i := range model.managerInputs {
		model.managerInputs[i].Blur()
	}
	return model, nil
}

func candidateForSource(candidate []feed.Source, target int, source feed.Source, editIndex int) []feed.Source {
	if editIndex >= 0 {
		candidate[target] = source
		return candidate
	}
	return append(candidate, source)
}

func uniqueSourceID(id, name string, existing []feed.Source) string {
	if id != "" {
		return id
	}
	base := strings.ToLower(name)
	var slug strings.Builder
	for _, char := range base {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			slug.WriteRune(char)
		} else {
			slug.WriteByte('-')
		}
	}
	base = strings.Trim(slug.String(), "-")
	for strings.Contains(base, "--") {
		base = strings.ReplaceAll(base, "--", "-")
	}
	if base == "" {
		base = "source"
	}
	used := make(map[string]bool, len(existing))
	for _, source := range existing {
		used[source.ID] = true
	}
	if !used[base] {
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s-%d", base, suffix)
		if !used[candidate] {
			return candidate
		}
	}
}

func (model Model) managerVisible() int {
	return max(1, min(16, model.height-13))
}

func (model *Model) ensureManagerVisible() {
	visible := model.managerVisible()
	if model.managerCursor < model.managerOffset {
		model.managerOffset = model.managerCursor
	}
	if model.managerCursor >= model.managerOffset+visible {
		model.managerOffset = model.managerCursor - visible + 1
	}
	model.managerOffset = max(0, min(model.managerOffset, max(0, len(model.managerSources)-visible)))
}

func (model Model) managerView() string {
	if model.managerEditing {
		return model.sourceFormView()
	}
	width := min(112, max(44, model.width-8))
	height := min(32, max(14, model.height-4))
	contentWidth := max(30, width-4)
	lines := []string{
		titleStyle.Render("SOURCE MANAGER") + mutedStyle.Render(fmt.Sprintf("  %d enabled · %d total", len(model.sources), len(model.managerSources))),
		mutedStyle.Render("enter edit · a add · d delete · space enable/disable · J/K reorder · E JSON"), "",
		mutedStyle.Render(pad("STATE", 7) + pad("ID", 20) + pad("SOURCE", 22) + "CHANNEL"),
	}
	start := min(model.managerOffset, len(model.managerSources))
	end := min(len(model.managerSources), start+model.managerVisible())
	for index := start; index < end; index++ {
		source := model.managerSources[index]
		state := model.symbols.ok + " on"
		if source.Disabled {
			state = model.symbols.off + " off"
		}
		row := truncate(pad(state, 7)+pad(source.ID, 20)+pad(source.Name, 22)+source.Channel, contentWidth)
		if index == model.managerCursor {
			row = activeRowStyle.Width(contentWidth).Render(model.symbols.selected + truncate(pad(state, 6)+pad(source.ID, 20)+pad(source.Name, 22)+source.Channel, contentWidth-1))
		} else if source.Disabled {
			row = mutedStyle.Render(row)
		}
		lines = append(lines, row)
	}
	if len(model.managerSources) == 0 {
		lines = append(lines, "", mutedStyle.Render("No sources. Press a to add one."))
	}
	lines = append(lines, "", managerMessageStyle(model.managerMessage), mutedStyle.Render("Esc closes; only new or changed endpoints refresh."))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}

func (model Model) sourceFormView() string {
	width := min(100, max(44, model.width-8))
	height := min(24, max(16, model.height-4))
	contentWidth := max(30, width-4)
	title := "EDIT SOURCE"
	if model.managerEditIndex < 0 {
		title = "ADD SOURCE"
	}
	lines := []string{titleStyle.Render(title), ""}
	for position, index := range model.managerFormIndices() {
		field := sourceFormFields[index]
		input := model.managerInputs[index]
		input.Width = max(20, contentWidth-14)
		label := mutedStyle.Render(pad(field.label, 12))
		if position == model.managerField {
			label = accentStyle.Render(model.symbols.selected + " " + pad(field.label, 10))
		}
		lines = append(lines, label+input.View())
	}
	lines = append(lines, "", managerMessageStyle(model.managerMessage), mutedStyle.Render("tab/↑↓ field · enter next · F2 advanced · ctrl-s save · esc cancel"))
	content := panel(width, height, true, joinLines(lines))
	return baseStyle.Width(model.width).Height(model.height).Render(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, content))
}

func managerMessageStyle(message string) string {
	if message == "" {
		return ""
	}
	lower := strings.ToLower(message)
	if strings.Contains(lower, "error") || strings.Contains(lower, "invalid") || strings.Contains(lower, "must") || strings.Contains(lower, "needs") || strings.Contains(lower, "duplicate") {
		return errorStyle.Render(message)
	}
	return amberStyle.Render(message)
}
