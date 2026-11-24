package feed

import (
	"html"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
)

var whitespace = regexp.MustCompile(`[\t\f\v ]+`)

func PlainText(input string) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}
	doc, err := xhtml.Parse(strings.NewReader(input))
	if err != nil {
		return cleanLines(html.UnescapeString(input))
	}
	var out strings.Builder
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node.Type == xhtml.ElementNode {
			switch node.Data {
			case "script", "style", "noscript", "svg", "form", "button":
				return
			case "br", "p", "div", "section", "article", "header", "footer", "blockquote", "h1", "h2", "h3", "h4", "li", "tr":
				out.WriteByte('\n')
			}
			if node.Data == "li" {
				out.WriteString("• ")
			}
			if node.Data == "img" {
				for _, attr := range node.Attr {
					if attr.Key == "alt" && strings.TrimSpace(attr.Val) != "" {
						out.WriteString("[" + attr.Val + "]")
					}
				}
			}
		}
		if node.Type == xhtml.TextNode {
			out.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if node.Type == xhtml.ElementNode {
			switch node.Data {
			case "p", "div", "section", "article", "blockquote", "h1", "h2", "h3", "h4", "li", "tr":
				out.WriteByte('\n')
			}
		}
	}
	walk(doc)
	return cleanLines(html.UnescapeString(out.String()))
}

func cleanLines(input string) string {
	input = strings.ReplaceAll(input, "\r", "")
	lines := strings.Split(input, "\n")
	cleaned := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		line = strings.TrimSpace(whitespace.ReplaceAllString(line, " "))
		if line == "" {
			if len(cleaned) > 0 && !blank {
				cleaned = append(cleaned, "")
			}
			blank = true
			continue
		}
		cleaned = append(cleaned, line)
		blank = false
	}
	for len(cleaned) > 0 && cleaned[len(cleaned)-1] == "" {
		cleaned = cleaned[:len(cleaned)-1]
	}
	return strings.Join(cleaned, "\n")
}

func Summary(input string, limit int) string {
	text := strings.Join(strings.Fields(PlainText(input)), " ")
	if len(text) <= limit {
		return text
	}
	if limit < 4 {
		return text[:limit]
	}
	cut := strings.LastIndex(text[:limit-1], " ")
	if cut < limit/2 {
		cut = limit - 1
	}
	return strings.TrimSpace(text[:cut]) + "…"
}
