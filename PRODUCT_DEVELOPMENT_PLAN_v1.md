# rsscli product development strategy

Build rsscli for the ten-minute world-news check. A reader should be able to scan the latest headlines, open the stories that matter, and compare how two publishers cover the same event without losing their place. The attached reference captures the right shape for that job: a dense wire above, a quieter reading surface below, and provenance alongside the article. The first release should make that workflow dependable.

This review is based on source inspection of commit `5089fd6` and the attached reference. The CLI reports version `0.2.0`. Live publisher availability, extraction success rates, and terminal behavior across different emulators remain unmeasured. [CLI entry point](/Users/janek/projects/rsscli/main.go:17)

## 1. Product vision, users, and jobs

**Primary users** are terminal-comfortable journalists, researchers, analysts, and internationally minded readers who follow world affairs, economics, and China or Southeast Asia in English. They already have a reason to consult several publishers and want a repeatable, low-friction reading habit. A secondary audience is existing RSS users looking for a focused news workspace alongside a broader subscription reader.

Three jobs should drive the roadmap:

1. **Catch up quickly.** Scan the wire by recency, identify the publisher at a glance, and leave skipped stories unread.
2. **Compare coverage of a specific event.** Search once, read a result, and return to the same result set to choose another publisher. Keep byline and delivery provenance visible so syndicated reporting is recognizable.
3. **Read as far as the available text allows.** Start with the feed text, fetch publisher text deliberately, and open the original when needed. On a weak connection, keep previously loaded stories accessible and make their age clear.

The editorial advantage is the starting catalog. Reuters and AP sit alongside international broadcasters, economic reporting, and English-language China and Southeast Asia coverage. Maintain that mix as a product surface, with concise source notes and a clear explanation of how each feed reaches the app. [Built-in catalog](/Users/janek/projects/rsscli/internal/feed/catalog.go:16)

## 2. What the repository already does well, and where it breaks

The implementation is Go with Bubble Tea, Bubbles, and Lip Gloss. It already has Tokyo Night styling, source tabs, one-line headline triage, and an article viewport with a metadata column when space permits. The keyboard surface includes `/` for global search, `s` for source jump, `f` for the current list, `e` for source CRUD, enable/disable and reordering, and `E` for editing the JSON catalog. `M` extracts and caches publisher text, `m` switches between downloaded and feed text, `u` toggles read state, and `i` shows source notes. The defaults contain 14 feed entries across 10 publishers or organizations. The screenshot groups some channels under a publisher name, while the implementation gives repeat publishers channel-specific tabs. [Dependencies](/Users/janek/projects/rsscli/go.mod:3) · [Main view](/Users/janek/projects/rsscli/internal/ui/view.go:19) · [Key handling](/Users/janek/projects/rsscli/internal/ui/update.go:118) · [Source manager](/Users/janek/projects/rsscli/internal/ui/manager.go:43)

Four problems undermine the main jobs:

- **Scanning changes read state.** Moving the headline cursor calls `markCurrent(true)`. The selected row also replaces the unread marker with a chevron and drops the publisher color. Readers lose both their queue and the visual distinction between selection and reading. [Cursor handling](/Users/janek/projects/rsscli/internal/ui/update.go:373) · [Headline rendering](/Users/janek/projects/rsscli/internal/ui/view.go:150)
- **A failed refresh can empty a working feed.** The error path retains previous items only when the prior result was loaded from disk. A feed that refreshed successfully earlier in the session can therefore lose its visible items on the next failure. The masthead says `LIVE` when idle and error-free, although refresh runs on startup or request. It reports individual endpoint failures as offline. [Refresh handling](/Users/janek/projects/rsscli/internal/ui/update.go:24) · [Startup](/Users/janek/projects/rsscli/internal/ui/model.go:140) · [Masthead](/Users/janek/projects/rsscli/internal/ui/view.go:47)
- **Search starts a comparison and then interrupts it.** `/` searches loaded items across enabled feeds and silently caps display at 200 results. Opening a match switches to its feed and closes search. The `f` handler accepts input, but the main view renders neither the input nor the active query, and the query can follow users across source switches. [Global search](/Users/janek/projects/rsscli/internal/ui/search.go:44) · [Filter key handling](/Users/janek/projects/rsscli/internal/ui/update.go:131) · [Main view](/Users/janek/projects/rsscli/internal/ui/view.go:35)
- **Reading and source settings can reset context.** Changing stories renders the body before resetting the previous story’s summary and notes state. Source-manager edits reset selection to All, and exiting the manager reloads and refreshes even after a visit without changes. [Reader state](/Users/janek/projects/rsscli/internal/ui/model.go:260) · [Source manager exit](/Users/janek/projects/rsscli/internal/ui/manager.go:67) · [Source manager apply](/Users/janek/projects/rsscli/internal/ui/manager.go:127)

