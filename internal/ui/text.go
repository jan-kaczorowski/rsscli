package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

func wrap(text string, width int) []string {
	if width < 1 {
		return []string{""}
	}
	paragraphs := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	var lines []string
	for index, paragraph := range paragraphs {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			if index > 0 && (len(lines) == 0 || lines[len(lines)-1] != "") {
				lines = append(lines, "")
			}
			continue
		}
		line := ""
		for _, word := range words {
			for runewidth.StringWidth(word) > width {
				if line != "" {
					lines = append(lines, line)
					line = ""
				}
				part := runewidth.Truncate(word, width, "")
				consumed := utf8.RuneCountInString(part)
				if consumed == 0 {
					break
				}
				lines = append(lines, part)
				word = string([]rune(word)[consumed:])
			}
			if line == "" {
				line = word
			} else if runewidth.StringWidth(line)+1+runewidth.StringWidth(word) <= width {
				line += " " + word
			} else {
				lines = append(lines, line)
				line = word
			}
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return runewidth.Truncate(text, width, "…")
}

func pad(text string, width int) string {
	return truncate(text, width) + strings.Repeat(" ", max(0, width-runewidth.StringWidth(truncate(text, width))))
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
