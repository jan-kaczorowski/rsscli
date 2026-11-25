package ui

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"rsscli/internal/feed"
)

type sourcesEditedMsg struct {
	sources []feed.Source
	err     error
}

func editSourceCatalog() tea.Cmd {
	path, err := feed.ConfigPath()
	if err != nil {
		return func() tea.Msg { return sourcesEditedMsg{err: err} }
	}
	editor := strings.Fields(os.Getenv("EDITOR"))
	if len(editor) == 0 {
		if runtime.GOOS == "windows" {
			editor = []string{"notepad"}
		} else {
			editor = []string{"vi"}
		}
	}
	command := exec.Command(editor[0], append(editor[1:], path)...)
	return tea.ExecProcess(command, func(err error) tea.Msg {
		if err != nil {
			return sourcesEditedMsg{err: err}
		}
		sources, err := feed.LoadCatalog()
		return sourcesEditedMsg{sources: sources, err: err}
	})
}
