package feed

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
	"unicode"
)

type opmlDocument struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    opmlHead `xml:"head"`
	Body    opmlBody `xml:"body"`
}

type opmlHead struct {
	Title string `xml:"title"`
}

type opmlBody struct {
	Outlines []opmlOutline `xml:"outline"`
}

type opmlOutline struct {
	Text     string        `xml:"text,attr"`
	Title    string        `xml:"title,attr"`
	Type     string        `xml:"type,attr"`
	XMLURL   string        `xml:"xmlUrl,attr"`
	Outlines []opmlOutline `xml:"outline"`
}

func ParseOPML(data []byte) ([]Source, error) {
	var document opmlDocument
	if err := xml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("parse OPML: %w", err)
	}
	if document.XMLName.Local != "opml" {
		return nil, fmt.Errorf("parse OPML: expected an opml document")
	}
	var outlines []opmlOutline
	outlines = append(outlines, document.Body.Outlines...)
	var sources []Source
	var visit func([]opmlOutline)
	visit = func(groups []opmlOutline) {
		for _, outline := range groups {
			if strings.TrimSpace(outline.XMLURL) != "" {
				name := strings.TrimSpace(outline.Title)
				if name == "" {
					name = strings.TrimSpace(outline.Text)
				}
				if name == "" {
					name = outline.XMLURL
				}
				sources = append(sources, Source{Name: name, Channel: "Imported", URLs: []string{strings.TrimSpace(outline.XMLURL)}, Delivery: "OPML import"})
			}
			visit(outline.Outlines)
		}
	}
	visit(outlines)
	return sources, nil
}

func MergeOPML(data []byte, existing []Source) (added []Source, skipped int, err error) {
	imported, err := ParseOPML(data)
	if err != nil {
		return nil, 0, err
	}
	usedURLs := map[string]bool{}
	usedIDs := map[string]bool{}
	for _, source := range existing {
		usedIDs[source.ID] = true
		for _, rawURL := range source.URLs {
			usedURLs[normalizeFeedURL(rawURL)] = true
		}
	}
	for _, source := range imported {
		candidate := source
		candidate.ID = "imported"
		if err := validateSources([]Source{candidate}); err != nil {
			return nil, skipped, fmt.Errorf("invalid OPML entry %q: %w", source.Name, err)
		}
		normalized := normalizeFeedURL(source.URLs[0])
		if usedURLs[normalized] {
			skipped++
			continue
		}
		source.ID = uniqueFeedID(source.Name, usedIDs)
		usedIDs[source.ID] = true
		usedURLs[normalized] = true
		added = append(added, source)
	}
	return added, skipped, nil
}

func normalizeFeedURL(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return strings.TrimSpace(rawURL)
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed.String()
}

func uniqueFeedID(name string, used map[string]bool) string {
	var slug strings.Builder
	for _, char := range strings.ToLower(name) {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			slug.WriteRune(char)
		} else {
			slug.WriteByte('-')
		}
	}
	base := strings.Trim(slug.String(), "-")
	for strings.Contains(base, "--") {
		base = strings.ReplaceAll(base, "--", "-")
	}
	if base == "" {
		base = "source"
	}
	if !used[base] {
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s-%d", base, suffix)
		if !used[candidate] {
			return candidate
		}
	}
}

func ExportOPML(sources []Source) ([]byte, error) {
	document := opmlDocument{Version: "2.0", Head: opmlHead{Title: "rsscli subscriptions"}}
	for _, source := range sources {
		if source.Disabled || len(source.URLs) == 0 {
			continue
		}
		title := source.Name
		if source.Channel != "" {
			title += " — " + source.Channel
		}
		document.Body.Outlines = append(document.Body.Outlines, opmlOutline{Text: title, Title: source.Name, Type: "rss", XMLURL: source.URLs[0]})
	}
	data, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(data, '\n')...), nil
}
