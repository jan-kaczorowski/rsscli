package feed

import "fmt"

type Source struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Channel  string   `json:"channel"`
	Region   string   `json:"region"`
	URLs     []string `json:"urls"`
	Note     string   `json:"note"`
	Delivery string   `json:"delivery"`
	Disabled bool     `json:"disabled,omitempty"`
}

func BuiltinCatalog() []Source {
	return []Source{
		{
			ID: "reuters-world", Name: "Reuters", Channel: "World", Region: "Global",
			URLs: []string{
				"https://www.reutersagency.com/feed/?taxonomy=best-topics&post_type=best",
				"https://news.google.com/rss/search?q=site%3Areuters.com%2Fworld%2F%20when%3A2d&hl=en-US&gl=US&ceid=US%3Aen",
			},
			Note:     "A global wire service and a useful factual baseline for world events. The legacy agency feed is tried first; current headlines fall back to Google News.",
			Delivery: "Headlines; opens reuters.com",
		},
		{
			ID: "reuters-business", Name: "Reuters", Channel: "Business", Region: "Global",
			URLs: []string{
				"https://www.reutersagency.com/feed/?best-topics=business-finance&post_type=best",
				"https://news.google.com/rss/search?q=site%3Areuters.com%2Fbusiness%2F%20when%3A2d&hl=en-US&gl=US&ceid=US%3Aen",
			},
			Note:     "Straightforward financial and breaking-news reporting. Use alongside another source when a story has major political or market implications.",
			Delivery: "Headlines; opens reuters.com",
		},
		{
			ID: "ap-top", Name: "AP News", Channel: "Top News", Region: "Global",
			URLs: []string{
				"https://rsshub.app/apnews/topics/ap-top-news",
				"https://news.google.com/rss/search?q=site%3Aapnews.com%20when%3A2d&hl=en-US&gl=US&ceid=US%3Aen",
			},
			Note:     "A global news agency with concise, fact-centered reporting. AP does not expose a stable public feed here, so RSSHub and then Google News are tried.",
			Delivery: "Headlines; opens apnews.com",
		},
		{
			ID: "bbc-world", Name: "BBC News", Channel: "World", Region: "United Kingdom",
			URLs:     []string{"https://feeds.bbci.co.uk/news/world/rss.xml"},
			Note:     "The BBC World Service offers broad international coverage as a public broadcaster with a formal impartiality mandate.",
			Delivery: "Official RSS; summaries",
		},
		{
			ID: "economist-week", Name: "The Economist", Channel: "The World This Week", Region: "United Kingdom",
			URLs:     []string{"https://www.economist.com/the-world-this-week/rss.xml"},
			Note:     "Data-driven analysis with an identifiable editorial viewpoint. Useful for context rather than as a neutral wire; some linked articles require a subscription.",
			Delivery: "Official RSS; summaries; some paywall",
		},
		{
			ID: "dw-world", Name: "Deutsche Welle", Channel: "English", Region: "Germany",
			URLs:     []string{"https://rss.dw.com/xml/rss-en-all"},
			Note:     "Germany's public international broadcaster adds a European perspective and coverage of regions that receive less attention elsewhere.",
			Delivery: "Official RSS; summaries",
		},
		{
			ID: "sixth-tone", Name: "Sixth Tone", Channel: "Society", Region: "China",
			URLs:     []string{"https://api.sixthtone.com/cont/output/rssApi"},
			Note:     "Shanghai-based, English-language reporting on Chinese society. Valuable for detail and voices often missed internationally; read within China's media framework.",
			Delivery: "Official RSS; article text when supplied",
		},
		{
			ID: "caixin-global", Name: "Caixin Global", Channel: "Business", Region: "China",
			URLs: []string{
				"https://gateway.caixin.com/api/data/global/feedlyRss.xml",
				"https://news.google.com/rss/search?q=site%3Acaixinglobal.com%20when%3A7d&hl=en-US&gl=US&ceid=US%3Aen",
			},
			Note:     "Professional Chinese business and economic reporting. Its official feed may restrict automated clients, so current headlines fall back to Google News.",
			Delivery: "Official RSS or headlines; some paywall",
		},
		{
			ID: "scmp-china", Name: "SCMP", Channel: "China", Region: "Hong Kong",
			URLs:     []string{"https://www.scmp.com/rss/4/feed"},
			Note:     "Detailed China and Asia coverage from Hong Kong. Consider its Alibaba ownership and potentially cautious treatment of mainland core interests.",
			Delivery: "Official RSS; summaries; some paywall",
		},
		{
			ID: "scmp-business", Name: "SCMP", Channel: "Business", Region: "Hong Kong",
			URLs:     []string{"https://www.scmp.com/rss/92/feed"},
			Note:     "Asian business, markets, technology, and Chinese corporate coverage with a Hong Kong perspective.",
			Delivery: "Official RSS; summaries; some paywall",
		},
		{
			ID: "straits-asia", Name: "The Straits Times", Channel: "Asia", Region: "Singapore",
			URLs:     []string{"https://www.straitstimes.com/news/asia/rss.xml"},
			Note:     "A useful Southeast Asian perspective. Singapore's close relationship between government and national media is relevant context.",
			Delivery: "Official RSS; summaries",
		},
		{
			ID: "straits-world", Name: "The Straits Times", Channel: "World", Region: "Singapore",
			URLs:     []string{"https://www.straitstimes.com/news/world/rss.xml"},
			Note:     "International coverage viewed from Southeast Asia, useful as a counterpoint to European and American framing.",
			Delivery: "Official RSS; summaries",
		},
		{
			ID: "straits-business", Name: "The Straits Times", Channel: "Business", Region: "Singapore",
			URLs:     []string{"https://www.straitstimes.com/news/business/rss.xml"},
			Note:     "Regional business and economic reporting with particular strength in Singapore and Southeast Asia.",
			Delivery: "Official RSS; summaries",
		},
		{
			ID: "china-media-project", Name: "China Media Project", Channel: "Analysis", Region: "China analysis",
			URLs:     []string{"https://chinamediaproject.org/feed/"},
			Note:     "An independent research project analyzing Chinese media and political discourse. This is background analysis, not a breaking-news service.",
			Delivery: "Official RSS; article text when supplied",
		},
	}
}

func Find(id string) (Source, error) {
	sources, err := LoadCatalog()
	if err != nil {
		return Source{}, err
	}
	for _, source := range sources {
		if source.ID == id {
			return source, nil
		}
	}
	return Source{}, fmt.Errorf("unknown feed %q (run rsscli feeds)", id)
}