## 3. Release priorities

Effort is relative for one Go maintainer. **S** is a localized change, **M** spans several flows or needs integration tests, and **L** involves sustained work or data migration.

| Release | User problem | Proposed change | Expected impact | Effort and dependency |
|---|---|---|---|---|
| **Now** | Scanning consumes the unread queue. | Make cursor movement side-effect free. Mark on deliberate open or explicit `u`, and persist changes in order. | Readers can trust unread state across a fast scan and a restart. | **M** · Fix write ordering alongside the key behavior. |
| **Now** | One failed fetch can erase the current view. | Keep the last good snapshot in memory and on disk. Show per-feed freshness and delivery route. Ignore stale fetch completions. | A partial outage remains a usable reading session. | **M** · Requires explicit per-feed state and deterministic fetch tests. |
| **Now** | Filtering is invisible and search loses its place. | Render `f` and its scope. Restore `/` query, cursor, and scroll on return from an article. Show when results are capped. | Comparing two publishers becomes one continuous task. | **M** · Preserve selection by item ID across asynchronous updates. |
| **Now** | Focus and key hints are easy to misread. | Use distinct focus, selection, and unread cues. Keep core hints visible during refresh and at `80×24`. | Fewer accidental actions and easier keyboard discovery. | **S** · Establish the layout contract before adding features. |
| **Next** | Article availability and provenance are ambiguous. | Show feed text, downloaded publisher text, pending extraction, and failure as distinct states. Keep notes and byline reachable at narrow widths. | Readers know what they’re reading and which action is available. | **M** · Depends on reliable reader state and delivery metadata. |
| **Next** | Adding sources and getting started take too much setup knowledge. | Start add-source with a URL and name. Preserve context on edit, add config recovery, and ship a README plus tested release binaries. | New users reach the wire quickly and can customize it safely. | **M** · Keep JSON compatibility and test platform-specific editor and browser behavior. |
| **Next** | A short or monochrome terminal degrades the workflow. | Provide focused narrow layouts, plain-text offline reading, and text equivalents for color and motion cues. | The core workflow survives ssh, split panes, and accessibility preferences. | **M** · Share geometry and key definitions across views. |
| **Later, gated** | Useful matches disappear as feeds roll over, or existing subscriptions are costly to move. | Trial bounded recent retention if readers repeatedly lose matches. Add OPML if importing feeds blocks adoption. | Better retrieval and lower switching cost where demand exists. | **M–L** · Retention needs stable IDs and a storage budget. OPML needs merge and duplicate rules. |

## 4. UX and keyboard behavior

**Navigation and focus.** Keep `Tab` and `Shift+Tab` for source cycling on the wire and for field traversal in forms. Keep `j/k` and arrows for movement or scrolling, `1/2/3` for direct pane focus, and `Enter` for deliberate opening. `Esc` should close the current layer or return from reading to its originating list. The preview may follow the cursor without changing read state. Treat `[ ]` in the reader as a deliberate previous or next open within the current list, including search results. For `o`, mark read after the browser handoff succeeds. Generate contextual hints and `?` help from the same bindings. Keep `?` visible when space is tight and show `M` or `m` only when useful.

