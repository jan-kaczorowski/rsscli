package feed

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

type Item struct {
	ID        string    `json:"id"`
	SourceID  string    `json:"source_id"`
	Title     string    `json:"title"`
	Link      string    `json:"link"`
	Author    string    `json:"author"`
	Published time.Time `json:"published"`
	Summary   string    `json:"summary"`
	Content   string    `json:"content"`
}

type document struct {
	XMLName xml.Name
	Channel channel `xml:"channel"`
	Entries []entry `xml:"entry"`
	Items   []item  `xml:"item"`
}

type channel struct {
	Items []item `xml:"item"`
}

type item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Content     string `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	Published   string `xml:"pubDate"`
	DCDate      string `xml:"http://purl.org/dc/elements/1.1/ date"`
	Author      string `xml:"author"`
	DCCreator   string `xml:"http://purl.org/dc/elements/1.1/ creator"`
}

type entry struct {
	Title     string     `xml:"title"`
	Links     []atomLink `xml:"link"`
	ID        string     `xml:"id"`
	Summary   string     `xml:"summary"`
	Content   string     `xml:"content"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Author    atomAuthor `xml:"author"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Text string `xml:",chardata"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

func Parse(reader io.Reader, source Source) ([]Item, error) {
	var doc document
	decoder := xml.NewDecoder(reader)
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse XML: %w", err)
	}
	switch strings.ToLower(doc.XMLName.Local) {
	case "rss", "feed", "rdf":
	default:
		return nil, fmt.Errorf("unsupported document root %q", doc.XMLName.Local)
	}
	rawItems := append(doc.Channel.Items, doc.Items...)
	items := make([]Item, 0, len(rawItems)+len(doc.Entries))
	for _, raw := range rawItems {
		published := firstDate(raw.Published, raw.DCDate)
		link := strings.TrimSpace(raw.Link)
		title := PlainText(raw.Title)
		content := PlainText(first(raw.Content, raw.Description))
		items = append(items, newItem(source, title, link, first(raw.Author, raw.DCCreator), published, raw.Description, content, first(raw.GUID, link, title)))
	}
	for _, raw := range doc.Entries {
		link := ""
		for _, candidate := range raw.Links {
			if candidate.Rel == "" || candidate.Rel == "alternate" {
				link = first(candidate.Href, candidate.Text)
				if link != "" {
					break
				}
			}
		}
		published := firstDate(raw.Published, raw.Updated)
		content := PlainText(first(raw.Content, raw.Summary))
		items = append(items, newItem(source, PlainText(raw.Title), link, raw.Author.Name, published, raw.Summary, content, first(raw.ID, link, raw.Title)))
	}
	items = removeEmpty(items)
	Sort(items)
	if len(items) > 100 {
		items = items[:100]
	}
	return items, nil
}

func newItem(source Source, title, link, author string, published time.Time, summary, content, identity string) Item {
	hash := sha1.Sum([]byte(source.ID + "\x00" + identity))
	title = strings.Join(strings.Fields(title), " ")
	for _, suffix := range []string{" - " + source.Name, " - Reuters", " - AP News"} {
		title = strings.TrimSuffix(title, suffix)
	}
	content = strings.TrimSpace(content)
	brief := Summary(summary, 420)
	for _, publisher := range []string{source.Name, "Reuters", "AP News"} {
		duplicate := title + " " + publisher
		if strings.Join(strings.Fields(content), " ") == duplicate {
			content = ""
		}
		if strings.Join(strings.Fields(brief), " ") == duplicate {
			brief = ""
		}
	}
	return Item{
		ID: hex.EncodeToString(hash[:]), SourceID: source.ID, Title: title,
		Link: strings.TrimSpace(link), Author: PlainText(author), Published: published,
		Summary: brief, Content: content,
	}
}

func removeEmpty(items []Item) []Item {
	out := items[:0]
	seen := make(map[string]bool)
	for _, item := range items {
		if item.Title == "" || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		out = append(out, item)
	}
	return out
}

func Sort(items []Item) {
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Published.After(items[j].Published)
	})
}

func first(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func firstDate(values ...string) time.Time {
	formats := []string{
		time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC3339Nano,
		"Mon, 02 Jan 2006 15:04:05 -0700", "2006-01-02 15:04:05",
		"2006-01-02", "Jan 02, 2006", "January 02, 2006", time.RFC822Z, time.RFC822,
	}
	for _, value := range values {
		value = strings.TrimSpace(value)
		for _, format := range formats {
			if parsed, err := time.Parse(format, value); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}
