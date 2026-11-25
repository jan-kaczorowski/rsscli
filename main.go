package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"rsscli/internal/article"
	"rsscli/internal/feed"
	"rsscli/internal/ui"
)

const version = "0.2.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rsscli:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return ui.Run(version)
	}
	switch args[0] {
	case "help", "--help", "-h":
		usage()
		return nil
	case "version", "--version", "-v":
		fmt.Println("rsscli", version)
		return nil
	case "feeds":
		return printFeeds()
	case "sources":
		path, err := feed.ConfigPath()
		if err == nil {
			fmt.Println(path)
		}
		return err
	case "edit-sources":
		return editSources()
	case "read":
		if len(args) < 2 || len(args) > 4 {
			return fmt.Errorf("usage: rsscli read FEED [ARTICLE] [--full]")
		}
		return read(args[1], args[2:])
	default:
		return fmt.Errorf("unknown command %q (run rsscli help)", args[0])
	}
}

func usage() {
	fmt.Print(`rsscli — a keyboard-first world news reader

USAGE
  rsscli                    Open the interactive reader
  rsscli feeds              List enabled feeds and their IDs
  rsscli sources            Print the editable source configuration path
  rsscli edit-sources       Edit sources in $EDITOR
  rsscli read FEED          Fetch and list current articles
  rsscli read FEED N        Read article N without opening the TUI
  rsscli read FEED N --full Fetch and read the publisher's full article
  rsscli version            Print the version

INTERACTIVE KEYS
  j/k or arrows             Move; scroll in the reader
  h/l or left/right         Switch panes
  tab / shift-tab           Cycle source tabs
  1 2 3                     Focus sources, headlines, or article
  enter                     Select a tab or focus an article
  /                         Global search across every source
  s                         Quick jump to a source
  f                         Filter stories in the current source
  e                         Manage sources in the app
  E                         Edit source JSON in $EDITOR
  r                         Refresh the selected feed (or all feeds)
  o                         Open the original article in your browser
  M                         Fetch and cache full article text
  m                         Toggle full article / feed summary
  u                         Mark an article read or unread
  i                         Toggle source perspective notes
  [ ]                       Previous / next article
  g / G                     Top / bottom
  ?                         Help
  q                         Quit

Headline-only feeds can fetch publisher text with M when the site permits it.
Cached feeds and downloaded articles remain available offline. Reuters, AP,
and Caixin use labeled fallbacks when legacy or restricted endpoints fail.
`)
}

func printFeeds() error {
	sources, err := feed.LoadCatalog()
	if err != nil {
		return err
	}
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tSOURCE\tREGION\tDELIVERY")
	for _, source := range sources {
		fmt.Fprintf(writer, "%s\t%s — %s\t%s\t%s\n", source.ID, source.Name, source.Channel, source.Region, source.Delivery)
	}
	return writer.Flush()
}

func editSources() error {
	path, err := feed.ConfigPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if _, err := feed.LoadCatalog(); err != nil {
			return err
		}
	}
	editor := strings.Fields(os.Getenv("EDITOR"))
	if len(editor) == 0 {
		editor = []string{"vi"}
	}
	command := exec.Command(editor[0], append(editor[1:], path)...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

func read(id string, articleArg []string) error {
	full := false
	if len(articleArg) > 0 && articleArg[len(articleArg)-1] == "--full" {
		full = true
		articleArg = articleArg[:len(articleArg)-1]
	}
	source, err := feed.Find(id)
	if err != nil {
		return err
	}
	result := feed.NewClient().Fetch(source)
	if result.Err != nil {
		return result.Err
	}
	if len(articleArg) == 1 {
		number, err := strconv.Atoi(articleArg[0])
		if err != nil || number < 1 || number > len(result.Items) {
			return fmt.Errorf("article must be a number from 1 to %d", len(result.Items))
		}
		item := result.Items[number-1]
		fmt.Printf("%s — %s\n%s\n%s\n\n", source.Name, source.Channel, item.Title, formatDate(item.Published))
		content := item.Content
		if content == "" {
			content = item.Summary
		}
		if full {
			extracted, err := article.NewClient().Fetch(item.Link)
			if err != nil {
				return err
			}
			content = extracted.Text
			item.Link = extracted.URL
		}
		if content == "" {
			content = "Headline only — open the original link below for the full story."
		}
		fmt.Println(content)
		if item.Link != "" {
			fmt.Printf("\nOriginal: %s\n", item.Link)
		}
		return nil
	}
	fmt.Printf("%s — %s  ·  %d articles\n", source.Name, source.Channel, len(result.Items))
	for index, item := range result.Items {
		fmt.Printf("%3d  %-16s %s\n", index+1, formatDate(item.Published), strings.TrimSpace(item.Title))
	}
	return nil
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return "undated"
	}
	return value.Local().Format("2006-01-02 15:04")
}
