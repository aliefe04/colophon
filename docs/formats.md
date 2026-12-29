# Formats

Colophon detects the book format from the file extension. It also inspects
file contents when the extension is missing or unknown.

| Format | Extensions | Notes |
|--------|------------|-------|
| EPUB 2, EPUB 3 | `.epub` | Chapters, table of contents, inline images, links, footnotes, and cover image |
| Plain text | `.txt` | Reflows to the terminal width |
| Markdown | `.md`, `.markdown` | Headings, paragraphs, emphasis, lists, and quotes |
| HTML | `.html`, `.htm`, `.xhtml` | Headings, paragraphs, emphasis, and links |
| FictionBook 2 | `.fb2` | Chapters, sections, and inline images |
| Comic Book ZIP | `.cbz` | Page images from the archive, in reading order |
| PDF (optional) | `.pdf` | Text extraction only, through `pdftotext` |

## PDF support

PDF reading is optional. Colophon calls `pdftotext` from Poppler to extract
text from each page. Install Poppler first:

```sh
# Debian and Ubuntu
sudo apt install poppler-utils

# Arch Linux
sudo pacman -S poppler

# Fedora
sudo dnf install poppler-utils

# macOS with Homebrew
brew install poppler
```

PDF text extraction has limits:

- Colophon reads text only. Images and complex layouts are not shown.
- Scanned PDFs without a text layer produce no readable text.
- Each file has a 60 second extraction timeout.

If `pdftotext` is missing, Colophon shows an error that names the missing tool.

## Unsupported formats

- `.cbr` (RAR comic archives) is not supported. Convert the file to `.cbz` or
  extract its images and build a ZIP archive.
- DRM-encrypted EPUB and MOBI files are not supported.
- The reader does not include a MOBI, AZW3, or DjVu parser.

## Compression and images

CBZ files are ZIP archives of images. The archive extension must be `.cbz`.
Colophon reads image entries in natural filename order.

Images need a terminal with a graphics backend that Colophon supports. When
inline images are not available, Colophon shows a caption or a placeholder
based on the image settings. Open Settings with `S` to change the image mode
and inline height.

On wide terminals, the reader shows inline photos in the same two columns
as the text. A photo that reaches the bottom of the left column continues
at the top of the right column. Its caption follows the last row of the photo.
