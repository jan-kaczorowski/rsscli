# rsscli

`rsscli` is a keyboard-first terminal reader for international politics, economics, and cross-publisher news comparison. Its curated catalog combines wire services, public broadcasters, economic media, and English-language reporting from China and Southeast Asia.

The interface uses a dense headline wire, source tabs, global search, a split article/metadata reader, Tokyo Night colors, and responsive layouts for narrow terminals. Stories and downloaded publisher text are cached locally for offline reading.

<img width="1704" height="1257" alt="Screenshot 2026-11-27 at 19 03 01" src="https://github.com/user-attachments/assets/5e8a9c8d-3cfa-4e68-b10e-1c96dec2c5c6" />


## Install

### Homebrew

```sh
brew tap jan-kaczorowski/rsscli
brew trust --formula jan-kaczorowski/rsscli/rsscli # Required on Homebrew 6+
brew install rsscli
```

Homebrew 6+ requires explicit trust before loading third-party formula code. This formula-scoped trust does not trust other formulae or commands from the tap. The formula builds the tagged Go source; Go is only a build dependency.

### From a source checkout

Go 1.24.3 or newer is required.

```sh
go build -o rsscli .
./rsscli
```

### From a release artifact

Versioned macOS and Linux builds are written to `dist/` by the release build described below. Make the appropriate binary executable, optionally rename it `rsscli`, and place it on your `PATH`.

Verify downloads before installation:

```sh
cd dist
shasum -a 256 -c SHA256SUMS
```

## First session

1. Start with `./rsscli`. Cached stories appear immediately when available; enabled feeds refresh concurrently.
2. Move through headlines with `j`/`k` or the arrow keys. Moving the cursor does **not** mark stories read.
3. Press Enter to read and deliberately mark a story read. In the article view, `j`/`k` scrolls; `h` or Esc returns to headlines.
4. Press `/` to search headlines, summaries, authors, and source labels across loaded stories from every enabled source. Non-title matches include a labeled excerpt explaining the result, with restrained match highlighting in titles and excerpts. Enter opens a result; Esc returns to the same result list and cursor.
5. Press `p` on two or three stories to pin them, then `c` to compare coverage. Inside global search, use `Ctrl-t` and `Ctrl-o` instead so text entry remains unchanged. Wide terminals show two stories side by side; narrow terminals show one at a time. Esc returns to the same search. Press `M` to request publisher text when feed text is insufficient. Extraction is explicit and may be unavailable for paywalled or bot-restricted sites. `o` always opens the original link in your browser.
6. Press `e` to manage sources in the app, or `s` to jump to a source by name, topic, or region.

Run `rsscli --offline` to start without any feed or publisher requests.

## Keyboard reference

| Key | Action |
|---|---|
| `j`/`k`, arrows | Select headlines or scroll the article |
| `h`/`l`, left/right | Move between headlines and article |
| `Tab` / `Shift-Tab` | Cycle source tabs |
| `1` / `2` / `3` | Focus sources, headlines, or article |
| Enter | Deliberately open/read |
| Esc | Close the current layer, return from search, or clear a filter |
| `/` | Global search across loaded stories |
| `:` | Search the command palette by action or shortcut |
| `s` | Quick source jump |
| `v` | Open built-in and custom saved views |
| `b` | Bookmark/remove a story from the reading list |
| `B` | Open the durable reading list |
| `f` | Filter the current headline view |
| `a` | Show all sources |
| `r` | Refresh the selected feed, or all feeds from All |
| `o` | Open the original article; mark read after successful handoff |
| `y` | Copy the original URL without changing read state |
| `p` | Pin/unpin up to three stories for comparison |
| `c` | Compare pinned stories; `h`/`l` switches and `j`/`k` scrolls |
| `M` | Download publisher text |
| `m` | Toggle publisher/feed text after downloading |
| `u` | Toggle read/unread explicitly |
| `i` | Show source perspective notes |
| `[` / `]` | Previous/next story |
| `g` / `G` | Top/bottom |
| `e` | In-app source manager |
| `E` | Edit raw source JSON in `$EDITOR` |
| `?` | Help |
| `q` | Quit |

### Command palette and status

Press `:` to search actions by name, description, or shortcut. The palette also offers offline/online transitions and the local/live diagnostic commands. Status messages occupy a separate line, so footer shortcuts remain visible during refreshes and errors. Offline mode is always indicated in the masthead.

### Reading and interoperability

The reader shows estimated reading time and live scroll progress. `y` copies the original URL without marking the story read. Global search retains five recent queries for the session; `Ctrl-r` cycles them, and queries are not written to disk.

Use `rsscli read FEED N --markdown` to export a story as Markdown through standard output, optionally with `--full` and `--offline`. `rsscli opml export` writes enabled subscriptions as OPML. `rsscli opml import FILE` adds only previously unknown feed URLs, preserves existing sources, and generates collision-free IDs; use `--dry-run` to preview without writing.

### Saved views and reading list

Press `v` for All, Unread, Reading list, Today, China & Southeast Asia, or Business & Economics. In the selector, `Ctrl-s` names and saves the source/filter combination that was active before opening it. Custom views persist in `views.json` beside `read.json`; `Ctrl-d` deletes the selected custom view. Ordinary source switching returns to All.

Press `b` to bookmark a story and `B` to open the reading list. Each bookmark stores its story and source metadata in `bookmarks.json` beside `read.json`, so it survives feed rollover, source removal, and cache eviction. Export it without network access using `rsscli bookmarks`, `rsscli bookmarks --markdown`, or `rsscli bookmarks --urls`.

### Source manager

