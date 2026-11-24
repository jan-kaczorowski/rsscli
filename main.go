package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"rsscli/internal/feed"
	"rsscli/internal/ui"
)

const version = "0.1.0"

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
		printFeeds()
		return nil
	case "read":
		if len(args) < 2 || len(args) > 3 {
			return fmt.Errorf("usage: rsscli read FEED [ARTICLE]")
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
  rsscli feeds              List the curated feeds and their IDs
  rsscli read FEED          Fetch and list current articles
  rsscli read FEED N        Read article N without opening the TUI
  rsscli version            Print the version

INTERACTIVE KEYS
  j/k or arrows             Move; scroll in the reader
  h/l or left/right         Switch panes
  tab / 1 2 3               Cycle / jump to a pane
  enter                     Select a feed or focus an article
  /                         Search titles, summaries, and sources
  r                         Refresh the selected feed (or all feeds)
  o                         Open the original article in your browser
  m                         Mark an article read or unread
  [ ]                       Previous / next article
  g / G                     Top / bottom
  ?                         Help
  q                         Quit

Headline-only feeds open the publisher for the full story. Cached feeds remain
available offline. Reuters, AP, and Caixin use labeled fallbacks when their
legacy or restricted endpoints are unavailable.
`)
}

func printFeeds() {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tSOURCE\tREGION\tDELIVERY")
	for _, source := range feed.Catalog() {
		fmt.Fprintf(writer, "%s\t%s — %s\t%s\t%s\n", source.ID, source.Name, source.Channel, source.Region, source.Delivery)
	}
	writer.Flush()
}

func read(id string, articleArg []string) error {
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