**Search.** Label `/` as search across loaded stories from enabled feeds, with a scope hint covering headlines, summaries, authors, and source labels. Show `200 of 347` when capped, and keep newest-first ordering initially. Display a short match excerpt when the headline gives no clue why a story matched. `Enter` opens a result and `Esc` returns to its exact position. For `f`, show the active source and query directly above the list, commit with `Enter`, and let `Esc` cancel editing or clear a committed filter from the headline pane. Clear the local filter on a source change. Newsboat provides a useful precedent for scoped search and showing the matching phrase when an article opens. [Newsboat search documentation](https://newsboat.org/releases/2.32.1/docs/newsboat.html#_first_ui_interaction)

**Sources and onboarding.** Opening `e` is safe today, and disabling is already reversible. Keep `Space` for enable/disable, `J/K` for ordering, and a named confirmation for delete. Generate a stable ID on creation and place channel, region, fallback URLs, and notes behind an advanced section. Report validation beside the field. Retain active feed and story after editing, and refresh only new or changed endpoints. In `s`, show channel and freshness alongside publisher so readers can distinguish, for example, Straits Times World from Asia. First launch should land on All as soon as content arrives, with one contextual hint for reading, searching, or managing sources. The README is currently empty, so put install, a short first-session walkthrough, and the catalog path there. [Source form](/Users/janek/projects/rsscli/internal/ui/manager.go:149) · [README](/Users/janek/projects/rsscli/README.md)

**Reading and recovery.** Use the rail for publisher, channel, byline when supplied, publication time, delivery route, and current body type. `i` should open source context near the top or in a closable view on narrow screens. Keep the feed text visible during `M` and after failure. Use precise messages such as `Publisher timed out · M retries · o opens link`. If the link still goes through Google News, label the handoff accordingly. Distinguish `Refreshing · 8 feeds remaining`, `Cached from 2h ago`, `No matching headlines`, and `No stories received yet`. Give each state one relevant action and keep persistent errors available on the affected feed.

**Narrow terminals and accessibility.** Prototype the full layout at `120×36`, a compact wire and preview at `80×24`, and a single focused list or reader at `60×20`. These are test sizes. Calculate the viewport, wrapping width, sidebar, and footer from the same cell budget. Keep full titles, source names, and notes reachable when columns truncate. Provide visible text cues for status, `NO_COLOR` support, and a still progress mode. Make the existing plain-text `rsscli read` path work from cache and test it with a screen reader alongside the alternate-screen TUI. [GitHub Primer CLI accessibility guidance](https://primer.style/accessibility/foundations/cli-accessibility/)

## 5. Visual direction

Keep the reference’s quiet geometry: masthead and tabs, a single horizontal rule, aligned headline columns, and one vertical rule separating article text from metadata. Use a dark indigo selected row with a narrow blue marker. Preserve publisher color and the unread indicator inside that row. Reserve the solid blue fill for the active tab or mode. Use cyan for key hints, green for successful checks, amber for stale or degraded states, and red for actionable failures, each with a text label.

The terminal owns the font, size, and line height. Use cell widths, grapheme-aware truncation, regular versus bold weight. Give titles the remaining width, use fixed-width ages such as `8m` and `7d`, and aim for roughly 72–82 cells in the article body on wide terminals. Keep one blank line between paragraphs. Limit icons to functional marks with ASCII equivalents. The current muted color measures about 4.8:1 on the base background and 3.3:1 on the proposed selection fill. A lighter muted token such as `#9AA5CE` reaches about 5.0:1 on that fill. Keep Tokyo Night as the signature and prioritize a terminal-native or high-contrast option before experimenting with more themes. [Palette](/Users/janek/projects/rsscli/internal/ui/style.go:5)

## 6. Technical and product foundations

- **Feed reliability.** Preserve last successful data separately from the last attempt and store freshness and the URL actually used. Distinguish direct publisher RSS, RSSHub, and Google News fallback where applicable. Add endpoint-specific `ETag` and `Last-Modified` support, a bounded refresh pool, and an overall deadline across fallbacks. Handle valid empty feeds separately from parse failures. Keep exact duplicates eligible for deduplication when identity is verified, while retaining channel provenance. [Feed client](/Users/janek/projects/rsscli/internal/feed/fetch.go:14) · [Parser](/Users/janek/projects/rsscli/internal/feed/parse.go:68)
- **Extraction, cache, and privacy.** Keep publisher fetching explicit. Treat the Google News resolver as a fragile dependency and preserve the browser path if it fails. Describe extracted text as publisher text unless completeness is established. Retain the existing response size limits, bound disk usage, and place durable read state outside the disposable cache. Serialize writes, surface cache-save failures, and handle corrupt files without silently replacing valid state. Add a cache-only startup path and opt-in local diagnostics with durations and error categories. Keep queries, article text, and sensitive URL parts out of diagnostics. [Article extraction](/Users/janek/projects/rsscli/internal/article/fetch.go:34) · [Google News resolver](/Users/janek/projects/rsscli/internal/article/google.go:27) · [Storage](/Users/janek/projects/rsscli/internal/store/store.go:15)
- **Tests, performance, and distribution.** Start with Bubble Tea message-sequence tests for read state, search return, resize, and out-of-order refreshes. Use local HTTP fixtures for timeouts, redirects, fallback, `304`, RSS and Atom parsing, non-ASCII text, and extraction failures. Benchmark a 1,000-story fixture before introducing an index or database. Add CI, document configuration and recovery, settle licensing and attributions for distribution, and publish versioned macOS and Linux binaries with checksums after smoke tests. The checkout has no tracked tests or release workflow.

## 7. Metrics and lightweight validation

Use the same fixture and tasks before and after each release. The following are proposed targets, with no baseline measured yet.

| Signal | Validation and initial target |
|---|---|
| **Trust in triage** | Move through 100 headlines, open one, toggle another, and restart. Zero unintended read changes. After a successful fetch followed by a failure, the previous items and selection remain available. |
| **Comparison speed** | In five observed sessions, aim for four readers to find coverage from two publishers and return to their search in under 60 seconds, without coaching. |
| **Responsiveness** | On a named reference machine with 1,000 cached stories, target the first usable headline within 300 ms of launch and p95 key-to-visible response under 50 ms during refresh. |
| **Delivery quality** | Periodically sample the default catalog. Record direct success, fallback use, cache age, and whether extracted text is useful beyond the feed summary. Share aggregate results locally. |
| **Repeat value** | Ask a small opt-in pilot to keep a one-week diary of when they used rsscli, what they compared, and when they left for a browser. Use the sessions to understand behavior, with no background tracking. |

**Assumptions to test:** deliberate opening is the right read boundary; people compare coverage often enough to value a preserved result list; the starting catalog feels balanced and usable without setup; and the metadata rail earns its width. Ask readers to explain the source and age of a cached story in their own words. That tests whether the status design communicates what happened.

## 8. The next 90 days

| Window | Releasable slice |
|---|---|
| **Days 1–14** | Ship deliberate read-state transitions and ordered saves. Add regression tests for cursor movement, `u`, and restart. |
| **Days 15–30** | Ship last-good refresh behavior and honest freshness labels. Exercise success followed by timeout, partial failure, and cached startup. |
| **Days 31–45** | Ship the visible filter and search return flow. Run the two-publisher task with a small pilot. |
| **Days 46–65** | Ship reader provenance, narrow layouts, and contextual help. Test color-disabled output and source notes at the target sizes. |
| **Days 66–90** | Ship simpler source editing and recovery, a documented plain-text offline path, and a pilot binary release. Use pilot findings to decide whether retention or OPML moves forward. |

**Five highest-priority next actions**

1. Remove read-state mutations from headline cursor movement and test persistence ordering.
2. Preserve the last good feed after a failed refresh and expose its age and delivery route.
3. Render the local filter and make search-to-reader-to-results round-trip reliably.
4. Distinguish pane focus, selected row, and unread state at `80×24`.
5. Run observed catch-up and comparison sessions before committing to a longer archive or more navigation features.

## 9. Keep out of scope

Defer cloud accounts, cross-device sync, remote reader integrations, mobile and web clients, and push alerts. Keep AI summaries, sentiment scores, and automatic event clustering out of the comparison flow. Users can already compare coverage through search, and editorial notes can provide accountable context. Defer nested folders, a theme marketplace, a publisher-adapter framework, and a database migration until the existing workflow produces a concrete need. Spend the first 90 days making the wire fast to scan, reliable to read, and easy to return to.
