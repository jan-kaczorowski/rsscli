package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"rsscli/internal/feed"
	"rsscli/internal/store"
)

func runDoctor(online bool) error {
	configPath, err := feed.ConfigPath()
	if err != nil {
		return err
	}
	sources, configErr := feed.LoadAllSources()
	fmt.Println("rsscli local diagnostics — no data is transmitted unless --online is used")
	fmt.Printf("Version:       %s\n", version)
	fmt.Printf("Configuration: %s\n", configPath)
	if configErr != nil {
		fmt.Printf("Sources:       invalid: %v\n", configErr)
	} else {
		enabled := 0
		for _, source := range sources {
			if !source.Disabled {
				enabled++
			}
		}
		fmt.Printf("Sources:       valid · %d enabled · %d total\n", enabled, len(sources))
	}

	storage, err := store.New()
	if err != nil {
		return err
	}
	fmt.Printf("Cache:         %s (limit %s)\n", storage.Path(), diagnosticBytes(storage.CacheLimit()))
	fmt.Printf("Read state:    %s\n", storage.ReadPath())
	cacheWriteErr := probeWrites(storage.Path())
	printWriteHealth("Cache writes:", cacheWriteErr)
	stateWriteErr := probeWrites(storage.StatePath())
	printWriteHealth("State writes:", stateWriteErr)
	entries, feedErr := storage.LoadFeeds()
	read, readErr := storage.LoadRead()
	articles, articleErr := storage.LoadArticles()
	views, viewErr := storage.LoadViews()
	bookmarks, bookmarkErr := storage.LoadBookmarks()
	usage, usageErr := storage.CacheUsage()
	stories := 0
	for _, entry := range entries {
		stories += len(entry.Items)
	}
	printStorageHealth("Feed cache:", len(entries), "feeds", feedErr)
	printStorageHealth("Article cache:", len(articles), "downloaded articles", articleErr)
	printStorageHealth("Read history:", len(read), "stories marked read", readErr)
	printStorageHealth("Saved views:", len(views), "custom views", viewErr)
	printStorageHealth("Reading list:", len(bookmarks), "bookmarked stories", bookmarkErr)
	if usageErr != nil {
		fmt.Printf("Cache usage:   failed: %v\n", usageErr)
	} else {
		fmt.Printf("Cache usage:   %s / %s\n", diagnosticBytes(usage), diagnosticBytes(storage.CacheLimit()))
	}
	fmt.Printf("Cached data:   %d feeds · %d stories · %d downloaded articles\n\n", len(entries), stories, len(articles))
	localErr := errors.Join(configErr, cacheWriteErr, stateWriteErr, feedErr, readErr, articleErr, viewErr, bookmarkErr, usageErr)
	if localErr != nil {
		printRecoveryGuidance()
	}
	if configErr == nil && feedErr == nil {
		printCachedFeedHealth(sources, entries)
	}
	if !online {
		fmt.Println("\nLocal checks only. Use rsscli doctor --online for live feed checks.")
		return localErr
	}
	if configErr != nil {
		return localErr
	}

	enabledSources := make([]feed.Source, 0, len(sources))
	for _, source := range sources {
		if !source.Disabled {
			enabledSources = append(enabledSources, source)
		}
	}
	results := checkFeeds(enabledSources)
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tOUTCOME\tDURATION\tATTEMPTS\tITEMS\tROUTE")
	failed := 0
	for _, result := range results {
		if result.Err != nil {
			failed++
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%d\t%d\t%s\n", result.Source.ID, result.Outcome, diagnosticDuration(result.Duration), result.Attempts, len(result.Items), diagnosticRoute(result.UsedURL))
	}
	writer.Flush()
	if failed > 0 {
		return errors.Join(localErr, fmt.Errorf("%d of %d live feed checks failed", failed, len(results)))
	}
	return localErr
}

func probeWrites(path string) error {
	probe, err := os.CreateTemp(path, "doctor-write-check-*")
	if err != nil {
		return err
	}
	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}

func printWriteHealth(label string, err error) {
	if err != nil {
		fmt.Printf("%-15s failed: %v\n", label, err)
	} else {
		fmt.Printf("%-15s available\n", label)
	}
}

func printStorageHealth(label string, count int, noun string, err error) {
	if err != nil {
		fmt.Printf("%-15s invalid: %v\n", label, err)
	} else {
		fmt.Printf("%-15s valid · %d %s\n", label, count, noun)
	}
}

func printRecoveryGuidance() {
	fmt.Println("\nRecovery:")
	fmt.Println("  Repair the listed JSON in place, or quit rsscli and move that file aside to reset only it.")
	fmt.Println("  Corrupt originals are not overwritten; a .corrupt backup is created when possible.")
	fmt.Println("  Use rsscli edit-sources for source errors. Read state is separate from disposable cache files.")
	fmt.Println("  Run rsscli doctor again after every repair.")
}

func printCachedFeedHealth(sources []feed.Source, entries map[string]store.Entry) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tSTATE\tITEMS\tCACHE AGE\tROUTE")
	for _, source := range sources {
		if source.Disabled {
			continue
		}
		entry, ok := entries[source.ID]
		state := "not-cached"
		if ok {
			state = "cached"
		}
		fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\n", source.ID, state, len(entry.Items), cacheAge(entry.FetchedAt), diagnosticRoute(entry.UsedURL))
	}
	writer.Flush()
}

func checkFeeds(sources []feed.Source) []feed.Result {
	results := make([]feed.Result, len(sources))
	jobs := make(chan int)
	var workers sync.WaitGroup
	client := feed.NewClient()
	for worker := 0; worker < 4; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for index := range jobs {
				results[index] = client.Fetch(sources[index])
			}
		}()
	}
	for index := range sources {
		jobs <- index
	}
	close(jobs)
	workers.Wait()
	return results
}

func diagnosticRoute(rawURL string) string {
	switch {
	case strings.Contains(rawURL, "news.google.com"):
		return "google-news"
	case strings.Contains(rawURL, "rsshub"):
		return "rsshub"
	case rawURL != "":
		return "publisher"
	default:
		return "none"
	}
}

func diagnosticDuration(duration time.Duration) string {
	if duration <= 0 {
		return "n/a"
	}
	if duration < time.Second {
		return duration.Round(time.Millisecond).String()
	}
	return duration.Round(100 * time.Millisecond).String()
}

func diagnosticBytes(bytes int64) string {
	return fmt.Sprintf("%.1f MiB", float64(bytes)/(1<<20))
}

func cacheAge(fetchedAt time.Time) string {
	if fetchedAt.IsZero() {
		return "n/a"
	}
	return time.Since(fetchedAt).Round(time.Minute).String()
}
