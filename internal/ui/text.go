package ui

import (
	"strings"

	"github.com/rivo/uniseg"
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
			for uniseg.StringWidth(word) > width {
				if line != "" {
					lines = append(lines, line)
					line = ""
				}
				part, remainder := takeWidth(word, width)
				if part == "" {
					break
				}
				lines = append(lines, part)
				word = remainder
			}
			if line == "" {
				line = word
			} else if uniseg.StringWidth(line)+1+uniseg.StringWidth(word) <= width {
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

func takeWidth(text string, width int) (string, string) {
	if width <= 0 {
		return "", text
	}
	consumed := 0
	used := 0
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		clusterWidth := uniseg.StringWidth(graphemes.Str())
		if used+clusterWidth > width {
			break
		}
		_, consumed = graphemes.Positions()
		used += clusterWidth
	}
	return text[:consumed], text[consumed:]
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if uniseg.StringWidth(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}
	part, _ := takeWidth(text, width-1)
	return part + "…"
}

func pad(text string, width int) string {
	truncated := truncate(text, width)
	return truncated + strings.Repeat(" ", max(0, width-uniseg.StringWidth(truncated)))
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
