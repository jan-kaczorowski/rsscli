package feed

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkParse1000Stories(b *testing.B) {
	var input strings.Builder
	input.WriteString(`<rss><channel>`)
	for index := 0; index < 1000; index++ {
		fmt.Fprintf(&input, `<item><guid>%d</guid><title>Story %d</title><link>https://example.com/%d</link><pubDate>Wed, 25 Nov 2026 10:00:00 GMT</pubDate><description>A concise report with useful context.</description></item>`, index, index, index)
	}
	input.WriteString(`</channel></rss>`)
	fixture := input.String()
	b.ReportAllocs()
	b.SetBytes(int64(len(fixture)))
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := Parse(strings.NewReader(fixture), testSource); err != nil {
			b.Fatal(err)
		}
	}
}
