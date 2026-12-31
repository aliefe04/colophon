<p align="center">
  <img src="docs/brand/web/colophon-mark-mono-c2820e-180.png" width="104" alt="colophon mark">
</p>

<h1 align="center">colophon</h1>

<p align="center"><strong>A terminal ebook reader with a memory.</strong></p>

<p align="center">
  Read EPUB, Markdown, HTML, FB2, CBZ and more in your terminal.<br>
  Keep bookmarks, highlights and notes. Sync with PocketBook Cloud and KOReader.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-c2820e"></a>
  <img alt="Go 1.26+" src="https://img.shields.io/badge/go-1.26%2B-00add8">
  <img alt="Linux and macOS" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS-1c1917">
</p>

<p align="center">
  <img src="docs/assets/demo.gif" alt="colophon demo: local shelf, reader typography, search, highlight, memory panel and contents" width="860">
</p>

colophon is a calm, keyboard-first reading room for people who live in the
terminal. It is named after the note at the end of a book that records how it
was made: the typeface, the press, the people. This one remembers what you
read, and writes it down where you can find it again.

## Highlights

- **Read any book.** EPUB 2 and 3, TXT, Markdown, HTML, FB2, CBZ comics, and
  PDF through `pdftotext` when poppler is installed.
- **Typography that respects the page.** Bold headings, centred epigraphs,
  indented italic quotations, pull quotes, figure captions, inline italic and
  bold, justified text, optional hyphenation and first-line indentation.
- **Two columns on wide terminals.** The reader sets two reading-width columns
  side by side when the terminal has room.
- **Images in the terminal.** Inline photos and a zoomable viewer through
  Kitty, iTerm2, Sixel or half-block fallbacks.
- **A memory.** Multiple bookmarks, text highlights with colours, notes,
  reading history, reading stats and time left in the chapter.
- **Search and contents.** Table of contents from the EPUB navigation, in-book
  search with match stepping and highlights on the page.
- **Links and footnotes.** Press `enter` on a page with links to open the link
  picker and jump to the footnote or chapter. External links are copied.
- **A local shelf.** Point colophon at folders of books; it scans them, keeps
  titles, authors and covers, and saves your place by file hash.
- **OPDS catalogs.** Browse Project Gutenberg, Calibre-Web, Kavita, Komga or
  any OPDS 1.2/2.0 server and open a book straight from the catalog.
- **Sync that fits your shelf.**
  - PocketBook Cloud: login, cloud library and reading position.
  - KOReader `kosync`: progress sync with your e-reader.
- **Export.** Markdown, JSON, or Readwise.
- **Terminal native.** OSC 52 clipboard copy, `colophon title` for tmux,
  a `terminal` theme that follows your terminal palette (great on Omarchy),
  and mouse support when you want it.
- **Single binary.** No runtime, no daemon, no database. State is plain JSON.

## Install

```sh
# From source
go install github.com/aliefe04/colophon/cmd/colophon@latest

# mise
mise use -g go:github.com/aliefe04/colophon/cmd/colophon@latest

# Nix (flakes)
nix run github:aliefe04/colophon          # run once
nix profile add github:aliefe04/colophon  # install

# Prebuilt binary with checksum verification
curl -fsSL https://raw.githubusercontent.com/aliefe04/colophon/main/install.sh | sh

# macOS
brew install aliefe04/tap/colophon
```

Prebuilt release archives are published for Linux and macOS on amd64 and
arm64, together with `.deb` and `.rpm` packages. Arch Linux users can build
`packaging/aur/PKGBUILD` with `makepkg -si`. The AUR package name is
`colophon-reader-bin` once it is published.

## Quick start

```sh
colophon                    # open your local shelf
colophon ~/Books            # open a folder as the shelf
colophon book.epub          # open one file
cat notes.md | colophon -   # read from standard input
```

At first start colophon shows your local shelf. Press `a` to add a folder of
books. The tabs at the top of every source screen switch between sources:
`1` local shelf, `2` PocketBook Cloud and `3` OPDS catalogs. The active tab is
bracketed. `tab` also cycles the tabs.

The reader keeps your position in `~/.config/colophon/positions/`. Your
bookmarks, highlights and notes live in `~/.local/share/colophon/memory/`.
Both are keyed by the book's content hash, so a file keeps its memory when it
moves or is renamed.

### A reading session

```text
colophon ~/Books        → shelf, pick a book
space                   → turn the page
t                       → jump through the contents
/                       → find a phrase, then ] and [ to step matches
v                       → select text, then h to highlight or n for a note
m                       → open the memory panel, enter to jump back
y                       → copy the passage as Markdown
B                       → drop a bookmark
S                       → settings (themes, typography, sync, images)
```

Full key tables live in [docs/keybindings.md](docs/keybindings.md).

## Reading experience

| Area | What colophon does |
|------|--------------------|
| Typography | Headings, epigraphs, quotations, pull quotes, captions, attribution lines; justified body text; page and scroll modes |
| Options | Hyphenation, first-line indent, chapter page breaks, page overlap, reading margins |
| Images | Inline images and a viewer with zoom and pan, grayscale, captions or hidden modes, open original in system viewer |
| Themes | `auto`, `dark`, `light`, `sepia`, `nord`, `gruvbox`, `solarized`, `dracula`, `catppuccin`, `paper`, and `terminal` (no forced colours, ANSI accents) |
| Navigation | Table of contents, search, chapter stepping, history back (`backspace`), link picker |
| Memory | Bookmarks, coloured highlights, notes, history, reading time and sessions |
| Clipboard | OSC 52 copy of quotes or paragraphs as Markdown or plain text |
| Dictionary | Selected words looked up with `sdcv` when installed |
| Title | Tab/window title shows book, chapter and percent; `colophon title` prints the same for tmux |

