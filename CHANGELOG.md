# Changelog

All notable changes to Colophon are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Colophon uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Books with color or grayscale inline photos now use both reading columns
  when the terminal is wide enough.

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

[Unreleased]: https://github.com/aliefe04/colophon/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/aliefe04/colophon/releases/tag/v0.2.0
[0.1.1]: https://github.com/aliefe04/colophon/releases/tag/v0.1.1
[0.1.0]: https://github.com/aliefe04/colophon/releases/tag/v0.1.0
