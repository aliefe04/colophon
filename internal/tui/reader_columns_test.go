package tui

import (
	"fmt"
	"image"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// splitColumns returns the left and right column text of every rendered row
// that carries the two-column gutter.
func splitColumns(view string) (left, right []string) {
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		plain := strings.TrimLeft(line, " ")
		if i := strings.Index(plain, "│"); i >= 0 {
			left = append(left, strings.TrimRight(plain[:i], " "))
			right = append(right, strings.TrimLeft(plain[i+utf8.RuneLen('│'):], " "))
		}
	}
	return left, right
}

func TestWideTerminalShowsTwoColumns(t *testing.T) {
	m := numberedReader()
	m.width, m.height = 160, 24
	if got := m.columns(); got != 2 {
		t.Fatalf("columns at width 160 = %d, want 2", got)
	}
	view := m.render()
	assertFits(t, view, 160, 24)
	left, right := splitColumns(view)
	if len(left) == 0 {
		t.Fatal("wide terminal rendered no column gutter")
	}
	leftWords := numberedWord.FindAllString(strings.Join(left, " "), -1)
	rightWords := numberedWord.FindAllString(strings.Join(right, " "), -1)
	if len(leftWords) == 0 || len(rightWords) == 0 {
		t.Fatalf("columns are unevenly filled: left %d words, right %d words", len(leftWords), len(rightWords))
	}
	if leftWords[0] != "WORD001" {
		t.Fatalf("left column starts with %q, want WORD001", leftWords[0])
	}
	if rightWords[0] <= leftWords[len(leftWords)-1] {
		t.Fatalf("reading order broke: left ends at %q, right starts at %q", leftWords[len(leftWords)-1], rightWords[0])
	}
}

func TestNarrowTerminalKeepsOneColumn(t *testing.T) {
	m := numberedReader()
	m.width, m.height = 120, 24
	if got := m.columns(); got != 1 {
		t.Fatalf("columns at width 120 = %d, want 1", got)
	}
	view := m.render()
	assertFits(t, view, 120, 24)
	if strings.Contains(ansi.Strip(view), "│") {
		t.Fatal("narrow terminal rendered a column gutter")
	}
}

func TestColumnsFollowReadingWidth(t *testing.T) {
	m := numberedReader()
	m.width, m.height = 160, 24
	m.prefs.ReadingWidth = 100
	if got := m.columns(); got != 1 {
		t.Fatalf("columns at width 160 with reading width 100 = %d, want 1", got)
	}
	m.width = 210
	if got := m.columns(); got != 2 {
		t.Fatalf("columns at width 210 with reading width 100 = %d, want 2", got)
	}
	m.width = 90
	m.prefs.ReadingWidth = 40
	if got := m.columns(); got != 2 {
		t.Fatalf("columns at width 90 with reading width 40 = %d, want 2", got)
	}
}

func TestTwoColumnPageTurnsCoverLongParagraphExactlyOnce(t *testing.T) {
	m := numberedReader()
	m.width, m.height = 160, 24
	var got []string
	seam := false
	for range 100 {
		view := m.render()
		assertFits(t, view, 160, 24)
		left, right := splitColumns(view)
		if len(left) == 0 {
			t.Fatal("page turn left two-column mode")
		}
		ordered := append(append([]string{}, left...), right...)
		for _, line := range ordered {
			got = append(got, numberedWord.FindAllString(line, -1)...)
		}
		seam = seam || strings.Contains(ansi.Strip(view), "CHAPTER_SEAM")
		before := m.rowIndex()
		m.pageDown()
		if before == m.rowIndex() {
			break
		}
	}
	expected := make([]string, 0, 360)
	for i := 1; i <= 360; i++ {
		expected = append(expected, fmt.Sprintf("WORD%03d", i))
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("two-column page turns lost or repeated words: got %d ordered words, want 360", len(got))
	}
	if !seam {
		t.Fatal("two-column page turns did not expose the next chapter")
	}
}

func TestOverlayPhotoInRightColumn(t *testing.T) {
	for _, mode := range []string{"color", "grayscale"} {
		t.Run(mode, func(t *testing.T) {
			m := photoReader(t)
			m.width, m.height = 160, 24
			m.prefs.ImageMode, m.prefs.ImageHeight = mode, 4
			m.prefs.VerticalMargin = 1
			ch := &m.content.Chapters[0]
			ch.Images[0].LineOffset = m.pageSize() + 2
			ch.Lines = make([]string, ch.Images[0].LineOffset+1)
			for i := range ch.Lines {
				ch.Lines[i] = "Text"
			}
			m.layout = nil
			cols, width, _, margin := m.layoutColumns()
			if cols != 2 {
				t.Fatalf("columns with %s photos = %d, want 2", mode, cols)
			}
			view := readerApp(m).View()
			if len(view.Images) != 1 {
				t.Fatalf("got %d photos, want one in the right column", len(view.Images))
			}
			img := view.Images[0]
			left := margin + width + columnGutterWidth
			top := m.headerRows() + m.verticalPadding()
			want := image.Rect(left, top, left+width, top+m.pageSize())
			if img.Clip == nil || *img.Clip != want || img.X != left+(width-img.Width)/2 || img.Y != top+2 {
				t.Errorf("right photo at (%d,%d), clip %v, want centered on row 2 of %v", img.X, img.Y, img.Clip, want)
			}
		})
	}
}

func TestOverlayPhotoLayoutFollowsTerminalWidth(t *testing.T) {
	m := photoReader(t)
	m.width, m.height = 120, 24
	images := m.viewImages()
	if m.columns() != 1 || len(images) != 1 || images[0].Clip == nil || *images[0].Clip != m.bodyViewport() {
		t.Fatal("expected one photo clipped to the body in a narrow terminal")
	}
	m.width = 160
	m.prefs.ImageMode = "captions"
	if m.columns() != 2 || len(m.viewImages()) != 0 {
		t.Fatal("expected two columns with no overlay in captions mode")
	}
}

func TestOverlayPhotoContinuesAcrossGutter(t *testing.T) {
	m := photoReader(t)
	m.width, m.height = 160, 24
	m.prefs.VerticalMargin = 1
	rows := m.pageSize()
	m.prefs.ImageHeight = rows + 3
	images := m.viewImages()
	if len(images) != 2 {
		t.Fatalf("got %d placements for a photo spanning both columns, want 2", len(images))
	}
	left, right := images[0], images[1]
	top := m.headerRows() + m.verticalPadding()
	if left.Key != right.Key || left.Y != top+1 || right.Y != top+1-rows {
		t.Fatalf("photo offsets = %d, %d, want %d, %d", left.Y, right.Y, top+1, top+1-rows)
	}
	if left.Clip == nil || right.Clip == nil || left.Clip.Max.X+columnGutterWidth != right.Clip.Min.X ||
		left.Clip.Max.Y != top+rows || right.Clip.Min.Y != top {
		t.Fatalf("photo clips = %v, %v", left.Clip, right.Clip)
	}
	// Scroll into the photo so only its caption falls in the second column.
	m.scrollDown(4)
	if got := m.viewImages(); len(got) != 1 || got[0].Y != top-3 {
		t.Errorf("expected one scrolled placement, got %+v", got)
	}
}
