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
	"rsscli/internal/store"
	"rsscli/internal/ui"
)

const version = "0.7.1"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rsscli:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return ui.Run(version, false)
	}
	if len(args) == 1 && (args[0] == "--offline" || args[0] == "offline") {
		return ui.Run(version, true)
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
	case "opml":
		if len(args) == 2 && args[1] == "export" {
			return exportOPML()
		}
		if len(args) >= 3 && len(args) <= 4 && args[1] == "import" && (len(args) == 3 || args[3] == "--dry-run") {
			return importOPML(args[2], len(args) == 4)
		}
		return fmt.Errorf("usage: rsscli opml export | rsscli opml import FILE [--dry-run]")
	case "bookmarks":
		if len(args) > 2 || len(args) == 2 && args[1] != "--markdown" && args[1] != "--urls" {
			return fmt.Errorf("usage: rsscli bookmarks [--markdown|--urls]")
		}
		format := ""
		if len(args) == 2 {
			format = args[1]
		}
		return printBookmarks(format)
	case "sources":
		path, err := feed.ConfigPath()
		if err == nil {
			fmt.Println(path)
		}
		return err
	case "edit-sources":
		return editSources()
	case "doctor":
		if len(args) > 2 || len(args) == 2 && args[1] != "--online" {
			return fmt.Errorf("usage: rsscli doctor [--online]")
		}
		return runDoctor(len(args) == 2)
	case "read":
		if len(args) < 2 || len(args) > 6 {
			return fmt.Errorf("usage: rsscli read FEED [ARTICLE] [--full] [--offline] [--markdown]")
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
  rsscli --offline          Open using only cached stories and articles
  rsscli feeds              List enabled feeds and their IDs
  rsscli bookmarks          List the durable reading list
  rsscli bookmarks --markdown
                            Export the reading list as Markdown
  rsscli bookmarks --urls   Print only bookmarked article URLs
  rsscli opml export        Export enabled subscriptions as OPML
  rsscli opml import FILE   Merge new subscriptions without changing existing ones
  rsscli opml import FILE --dry-run
                            Preview the merge without writing changes
  rsscli sources            Print the editable source configuration path
  rsscli edit-sources       Edit sources in $EDITOR
  rsscli doctor             Check sources, durable read state, and cache health
  rsscli doctor --online    Run bounded live feed diagnostics
  rsscli read FEED          Fetch and list current articles
  rsscli read FEED N        Read article N without opening the TUI
  rsscli read FEED N --full Fetch and read the publisher's full article
  rsscli read FEED N --markdown
                            Export an article as Markdown; accepts --full/--offline
  rsscli read FEED --offline
                            List cached articles without network access
  rsscli read FEED N --offline
                            Read cached text without network access
  rsscli version            Print the version

INTERACTIVE KEYS
  j/k or arrows             Move; scroll in the reader
  h/l or left/right         Switch panes
  tab / shift-tab           Cycle source tabs
  1 2 3                     Focus sources, headlines, or article
  enter                     Select a tab or focus an article
  /                         Global search across every source
  :                         Search and run commands
  s                         Quick jump to a source
  f                         Filter stories in the current source
  e                         Manage sources in the app
  E                         Edit source JSON in $EDITOR
  r                         Refresh the selected feed (or all feeds)
  v                         Open saved views
  b                         Bookmark or remove a story from the reading list
  B                         Open the reading list
  p                         Pin or unpin a story for comparison
  c                         Compare up to three pinned stories
  o                         Open the original article in your browser
  y                         Copy the original article URL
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

func exportOPML() error {
	sources, err := feed.LoadAllSources()
	if err != nil {
		return err
	}
	data, err := feed.ExportOPML(sources)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(data)
	return err
}

func importOPML(path string, dryRun bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sources, err := feed.LoadAllSources()
	if err != nil {
		return err
	}
	added, skipped, err := feed.MergeOPML(data, sources)
	if err != nil {
		return err
	}
	if dryRun {
		fmt.Printf("Dry run: %d new sources, %d duplicates skipped; no changes written.\n", len(added), skipped)
		return nil
	}
	if err := feed.SaveSources(append(sources, added...)); err != nil {
		return err
	}
	fmt.Printf("Imported %d new sources; skipped %d duplicates. Existing sources were unchanged.\n", len(added), skipped)
	return nil
}

func printBookmarks(format string) error {
	storage, err := store.New()
	if err != nil {
		return err
	}
	bookmarks, err := storage.LoadBookmarks()
	if err != nil {
		return fmt.Errorf("load reading list: %w; run rsscli doctor for recovery", err)
	}
	for index, bookmark := range bookmarks {
		item, source := bookmark.Item, bookmark.Source
		switch format {
		case "--urls":
			if item.Link != "" {
				fmt.Println(item.Link)
			}
		case "--markdown":
			title := strings.NewReplacer("[", "\\[", "]", "\\]").Replace(item.Title)
			if item.Link == "" {
				fmt.Printf("- %s — %s\n", title, source.Name)
			} else {
				fmt.Printf("- [%s](%s) — %s\n", title, item.Link, source.Name)
			}
		default:
			fmt.Printf("%3d  %s — %s\n     %s\n", index+1, source.Name, item.Title, item.Link)
		}
	}
	return nil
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
	full, offline, markdown := false, false, false
	positional := articleArg[:0]
	for _, argument := range articleArg {
		switch argument {
		case "--full":
			full = true
		case "--offline":
			offline = true
		case "--markdown":
			markdown = true
		default:
			positional = append(positional, argument)
		}
	}
	articleArg = positional
	source, err := feed.Find(id)
	if err != nil {
		return err
	}
	result := feed.Result{}
	var storage *store.Store
	if offline {
		storage, err = store.New()
		if err != nil {
			return err
		}
		entries, loadErr := storage.LoadFeeds()
		if loadErr != nil {
			return fmt.Errorf("load cached stories: %w; run rsscli doctor for recovery", loadErr)
		}
		entry, ok := entries[id]
		if !ok || len(entry.Items) == 0 {
			return fmt.Errorf("no cached stories for %s; run without --offline first", id)
		}
		result = feed.Result{Source: source, Items: entry.Items, UsedURL: entry.UsedURL, FetchedAt: entry.FetchedAt, FromCache: true}
	} else {
		result = feed.NewClient().Fetch(source)
	}
	if result.Err != nil {
		return result.Err
	}
	if len(articleArg) == 1 {
		number, err := strconv.Atoi(articleArg[0])
		if err != nil || number < 1 || number > len(result.Items) {
			return fmt.Errorf("article must be a number from 1 to %d", len(result.Items))
		}
		item := result.Items[number-1]
		content := item.Content
		if content == "" {
			content = item.Summary
		}
		if full {
			if offline {
				articles, loadErr := storage.LoadArticles()
				if loadErr != nil {
					return fmt.Errorf("load cached publisher text: %w; run rsscli doctor for recovery", loadErr)
				}
				extracted, ok := articles[item.ID]
				if !ok {
					return fmt.Errorf("publisher text for this story is not cached")
				}
				content = extracted.Text
				item.Link = extracted.URL
				if extracted.Byline != "" {
					item.Author = extracted.Byline
				}
			} else {
				extracted, err := article.NewClient().Fetch(item.Link)
				if err != nil {
					return err
				}
				content = extracted.Text
				item.Link = extracted.URL
				if extracted.Byline != "" {
					item.Author = extracted.Byline
				}
			}
		}
		if content == "" {
			content = "Headline only — open the original link below for the full story."
		}
		if markdown {
			fmt.Print(formatArticleMarkdown(source, item, content))
			return nil
		}
		fmt.Printf("%s — %s\n%s\n%s\n\n", source.Name, source.Channel, item.Title, formatDate(item.Published))
		fmt.Println(content)
		if item.Link != "" {
			fmt.Printf("\nOriginal: %s\n", item.Link)
		}
		return nil
	}
	if markdown {
		return fmt.Errorf("--markdown requires an article number")
	}
	fmt.Printf("%s — %s  ·  %d articles\n", source.Name, source.Channel, len(result.Items))
	for index, item := range result.Items {
		fmt.Printf("%3d  %-16s %s\n", index+1, formatDate(item.Published), strings.TrimSpace(item.Title))
	}
	return nil
}

func formatArticleMarkdown(source feed.Source, item feed.Item, content string) string {
	var output strings.Builder
	fmt.Fprintf(&output, "# %s\n\n", strings.TrimSpace(item.Title))
	fmt.Fprintf(&output, "**%s — %s**  \n", source.Name, source.Channel)
	if item.Author != "" {
		fmt.Fprintf(&output, "By %s  \n", item.Author)
	}
	fmt.Fprintf(&output, "%s\n\n%s\n", formatDate(item.Published), strings.TrimSpace(content))
	if item.Link != "" {
		fmt.Fprintf(&output, "\n[Original article](%s)\n", item.Link)
	}
	return output.String()
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return "undated"
	}
	return value.Local().Format("2006-01-02 15:04")
}
