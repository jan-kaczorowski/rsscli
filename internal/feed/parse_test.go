package feed

import (
	"strings"
	"testing"
	"time"
)

var testSource = Source{ID: "bbc-world", Name: "BBC News", Channel: "World"}

func TestParseRSS(t *testing.T) {
	input := `<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><title>Example</title><item><guid>story-1</guid><title>Example headline - BBC News</title><link>https://example.com/story</link><pubDate>Wed, 25 Nov 2026 10:00:00 GMT</pubDate><description><![CDATA[<p>A useful summary.</p>]]></description><content:encoded><![CDATA[<p>First paragraph.</p><p>Second paragraph.</p>]]></content:encoded></item></channel></rss>`
	items, err := Parse(strings.NewReader(input), testSource)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items", len(items))
	}
	item := items[0]
	if item.Title != "Example headline" {
		t.Fatalf("unexpected title %q", item.Title)
	}
	if item.Content != "First paragraph.\n\nSecond paragraph." {
		t.Fatalf("unexpected content %q", item.Content)
	}
	if item.Published.Format(time.RFC3339) != "2026-11-25T10:00:00Z" {
		t.Fatalf("unexpected date %s", item.Published)
	}
}

func TestParseAtom(t *testing.T) {
	input := `<feed xmlns="http://www.w3.org/2005/Atom"><title>Example</title><entry><id>one</id><title>Atom story</title><link rel="alternate" href="https://example.com/atom"/><updated>2026-11-25T10:00:00Z</updated><summary>Summary</summary><author><name>Reporter</name></author></entry></feed>`
	items, err := Parse(strings.NewReader(input), testSource)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Link != "https://example.com/atom" || items[0].Author != "Reporter" {
		t.Fatalf("unexpected Atom items: %#v", items)
	}
}

func TestParseValidEmptyFeeds(t *testing.T) {
	for _, input := range []string{`<rss><channel></channel></rss>`, `<feed xmlns="http://www.w3.org/2005/Atom"></feed>`} {
		items, err := Parse(strings.NewReader(input), testSource)
		if err != nil || len(items) != 0 {
			t.Fatalf("expected valid empty feed, got items=%d err=%v", len(items), err)
		}
	}
}

func TestParseRejectsHTMLDocument(t *testing.T) {
	if _, err := Parse(strings.NewReader(`<html><body>Not a feed</body></html>`), testSource); err == nil {
		t.Fatal("expected unsupported root error")
	}
}

func TestPlainText(t *testing.T) {
	input := `<h1>Title</h1><p>One &amp; two.</p><script>ignored()</script><p>Three.</p>`
	got := PlainText(input)
	if got != "Title\n\nOne & two.\n\nThree." {
		t.Fatalf("unexpected text %q", got)
	}
}