Supported formats and parser notes are in [docs/formats.md](docs/formats.md).
PDF needs `pdftotext` (`poppler-utils`); CBR archives are not supported, use
CBZ.

## Memory, export and sync

Bookmarks, highlights, notes and history belong to the book. The memory panel
(`m`) lists them, jumps to them, edits notes, renames bookmarks, changes
highlight colours and deletes entries.

Export from the command line:

```sh
colophon export --format md          > quotes.md
colophon export --format json        > memory.json
colophon export --readwise --token "$READWISE_TOKEN"
colophon export --format md --book <book-id>
```

Sync:

- **PocketBook Cloud** is built in. Sign in from the cloud tab (`2` from the
  shelf, or `tab`). The app renews its session in the background and syncs
  reading positions.
- **KOReader** progress sync uses the public `kosync` protocol:

  ```sh
  colophon kosync --url https://sync.koreader.rocks --user YOU --password PASS
  ```

  Then set the same server and account in KOReader's progress sync plugin.
  Colophon identifies books with the same partial MD5 as KOReader.

Details: [docs/memory.md](docs/memory.md), [docs/sync.md](docs/sync.md).

## Library and catalogs

```sh
colophon catalogs list
colophon catalogs add "Standard Ebooks" https://standardebooks.org/opds
colophon catalogs remove https://standardebooks.org/opds
```

Project Gutenberg is configured out of the box. The OPDS browser (`3` from the
shelf, or `tab`) walks subfeeds, downloads EPUBs into your first library folder
and opens them directly. Pressing `enter` on a book downloads it, even when the
feed also links to author or subject pages.

## Omarchy and Linux desktops

colophon fits Omarchy: it follows the terminal palette with the `terminal`
theme, works over SSH and in tmux, and registers like any TUI:

1. Install: `go install github.com/aliefe04/colophon/cmd/colophon@latest` or build `packaging/aur/PKGBUILD`.
2. Open the Omarchy menu (`Super + Space`) → **Install > TUI**.
3. Name it `colophon`, command `colophon`, pick a window style and an icon.
4. In settings (`S`) choose the `terminal` theme.

See [docs/omarchy.md](docs/omarchy.md) and
[packaging/omarchy/README.md](packaging/omarchy/README.md) for the packaging
recipe and upstream submission path.

## Command-line usage

| Command | Purpose |
|---------|---------|
| `colophon` | Open the local shelf |
| `colophon <file>` | Open one book |
| `colophon <dir>` | Open a shelf at that directory |
| `colophon -` | Read from stdin |
| `colophon title` | Print the last book, chapter and percent |
| `colophon export` | Export memory as Markdown, JSON or to Readwise |
| `colophon kosync` | Configure KOReader progress sync |
| `colophon catalogs` | Manage OPDS catalogs |
| `colophon --version` | Print the version |

See [docs/cli.md](docs/cli.md) for examples and flags.

## How colophon compares

| | colophon | bookokrat | epubworm | epy |
|---|---|---|---|---|
| Language | Go | Rust | C++ | Python |
| EPUB | yes | yes | yes | yes |
| Other formats | TXT, MD, HTML, FB2, CBZ, PDF* | PDF, DJVU | EPUB | MOBI, FB2, AZW3 |
| Inline images | yes | yes | yes | no |
| Search, TOC | yes | yes | search | TOC |
| Bookmarks and highlights | yes | annotations | no | bookmarks |
| Notes and export | Markdown, JSON, Readwise | Markdown | no | no |
| Device sync | PocketBook Cloud, KOReader | no | no | no |
| Local shelf with covers | yes | yes | no | no |
| OPDS browser | yes | no | no | no |

\* PDF needs `pdftotext`.

## Configuration

| Path | Contents |
|------|----------|
| `~/.config/colophon/config.json` | PocketBook Cloud session |
| `~/.config/colophon/preferences.json` | Theme, typography, keys, image and reading options |
| `~/.config/colophon/sync.json` | KOReader sync account |
| `~/.config/colophon/catalogs.json` | OPDS catalogs |
| `~/.config/colophon/positions/` | Reading positions per book |
| `~/.local/share/colophon/memory/` | Bookmarks, highlights, notes, history, stats |
| `~/.local/share/colophon/library/index.json` | Local shelf metadata cache and covers |
| `~/.local/share/colophon/last.json` | Last read book for `colophon title` |

Set `XDG_DATA_HOME` to move the data directory.

## Development

```sh
git clone https://github.com/aliefe04/colophon.git
cd colophon
go test -race ./...
go build -o colophon ./cmd/colophon
```

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md), open an
issue with the templates, or send a pull request with one focused change.
See [CHANGELOG.md](CHANGELOG.md) for release notes.

A raw terminal capture of a real session is in
[docs/assets/reader-demo.ansi](docs/assets/reader-demo.ansi). Replay it with
`cat docs/assets/reader-demo.ansi` in a terminal.

## Honest limits

- PDF text extraction depends on `pdftotext`; layout fidelity varies.
- CBR is not supported. Convert to CBZ.
- Windows is not tested.

## Design and brand

The mark is a lowercase `c` with a terminal cursor in its opening. Brand files
and guidelines live in [docs/brand/](docs/brand/README.md).

## License

MIT. Copyright (c) 2026 Ali Efe Çakıcı.