In the manager, Enter edits, `a` adds, `d` deletes with confirmation, Space enables/disables, and `J`/`K` reorders. Changes are persisted immediately. Only new, newly enabled, or URL-changed endpoints refresh when you leave the manager.

Adding a source requires only a feed URL and name. A stable unique ID is generated automatically. Press `F2` in the form for a custom ID, channel, region, semicolon-separated fallback URLs, delivery description, and source notes. `Ctrl-s` saves from any field; Enter on the last visible field also saves.

## Plain-text and offline commands

```sh
rsscli feeds                         # List enabled feeds
rsscli read bbc-world               # Fetch and list current BBC stories
rsscli read bbc-world 1             # Read the first story
rsscli read bbc-world 1 --full      # Download publisher text
rsscli read bbc-world --offline     # List cached stories without network access
rsscli read bbc-world 1 --offline   # Read cached feed text
rsscli read bbc-world 1 --full --offline
                                     # Read previously downloaded publisher text
rsscli sources                       # Print source configuration path
rsscli edit-sources                  # Open raw source JSON in $EDITOR
```

An offline command fails with a clear error if the requested feed or downloaded article has not been cached.

## Configuration and recovery

The source catalog is stored at the operating system’s user-config location:

- macOS: `~/Library/Application Support/rsscli/sources.json`
- Linux: `${XDG_CONFIG_HOME:-~/.config}/rsscli/sources.json`
- Windows: the Go `os.UserConfigDir` location, typically under `%AppData%/rsscli/sources.json`

Feed content and downloaded publisher text are stored under the user cache directory in `rsscli/`:

- macOS: `~/Library/Caches/rsscli/`
- Linux: `${XDG_CACHE_HOME:-~/.cache}/rsscli/`

Read state is durable and lives beside the source catalog as `read.json`, not in the disposable cache. On first use, an existing cache-level `read.json` is migrated automatically and then removed from the cache. Clearing the cache therefore does not clear read history.

The active feed/article cache is limited to 64 MiB. When the limit is reached, the oldest downloaded articles are evicted first; old feed snapshots are evicted only when feed data alone exceeds the budget. Source configuration, read state, saved views, and bookmarks are never evicted.

All JSON writes use a unique temporary file, file and directory synchronization, and atomic rename. Writes through a store are serialized. If JSON is corrupt, rsscli returns a visible error, preserves the original, and creates a `.corrupt` backup when possible. Subsequent saves refuse to overwrite that original. Run `rsscli doctor` for exact file and backup paths. After quitting rsscli, repair the JSON in place or move the damaged file aside to reset only that data, then run `rsscli doctor` again.

If source JSON is structurally valid but contains invalid settings, repair it with `rsscli edit-sources` or open the path printed by `rsscli sources`. IDs must be unique, every source needs a name and at least one valid HTTP(S) URL, and at least one source must remain enabled.

A failed refresh retains the last successful in-memory or cached feed. The metadata rail reports the delivery route and freshness; stale feeds are marked with `!`.

## Content, provenance, and privacy

Reuters, AP, and Caixin try legacy or official endpoints before labeled Google News fallbacks. Publisher extraction uses readability parsing and never claims completeness when a site supplies only partial text. Some publishers return 401/403 or require subscriptions; rsscli reports the failure and retains feed text rather than bypassing access controls.

Searches, read state, article contents, and configuration remain local. rsscli has no telemetry or background analytics. Network requests occur during startup/manual refreshes and when `M` or browser opening is explicitly requested, except in offline mode.

## Diagnostics, accessibility, and performance

Run local health checks without network access:

```sh
rsscli doctor
```

This validates the source catalog, feed/article caches, durable read history, saved views, and the reading list independently; checks cache and state writability; reports cache usage and its limit; and shows per-feed age and delivery route. Invalid files produce actionable paths, backup locations, and recovery steps, and local health failures return a nonzero exit status. `rsscli doctor --online` additionally performs bounded live feed checks and reports outcome, duration, attempts, item count, and route. Diagnostics never include article text, search queries, or raw feed URLs, and nothing is transmitted by the local checks.

Terminal accessibility can be controlled with environment variables:

| Variable | Effect |
|---|---|
| `NO_COLOR=1` | Disable colors explicitly |
| `RSSCLI_ASCII=1` | Use ASCII selection, status, and rule symbols |
| `RSSCLI_NO_MOTION=1` | Replace animated progress with a static marker |
| `RSSCLI_HIGH_CONTRAST=1` | Use brighter text and stronger selection contrast |

`TERM=dumb` also enables uncolored ASCII output. Article wrapping and truncation preserve Unicode grapheme clusters, including combining characters and joined emoji.

Run the 1,000-story performance baseline with:

```sh
go test -run '^$' -bench . -benchmem ./internal/feed ./internal/ui
```

## Build release artifacts

```sh
./scripts/release.sh 0.7.1
```

The script builds Darwin and Linux ARM64/AMD64 binaries with trimmed paths and creates and verifies `dist/SHA256SUMS`. Smoke-test the native binary and `rsscli read` against a live feed before distribution. Cross-built binaries should also be exercised on their target operating systems before a hosted release.

CI runs formatting, `go vet`, race-enabled tests, and builds on Ubuntu and macOS for pull requests and branch pushes. With a GitHub remote configured, pushing a version tag runs the tests, builds artifacts, smoke-tests the native Linux binary, and publishes a GitHub release:

```sh
git tag -a v0.7.1 -m "rsscli v0.7.1"
git push origin v0.7.1
```

## Development

```sh
gofmt -w main.go internal
go vet ./...
go test ./...
go build -o rsscli .
```

The broader product rationale and validation plan are in [PRODUCT_DEVELOPMENT_PLAN_v1.md](PRODUCT_DEVELOPMENT_PLAN_v1.md).
