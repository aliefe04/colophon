# Changelog

All notable changes to Colophon are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Colophon uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.0] - 2026-12-31

### Added

- Six named reading themes: `nord`, `gruvbox`, `solarized`, `dracula`,
  `catppuccin`, and light `paper`. Each has its own background and accent
  palette and is available in the settings screen.
- Nix flake support. Run `nix run github:aliefe04/colophon` or build with
  `nix build` from a checkout.

## [0.4.0] - 2026-12-30

### Performance

- Large Markdown loading is 41.0% faster. Plain ASCII segments write directly
  into styled lines.
- 1000-book cold shelf scans are 55.4% faster (70.0 ms to 31.2 ms). Changed
  books are read in parallel while cached books stay on the fast path, and
  small EPUB spines are extracted sequentially.
- Warm 1000-book shelf scans are 26.7% faster. Large reader scroll frames are
  75.9% faster, and 500-book shelf search is 49.2% faster with 52.6% less
  memory.
- Cached shelf row and hint styles, ASCII/SGR line-width fast paths, and a
  shared chapter word-count cache keep TUI frames cheap in large libraries
  and long books.

## [0.3.0] - 2026-12-30

### Added

- Books with color or grayscale inline photos now use both reading columns
  when the terminal is wide enough.

### Performance

- Reading layout is built 97.7% faster on large chapters. Row buffers are
  reused, ASCII grapheme clustering has a fast path, and imageless chapters
  skip photo layout work.
- Reader rendering is 56.3% faster. Plain rows and styled selection rows
  reuse cached ANSI sequences instead of rebuilding styles every frame.
- EPUB opening is 66.9% faster. Chapters are extracted in parallel, zip reads
  are preallocated, and text cleanup avoids extra copies.
- Search is 80.3% faster on common terms and 39.7% faster on typographic
  Unicode text, with up to 95% less allocation.
- Cold shelf scans are 41.6% faster and warm scans are 70.3% faster. Unchanged
  indexes are not rewritten and changed books are read once for hashing and
  parsing.
- Memory loading uses 40% less memory. Saving and exporting stream JSON with
  fewer allocations.
- OPDS Atom parsing is 26.5% faster, and line truncation is 96.9% faster.

## [0.2.0] - 2026-12-28

### Added

- Adaptive two-column reading on wide terminals. Each column keeps the
  configured reading width.
- Source tabs on the shelf, PocketBook Cloud, OPDS and sign-in screens. Keys
  `1`, `2`, and `3` jump to a source, and `tab` cycles.
- `mise` install command in the README.

### Fixed

- OPDS entries such as Project Gutenberg books open on `enter` instead of
  opening an author or subject feed.
- PocketBook Cloud reads and saves the reading position through the current
  API.

## [0.1.1] - 2026-12-28

### Fixed

- `go install github.com/aliefe04/colophon/cmd/colophon@latest` now reports its
  release version instead of `dev`.

### Changed

- README hero demo GIF rendered from a real terminal session.
- Release checksums pinned in the Homebrew formula and the AUR PKGBUILD.

## [0.1.0] - 2026-12-28

### Added

- Local library with covers, sorting, and a metadata cache.
- EPUB 2 and EPUB 3, TXT, Markdown, HTML, FB2, and CBZ reading.
- Optional PDF reading through `pdftotext`.
- Table of contents, in-book search, links, and footnotes.
- Bookmarks, highlights, notes, reading history, and reading stats.
- Memory panel and navigation history.
- Selection mode with clipboard copy, Markdown quotes, highlight colours, and
  dictionary lookup through `sdcv`.
- Export of highlights and notes as Markdown, JSON, or Readwise highlights.
- PocketBook Cloud sign-in, library, and reading progress sync.
- KOReader kosync reading progress sync.
- OPDS 1.2 and 2.0 catalog browsing with Project Gutenberg as the default
  catalog.
- Settings for theme, accent, reading mode, margins, spacing, progress display,
  images, key bindings, hyphenation, first-line indent, and chapter page
  breaks.
- `terminal` theme that follows the terminal or Omarchy palette.
- Inline cover images and illustrations, image viewer, and original-image
  opening.
- Terminal title updates and the `colophon title` command for tmux and other
  status bars.
- CLI options for opening files, folders, and standard input.
- Export CLI with Markdown, JSON, and Readwise output.
- `--version` and `--help` flags.
- Linux and macOS builds for amd64 and arm64, with `.deb` and `.rpm` packages,
  checksums, an install script, an AUR PKGBUILD, and a Homebrew formula.

[Unreleased]: https://github.com/aliefe04/colophon/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/aliefe04/colophon/releases/tag/v0.5.0
[0.4.0]: https://github.com/aliefe04/colophon/releases/tag/v0.4.0
[0.3.0]: https://github.com/aliefe04/colophon/releases/tag/v0.3.0
[0.2.0]: https://github.com/aliefe04/colophon/releases/tag/v0.2.0
[0.1.1]: https://github.com/aliefe04/colophon/releases/tag/v0.1.1
[0.1.0]: https://github.com/aliefe04/colophon/releases/tag/v0.1.0
