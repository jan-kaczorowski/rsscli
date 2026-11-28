package feed

import (
	"strings"
	"testing"
)

func TestOPMLImportMergesNestedFeedsWithoutDuplicates(t *testing.T) {
	data := []byte(`<?xml version="1.0"?><opml version="2.0"><body><outline text="Group"><outline text="Existing" xmlUrl="HTTPS://EXAMPLE.COM/feed/"/><outline title="New Source" type="rss" xmlUrl="https://example.com/new"/></outline></body></opml>`)
	existing := []Source{{ID: "new-source", Name: "Existing", URLs: []string{"https://example.com/feed"}}}
	added, skipped, err := MergeOPML(data, existing)
	if err != nil || len(added) != 1 || skipped != 1 {
		t.Fatalf("unexpected merge: added=%#v skipped=%d err=%v", added, skipped, err)
	}
	if added[0].ID != "new-source-2" || added[0].Channel != "Imported" {
		t.Fatalf("ID collision was not resolved: %#v", added[0])
	}
	if len(existing) != 1 || existing[0].Name != "Existing" {
		t.Fatal("existing source was modified")
	}
}

func TestOPMLExportRoundTripSkipsDisabled(t *testing.T) {
	sources := []Source{
		{ID: "one", Name: "One", Channel: "World", URLs: []string{"https://example.com/one"}},
		{ID: "disabled", Name: "Disabled", URLs: []string{"https://example.com/disabled"}, Disabled: true},
	}
	data, err := ExportOPML(sources)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "One — World") || strings.Contains(string(data), "disabled") {
		t.Fatalf("unexpected OPML export: %s", data)
	}
	parsed, err := ParseOPML(data)
	if err != nil || len(parsed) != 1 || parsed[0].URLs[0] != "https://example.com/one" {
		t.Fatalf("OPML did not round-trip: %#v, %v", parsed, err)
	}
}

func TestInvalidOPMLDoesNotProducePartialMerge(t *testing.T) {
	added, skipped, err := MergeOPML([]byte(`<opml><body><outline xmlUrl="not a URL"/></body></opml>`), nil)
	if err == nil || len(added) != 0 || skipped != 0 {
		t.Fatalf("invalid entry produced partial merge: %#v, %d, %v", added, skipped, err)
	}
}
