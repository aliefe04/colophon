package tui

import (
	"context"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aliefe04/colophon/internal/config"
	"github.com/aliefe04/colophon/internal/kosync"
	"github.com/aliefe04/colophon/internal/memory"
	"github.com/aliefe04/colophon/internal/reader"
)

type readerModel struct {
	content                                  *reader.BookContent
	bookHash, bookTitle                      string
	author, bookPath                         string
	chapterIdx, lineOffset                   int
	withinLineOffset                         int // Source byte offset, independent of terminal width.
	withinLinePart                           int
	startWithinPart                          int
	showImage                                bool
	imageSelection, imagePan, imagePanX      int
	imageZoom                                float64
	imageNotice                              string
	cellW, cellH                             int
	protocol                                 tea.ImageProtocol
	photoCache                               map[photoCacheKey]photoCacheEntry
	prefs                                    config.Preferences
	layout                                   *readerLayout
	pageMode                                 bool
	width, height                            int
	ready                                    bool
	statusMsg                                string
	statusIsError, showHelp                  bool
	helpScroll                               int
	showTOC                                  bool
	tocCursor, tocScroll                     int
	searchMode                               bool
	searchInput, searchQuery                 string
	searchMatches                            []reader.Match
	searchIndex                              int
	cloud                                    *cloudLink
	phase                                    syncPhase
	conflict                                 *nativeProgress
	syncErr                                  error
	startChapter, startLine, startWithinLine int
	startApprox, startExact                  bool
	session, gen                             uint64
	cloudTimeout                             time.Duration
	refreshing                               bool
	cancel                                   context.CancelFunc
	offer                                    *nativeProgress
	note                                     *cloudStatus
	mem                                      *memory.Store
	selActive                                bool
	selAnchorRow, selRow                     int
	selAnchorByte, selByte                   int
	selColor                                 string
	showMemory                               bool
	memCursor, memScroll                     int
	promptOpen                               bool
	promptKind                               string
	promptTargetID                           string
	promptInput                              textinput.Model
	sessionStart, lastTick                   time.Time
	sessionRecorded                          bool
	showLinks                                bool
	links                                    []linkItem
	linkCursor, linkScroll                   int
	showDict                                 bool
	dictWord                                 string
	dictLines                                []string
	dictScroll                               int
	kosync                                   *kosync.Client
	kosyncDoc                                string
	kosyncReady                              bool
	kosyncTried                              bool
	localSavedAt                             time.Time
	kosyncLastPct                            int
}

var readerSessions atomic.Uint64

func newReaderModel(content *reader.BookContent, bookHash, bookTitle string, pos *reader.Position, width, height int) readerModel {
	m := readerModel{content: content, bookHash: bookHash, bookTitle: cleanBookText(bookTitle), pageMode: true, width: width, height: height, ready: width > 0 && height > 0, session: readerSessions.Add(1), cloudTimeout: defaultCloudTimeout, searchIndex: -1, kosyncLastPct: -1, cellW: defaultCellW, cellH: defaultCellH, photoCache: make(map[photoCacheKey]photoCacheEntry)}
	m.prefs = config.DefaultPreferences()
	if store, err := memory.Load(bookHash); err == nil && store != nil {
		m.mem = store
	} else {
		m.mem = &memory.Store{}
	}
	m.selColor = "yellow"
	m.sessionStart, m.lastTick = time.Now(), time.Now()
	m.promptInput = textinput.New()
	styles := m.promptInput.Styles()
	styles.Focused.Prompt = accentStyle
	styles.Blurred.Prompt = accentStyle
	m.promptInput.SetStyles(styles)
	m.promptInput.SetWidth(40)
	if pos != nil && content != nil {
		pos.ApplyMigration(content)
		if pos.ChapterIndex >= 0 && pos.ChapterIndex < len(content.Chapters) {
			m.chapterIdx, m.lineOffset = pos.ChapterIndex, pos.LineOffset
		}
	}
	m.clampLineOffset()
	m.ensureLayout()
	if m.lineOffset == 0 {
		m.goToChapterStart()
	}
	return m
}

func (m *readerModel) currentChapter() *reader.Chapter {
	if m.content != nil && m.chapterIdx >= 0 && m.chapterIdx < len(m.content.Chapters) {
		return &m.content.Chapters[m.chapterIdx]
	}
	return nil
}
func (m *readerModel) chapterVirtualCount() int {
	if ch := m.currentChapter(); ch != nil {
		return ch.RenderedLineCount()
	}
	return 0
}
func (m *readerModel) clampLineOffset() {
	m.lineOffset = min(max(m.lineOffset, 0), max(m.chapterVirtualCount()-1, 0))
}
func (m readerModel) Init() tea.Cmd {
	tick := readerTickCmd(m.bookHash)
	if cmd := m.setupKosync(); cmd != nil {
		return tea.Batch(tick, cmd)
	}
	return tick
}
func (m *readerModel) setStatus(text string, isErr bool) { m.statusMsg, m.statusIsError = text, isErr }
func (m *readerModel) setBookContext(author, path string) {
	m.author, m.bookPath = author, path
}

const columnGutterWidth = 5

// readingColumnWidth returns the configured column width. Zero means 72.
func (m readerModel) readingColumnWidth() int {
	if m.prefs.ReadingWidth > 0 {
		return m.prefs.ReadingWidth
	}
	return 72
}

// layoutColumns returns the visible column count, one column width, the whole
// content width and the left margin. Two reading-width columns appear when the
// terminal has room for both plus the gutter.
func (m readerModel) layoutColumns() (cols, column, content, margin int) {
	w, _ := termSize(m.width, m.height)
	left := min(m.prefs.HorizontalMargin, max((w-16)/2, 0))
	available := max(w-2*left, 1)
	width := m.readingColumnWidth()
	if available >= 2*width+columnGutterWidth {
		content = 2*width + columnGutterWidth
		return 2, width, content, max((w-content)/2, 0)
	}
	column = min(width, available)
	return 1, column, column, max((w-column)/2, 0)
}

func (m readerModel) contentWidth() int { _, _, content, _ := m.layoutColumns(); return content }
func (m readerModel) columnWidth() int  { _, column, _, _ := m.layoutColumns(); return column }
func (m readerModel) columns() int      { cols, _, _, _ := m.layoutColumns(); return cols }
func (m *readerModel) setImageSupport(protocol tea.ImageProtocol, cellW, cellH int) {
	cw, ch := cellSize(cellW, cellH)
	if m.protocol == protocol && m.cellW == cw && m.cellH == ch {
		return
	}
	m.protocol, m.cellW, m.cellH = protocol, cw, ch
	m.layout = nil
}

func (m *readerModel) ensureLayout() {
	w := m.columnWidth()
	cellW, cellH := cellSize(m.cellW, m.cellH)
	pageRows := 0
	if m.pageMode && m.prefs.ChapterPageBreak {
		pageRows = m.textCapacity()
	}
	options := flowOptions{
		lineGap:         m.prefs.LineSpacing,
		paragraphGap:    m.prefs.ParagraphSpacing,
		justify:         m.prefs.Alignment == "justify",
		imageMode:       m.prefs.ImageMode,
		imageHeight:     m.prefs.ImageHeight,
		cellW:           cellW,
		cellH:           cellH,
		search:          m.searchQuery,
		hyphenation:     m.prefs.Hyphenation,
		firstLineIndent: m.prefs.FirstLineIndent,
		pageRows:        pageRows,
	}
	if m.layout == nil || m.layout.content != m.content || m.layout.width != w || m.layout.options != options {
		m.layout = buildReaderLayout(m.content, w, options)
	}
}
func (m *readerModel) rowIndex() int {
	m.ensureLayout()
	return m.layout.index(m.chapterIdx, m.lineOffset, m.withinLineOffset, m.withinLinePart)
}
func (m *readerModel) setRow(index int) {
	m.ensureLayout()
	if len(m.layout.rows) == 0 {
		return
	}
	r := m.layout.rows[min(max(index, 0), len(m.layout.rows)-1)]
	m.chapterIdx, m.lineOffset, m.withinLineOffset = r.chapter, r.line, r.offset
	m.withinLinePart = r.part
}
func (m *readerModel) moveRows(delta int)  { m.setRow(m.rowIndex() + delta) }
func (m *readerModel) scrollDown(rows int) { m.moveRows(max(rows, 0)) }
func (m *readerModel) scrollUp(rows int)   { m.moveRows(-max(rows, 0)) }

// footerRows counts the rows the footer takes: the rule and one or two text
// rows, plus the status row when a status message is shown.
func (m *readerModel) footerRows() int {
	if !m.prefs.ShowFooter {
		return 0
	}
	rows := 2
	if m.bookFooter() {
		rows++
	}
	if m.statusMsg != "" {
		rows++
	}
	return rows
}

func (m *readerModel) bodyRows() int {
	_, h := termSize(m.width, m.height)
	chrome := m.footerRows()
	if m.prefs.ShowHeader {
		chrome += 2
	}
	if (m.statusMsg != "" || m.searchMode) && !m.prefs.ShowFooter {
		chrome++
	}
	if m.statusMsg != "" && m.searchMode && !m.prefs.ShowFooter {
		chrome++
	}
	return max(h-chrome, 1)
}
func (m *readerModel) verticalPadding() int {
	rows := m.bodyRows()
	prompt := len(m.promptRows(m.contentWidth(), rows))
	return min(m.prefs.VerticalMargin, max((rows-prompt-1)/2, 0))
}
func (m *readerModel) pageSize() int { return max(m.bodyRows()-2*m.verticalPadding(), 1) }
func (m *readerModel) textCapacity() int {
	rows := max(m.pageSize()-len(m.promptRows(m.contentWidth(), m.pageSize())), 1)
	return rows * m.columns()
}
func (m *readerModel) pageDown() {
	i, n := m.rowIndex(), m.textCapacity()
	if i+n < len(m.layout.rows) {
		m.setRow(i + max(n-min(m.prefs.PageOverlap, n-1), 1))
	}
}
func (m *readerModel) pageUp() {
	n := m.textCapacity()
	m.moveRows(-max(n-min(m.prefs.PageOverlap, n-1), 1))
}
func (m *readerModel) jumpChapter(direction int) {
	m.ensureLayout()
	if m.content == nil {
		return
	}
	for chapter := m.chapterIdx + direction; chapter >= 0 && chapter < len(m.content.Chapters); chapter += direction {
		if index, ok := m.chapterRow(chapter); ok {
			m.pushHistory()
			m.setRow(index)
			return
		}
	}
}

// chapterRow returns the first row of a chapter, and whether the layout holds
// that chapter at all. A chapter with no rows is skipped by the caller.
func (m *readerModel) chapterRow(chapter int) (int, bool) {
	m.ensureLayout()
	index := m.layout.chapterStart(chapter)
	if index >= 0 && index < len(m.layout.rows) && m.layout.rows[index].chapter == chapter {
		return index, true
	}
	return 0, false
}

// nextChapterRow returns the first row of the next chapter that has rows.
func (m *readerModel) nextChapterRow() (int, bool) {
	if m.content == nil {
		return 0, false
	}
	for chapter := m.chapterIdx + 1; chapter < len(m.content.Chapters); chapter++ {
		if index, ok := m.chapterRow(chapter); ok {
			return index, true
		}
	}
	return 0, false
}

// pagesToNextChapter counts the page turns that are left before the next
// chapter starts, in this terminal layout. The current page counts as the
// first turn, so a chapter that ends on the next page reports one page.
func (m *readerModel) pagesToNextChapter() (int, bool) {
	index, ok := m.nextChapterRow()
	if !ok {
		return 0, false
	}
	capacity := m.textCapacity()
	remaining := index - m.rowIndex()
	if remaining <= 0 {
		return 1, true
	}
	return max((remaining+capacity-1)/capacity, 1), true
}

// chapterCountdownText names the pages before the next chapter.
func (m *readerModel) chapterCountdownText() string {
	pages, ok := m.pagesToNextChapter()
	switch {
	case !ok:
		return "End of book"
	case pages == 1:
		return "1 page to next chapter"
	default:
		return fmt.Sprintf("%d pages to next chapter", pages)
	}
}

func (m *readerModel) nextChapter() { m.jumpChapter(1) }
func (m *readerModel) prevChapter() { m.jumpChapter(-1) }
func (m *readerModel) goToChapterStart() {
	m.ensureLayout()
	m.setRow(m.layout.chapterStart(m.chapterIdx))
}
func (m *readerModel) goToChapterEnd() {
	m.ensureLayout()
	end := m.layout.index(m.chapterIdx, m.chapterVirtualCount(), 0, 0)
	start := m.layout.chapterStart(m.chapterIdx)
	m.setRow(max(start, end-m.textCapacity()+1))
}
func (m *readerModel) percent() int {
	return reader.CalculatePercent(m.content, m.chapterIdx, m.lineOffset)
}
func (m *readerModel) position() *reader.Position {
	return &reader.Position{BookHash: m.bookHash, ChapterIndex: m.chapterIdx, LineOffset: m.lineOffset, Percent: m.percent()}
}

func (m readerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height, m.ready = msg.Width, msg.Height, true
		m.ensureLayout()
		if m.promptOpen {
			w, _ := termSize(m.width, m.height)
			m.promptInput.SetWidth(max(w-6, 10))
		}
	case readerTickMsg:
		return m.onTick(msg)
	case dictMsg:
		return m.onDict(msg)
	case kosyncSetupMsg:
		return m.onKosyncSetup(msg)
	case kosyncFetchMsg:
		return m.onKosyncFetch(msg)
	case kosyncPutMsg:
		return m.onKosyncPut(msg)
	case tea.ImageSupportMsg:
		m.setImageSupport(msg.Protocol, msg.CellWidth, msg.CellHeight)
		return m, nil
	case syncResultMsg:
		return m.onSync(msg)
	case cloudReloadMsg:
		return m.onReload(msg)
	case refreshMsg:
		return m.onRefresh(msg)
	case openOriginalResultMsg:
		if msg.session != m.session {
			return m, nil
		}
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Cannot open image: %v", msg.err), true)
			m.imageNotice = "Cannot open original"
		}
		if msg.err == nil {
			m.imageNotice = "Original opened"
		}
		return m, nil
	case tea.MouseWheelMsg:
		if m.prefs.Mouse && m.phase != phaseSyncing {
			if m.showTOC {
				if msg.Button == tea.MouseWheelDown {
					m.tocMove(1)
				}
				if msg.Button == tea.MouseWheelUp {
					m.tocMove(-1)
				}
				return m, nil
			}
			if m.showHelp {
				if msg.Button == tea.MouseWheelDown {
					m.helpScroll++
				}
				if msg.Button == tea.MouseWheelUp {
					m.helpScroll = max(m.helpScroll-1, 0)
				}
				return m, nil
			}
			if m.showImage {
				if msg.Button == tea.MouseWheelDown {
					return m.handleImageKey("down")
				}
				if msg.Button == tea.MouseWheelUp {
					return m.handleImageKey("up")
				}
				return m, nil
			}
			if m.showLinks {
				if msg.Button == tea.MouseWheelDown {
					m.linkMove(1)
				}
				if msg.Button == tea.MouseWheelUp {
					m.linkMove(-1)
				}
				return m, nil
			}
			if m.showDict {
				if msg.Button == tea.MouseWheelDown {
					m.dictScrollBy(1)
				}
				if msg.Button == tea.MouseWheelUp {
					m.dictScrollBy(-1)
				}
				return m, nil
			}
			if msg.Button == tea.MouseWheelDown {
				if m.pageMode {
					m.pageDown()
				} else {
					m.scrollDown(1)
				}
			}
			if msg.Button == tea.MouseWheelUp {
				if m.pageMode {
					m.pageUp()
				} else {
					m.scrollUp(1)
				}
			}
		}
	case tea.PasteMsg:
		if m.phase == phaseSyncing {
			return m, nil
		}
		if m.promptOpen {
			var cmd tea.Cmd
			m.promptInput, cmd = m.promptInput.Update(msg)
			return m, cmd
		}
		if m.searchMode {
			m.searchInput += printableRunes([]rune(msg.Content))
		}
		return m, nil
	case tea.KeyPressMsg:
		key := msg.String()
		if m.phase == phaseSyncing && key != "ctrl+c" {
			return m, nil
		}
		if key == "ctrl+c" {
			m.finishSession()
			m.invalidate()
			return m, tea.Quit
		}
		if m.promptOpen {
			return m.promptKeyInput(msg)
		}
		if m.showImage {
			return m.handleImageKey(key)
		}
		if m.showTOC {
			return m.tocKey(key)
		}
		if m.showMemory {
			return m.memKey(key)
		}
		if m.showDict {
			return m.dictKey(key)
		}
		if m.showLinks {
			return m.linksKey(key)
		}
		if m.showHelp {
			switch key {
			case "q", "esc", "?":
				m.showHelp = false
			case "down", "j":
				m.helpScroll++
			case "up", "k":
				m.helpScroll = max(m.helpScroll-1, 0)
			case "pgdown", "space":
				m.helpScroll += max(m.height-2, 1)
			case "pgup":
				m.helpScroll = max(m.helpScroll-max(m.height-2, 1), 0)
			case "ctrl+c":
				m.invalidate()
				return m, tea.Quit
			}
			return m, nil
		}
		if m.searchMode {
			return m.searchKey(msg)
		}
		if m.selActive {
			if key == "w" {
				cmd := m.lookupSelection()
				return m, cmd
			}
			return m.selectionKey(key)
		}
		if next, cmd, ok := m.promptKey(key); ok {
			return next, cmd
		}
		nav := m.prefs.NavigationKeys
		switch config.KeyName(key) {
		case nav.NextPage:
			m.pageDown()
			return m, nil
		case nav.PrevPage:
			m.pageUp()
			return m, nil
		case nav.LineDown:
			m.scrollDown(1)
			return m, nil
		case nav.LineUp:
			m.scrollUp(1)
			return m, nil
		}
		if key == "I" {
			m.openImage()
			return m, nil
		}
		switch key {
		case "q":
			return m.leave()
		case "esc":
			if m.searchQuery != "" {
				m.clearSearch()
				return m, nil
			}
			return m.leave()
		case "ctrl+c":
			m.invalidate()
			return m, tea.Quit
		case "?":
			m.showHelp = !m.showHelp
		case "t":
			if m.content != nil {
				m.openTOC()
			}
		case "/":
			if m.content != nil {
				m.searchMode = true
				m.searchInput = m.searchQuery
			}
		case "]":
			m.stepMatch(1)
		case "[":
			m.stepMatch(-1)
		case "C":
			return m.reviewCloud()
		case "m":
			m.openMemory()
		case "v":
			m.startSelection()
		case "enter":
			return m.openLinks()
		case "B":
			m.addBookmark()
		case "y":
			return m.copyTopQuote()
		case "Q":
			return m.copyTopParagraph()
		case "backspace":
			m.historyBack()
		case "down":
			if m.pageMode {
				m.pageDown()
			} else {
				m.scrollDown(1)
			}
		case "up":
			if m.pageMode {
				m.pageUp()
			} else {
				m.scrollUp(1)
			}
		case "d", "pgdown", "f", "right":
			m.pageDown()
		case "u", "pgup", "left":
			m.pageUp()
		case "P":
			m.pageMode = !m.pageMode
		case "n":
			m.nextChapter()
		case "p":
			m.prevChapter()
		case "g":
			m.pushHistory()
			m.goToChapterStart()
		case "G":
			m.pushHistory()
			m.goToChapterEnd()
		}
	}
	return m, nil
}

func (m readerModel) View() tea.View { return tea.NewView(m.render()) }

func (m readerModel) render() string {
	if m.promptOpen {
		return m.promptView()
	}
	return m.renderBase()
}

func (m readerModel) renderBase() string {
	if m.showImage && !tooSmall(m.width, m.height) {
		return m.imageView()
	}
	if m.showTOC && !tooSmall(m.width, m.height) {
		return m.tocView()
	}
	if m.showMemory && !tooSmall(m.width, m.height) {
		return m.memoryView()
	}
	if m.showDict && !tooSmall(m.width, m.height) {
		return m.dictView()
	}
	if m.showLinks && !tooSmall(m.width, m.height) {
		return m.linksView()
	}
	if m.showHelp {
		return m.helpView()
	}
	if !m.ready {
		return mutedStyle.Render("Loading…")
	}
	if tooSmall(m.width, m.height) {
		return tooSmallView(m.width, m.height)
	}
	w, h := m.width, m.height
	if m.content == nil || len(m.content.Chapters) == 0 {
		return frame(w, h, []string{titleRow(w, "PocketBook Reader", "")}, []string{errorStyle.Render("Book has no readable content")}, []string{hintLine(w, keyHint{"q", "back"})})
	}
	m.ensureLayout()
	cols, column, totalWidth, margin := m.layoutColumns()
	rows := m.pageSize()
	prompts := m.promptRows(totalWidth, rows)
	if len(prompts) > rows {
		prompts = prompts[:rows]
	}
	contentRows := rows - len(prompts)
	body := make([]string, 0, rows)
	body = append(body, prompts...)
	start := m.rowIndex()
	gutter := readDim.Render("  │  ")
	for offset := 0; offset < contentRows; offset++ {
		cells := make([]string, cols)
		for c := range cols {
			index := start + c*contentRows + offset
			if index < len(m.layout.rows) {
				cells[c] = m.renderRow(index, column)
			} else {
				cells[c] = strings.Repeat(" ", column)
			}
		}
		body = append(body, strings.Join(cells, gutter))
	}
	for len(body) < rows {
		body = append(body, strings.Repeat(" ", totalWidth))
	}
	padding := m.verticalPadding()
	outer := make([]string, 0, len(body)+2*padding)
	for range padding {
		outer = append(outer, "")
	}
	outer = append(outer, body...)
	for range padding {
		outer = append(outer, "")
	}
	body = outer
	for i := range body {
		body[i] = strings.Repeat(" ", margin) + body[i]
	}
	pct := m.progressText()
	headerRight := pct
	if m.bookFooter() {
		// The book footer shows the page count on its own centred row.
		headerRight = ""
	}
	if !m.prefs.ShowFooter {
		settingsHint := "S:settings"
		withSettings := settingsHint
		if pct != "" {
			withSettings = settingsHint + " · " + pct
		}
		if lipgloss.Width(withSettings)+1 <= w {
			headerRight = withSettings
		}
	}
	if m.prefs.ShowHeader && !m.bookFooter() {
		if n := m.minutesLeftInChapter(); n > 0 {
			leftTime := fmt.Sprintf("%dm left", n)
			if headerRight != "" {
				headerRight += " · " + leftTime
			} else {
				headerRight = leftTime
			}
		}
	}
	headerRight = truncate(headerRight, w)
	title := truncate(m.bookTitle, max(w-lipgloss.Width(headerRight)-1, 0))
	header := readDim.Render(title) + strings.Repeat(" ", max(w-lipgloss.Width(title)-lipgloss.Width(headerRight), 0)) + readDim.Render(headerRight)
	rule := readDim.Render(strings.Repeat("─", w))
	chTitle := ""
	if ch := m.currentChapter(); ch != nil {
		chTitle = cleanBookText(strings.TrimSpace(ch.Title))
	}
	chCount := fmt.Sprintf("Ch %d/%d", m.chapterIdx+1, len(m.content.Chapters))
	mode := "pages"
	if !m.pageMode {
		mode = "scroll"
	}
	cand1 := mode + " · t:contents · /:find · S:settings · ?:help"
	cand2 := mode + " · t:contents · /:find · S:settings"
	cand3 := "S:settings"

	var right string
	switch {
	case lipgloss.Width(chCount)+1+lipgloss.Width(cand1) <= w:
		right = cand1
	case lipgloss.Width(chCount)+1+lipgloss.Width(cand2) <= w:
		right = cand2
	default:
		right = truncate(cand3, max(w-lipgloss.Width(chCount)-1, 0))
	}

	leftRoom := max(w-lipgloss.Width(right)-1, 0)
	var left string
	if chTitle != "" && leftRoom > lipgloss.Width(chCount)+3 {
		titleRoom := leftRoom - lipgloss.Width(chCount) - 3
		left = chCount + " · " + truncate(chTitle, titleRoom)
	} else {
		left = truncate(chCount, leftRoom)
	}

	controls := readDim.Render(left) + strings.Repeat(" ", max(w-lipgloss.Width(left)-lipgloss.Width(right), 0)) + readDim.Render(right)
	var headers, footers []string
	if m.prefs.ShowHeader {
		headers = []string{header, rule}
	}
	if m.prefs.ShowFooter {
		footers = []string{rule}
		if m.statusMsg != "" {
			footers = append(footers, statusRow(w, m.statusMsg, m.statusIsError))
		}
		switch {
		case m.bookFooter():
			footers = append(footers, m.bookRow(w, pct))
			if m.searchMode {
				footers = append(footers, m.searchRow(w))
			} else {
				footers = append(footers, m.bookRow(w, m.chapterCountdownText()))
			}
		case m.searchMode:
			footers = append(footers, m.searchRow(w))
		default:
			footers = append(footers, controls)
		}
	} else {
		if m.statusMsg != "" {
			footers = append(footers, statusRow(w, m.statusMsg, m.statusIsError))
		}
		if m.searchMode {
			footers = append(footers, m.searchRow(w))
		}
	}
	return frame(w, h, headers, body, footers)
}

// renderRow styles one visual row inside a column of the given width.
func (m readerModel) renderRow(index, column int) string {
	r := m.layout.rows[index]
	style := readText
	text := r.text
	indent := ""
	switch {
	case r.title:
		style = readChapter.Align(lipgloss.Center)
		if r.line == 1 {
			style = readDim.Align(lipgloss.Center)
		}
	case r.kind == reader.LineHeading:
		style = readHeading
	case r.kind == reader.LineQuote:
		style = readQuote
		indent = "  "
	case r.kind == reader.LineAttribution:
		style = readCite.Align(lipgloss.Center)
	case r.kind == reader.LineCaption:
		style = readCaption.Align(lipgloss.Center)
	case r.kind == reader.LineEpigraph:
		style = readEpigraph.Align(lipgloss.Center)
	case r.kind == reader.LinePullQuote:
		style = readPullQuote.Align(lipgloss.Center)
	}
	if r.indent > 0 {
		indent = strings.Repeat(" ", r.indent) + indent
	}
	if r.hyphen {
		text += "-"
	}
	marks := m.rowMarks(index, r)
	if !r.photo && (len(r.spans) > 0 || len(r.match) > 0 || len(marks) > 0) {
		text = styledRunsMarked(text, r.spans, r.match, marks, style)
	}
	return style.Width(column).Render(indent + text)
}

func (m readerModel) helpView() string {
	w, h := termSize(m.width, m.height)
	inner := max(w-2, 1)
	var lines []string
	if m.statusMsg != "" {
		lines = append(lines, wrapText(m.statusMsg, inner)...)
	}
	if m.note != nil && m.note.help != "" && m.note.help != m.statusMsg {
		lines = append(lines, wrapText(m.note.help, inner)...)
	}
	lines = append(lines,
		fmt.Sprintf("%s/%s  one displayed row", m.prefs.NavigationKeys.LineDown, m.prefs.NavigationKeys.LineUp),
		fmt.Sprintf("%s/%s  next / previous page", m.prefs.NavigationKeys.NextPage, m.prefs.NavigationKeys.PrevPage),
		"↓/↑   follow page/scroll mode", "←/→ PgUp/PgDn  previous / next page",
		"P  toggle page/scroll mode", "S  persistent settings", "I  photo viewer",
		"n/p g/G  chapter next/previous, start/end", "t  table of contents", "?  toggle help",
		"/  find in the book", "]/[  next / previous match", "esc  clear a search, else leave",
		"C  check Cloud or review a changed position", "q/esc  save, sync, return",
		"o c l enter  conflict: overwrite, load, local, read",
		"r l enter  failed: retry, local, read", "ctrl+c  quit without saving")
	var wrapped []string
	for _, line := range lines {
		wrapped = append(wrapped, wrapText(line, inner)...)
	}
	capacity := max(h-2, 1)
	start := min(max(m.helpScroll, 0), max(len(wrapped)-capacity, 0))
	return frame(w, h, []string{titleRow(w, "Reader help", "")}, wrapped[start:min(start+capacity, len(wrapped))], []string{truncate("↑↓ scroll · ?:back", w)})
}

// openTOC opens the contents list at the current chapter.
func (m *readerModel) openTOC() {
	m.showTOC = true
	m.tocScroll = 0
	m.tocCursor = 0
	for i, entry := range m.content.TOC {
		if entry.Chapter >= m.chapterIdx {
			m.tocCursor = i
			break
		}
	}
}

// tocMove moves the contents cursor by delta entries and keeps it in view.
func (m *readerModel) tocMove(delta int) {
	total := len(m.content.TOC)
	if total == 0 {
		return
	}
	m.tocCursor = min(max(m.tocCursor+delta, 0), total-1)
	m.tocScroll = scrollWindow(m.tocScroll, m.tocCursor, total, m.tocCapacity())
}

func (m *readerModel) tocCapacity() int {
	_, h := termSize(m.width, m.height)
	return max(h-2, 1)
}

// tocKey handles the keys of the open contents list.
func (m readerModel) tocKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "esc", "t":
		m.showTOC = false
	case "down", "j":
		m.tocMove(1)
	case "up", "k":
		m.tocMove(-1)
	case "pgdown":
		m.tocMove(m.tocCapacity())
	case "pgup":
		m.tocMove(-m.tocCapacity())
	case "home", "g":
		m.tocMove(-len(m.content.TOC))
	case "end", "G":
		m.tocMove(len(m.content.TOC))
	case "enter":
		if len(m.content.TOC) > 0 {
			m.jumpTOC(m.tocCursor)
		}
		m.showTOC = false
	case "ctrl+c":
		m.invalidate()
		return m, tea.Quit
	}
	return m, nil
}

// jumpTOC moves to the chapter and body line of one contents entry.
func (m *readerModel) jumpTOC(index int) {
	if m.content == nil || index < 0 || index >= len(m.content.TOC) {
		return
	}
	entry := m.content.TOC[index]
	if entry.Chapter < 0 || entry.Chapter >= len(m.content.Chapters) {
		return
	}
	m.ensureLayout()
	if entry.Line < 0 {
		m.pushHistory()
		m.setRow(m.layout.chapterStart(entry.Chapter))
		return
	}
	line := min(entry.Line, len(m.content.Chapters[entry.Chapter].Lines)-1)
	m.pushHistory()
	m.setRow(m.layout.lineStart(entry.Chapter, m.content.Chapters[entry.Chapter].TitleHeight()+line))
}

// tocView lists the table of contents with the cursor kept in view.
func (m readerModel) tocView() string {
	w, h := termSize(m.width, m.height)
	header := []string{titleRow(w, "Contents", m.bookTitle)}
	if len(m.content.TOC) == 0 {
		return frame(w, h, header,
			[]string{"", mutedStyle.Render("  This book has no table of contents.")},
			[]string{truncate("esc:back", w)})
	}
	capacity := m.tocCapacity()
	start := scrollWindow(m.tocScroll, m.tocCursor, len(m.content.TOC), capacity)
	end := min(start+capacity, len(m.content.TOC))
	body := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		body = append(body, tocRow(m.content.TOC[i], i == m.tocCursor, w))
	}
	footer := truncate("↑↓ choose · enter go · esc:back", w)
	return frame(w, h, header, body, []string{footer})
}

// tocRow renders one contents entry. Deeper entries are indented and dimmed.
func tocRow(entry reader.TOCEntry, selected bool, width int) string {
	title := truncate(strings.Repeat("  ", min(max(entry.Depth, 0), 4))+cleanBookText(entry.Title), max(width-4, 1))
	if selected {
		return selectedMark.Render("› ") + selectedStyle.Width(max(width-2, 1)).Render(title)
	}
	style := textStyle
	if entry.Depth > 0 {
		style = mutedStyle
	}
	return "  " + style.Render(title)
}

// searchKey handles the keys while the search prompt is open.
func (m readerModel) searchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.invalidate()
		return m, tea.Quit
	case "esc", "/":
		m.searchMode = false
		return m, nil
	case "enter":
		m.searchMode = false
		m.runSearch()
		return m, nil
	case "backspace":
		m.searchInput = dropLastRune(m.searchInput)
		return m, nil
	}
	switch {
	case msg.Code == tea.KeySpace || msg.String() == "space":
		m.searchInput += " "
	case msg.Text != "":
		m.searchInput += printableRunes([]rune(msg.Text))
	}
	return m, nil
}

// runSearch finds every match of the typed query and jumps to the first match
// at or after the current passage. An empty query clears the search.
func (m *readerModel) runSearch() {
	query := strings.TrimSpace(m.searchInput)
	if query == "" {
		m.clearSearch()
		return
	}
	m.searchQuery = query
	m.searchMatches = reader.FindMatches(m.content, query)
	m.ensureLayout()
	if len(m.searchMatches) == 0 {
		m.searchIndex = -1
		m.setStatus(fmt.Sprintf("No matches for %q", query), false)
		return
	}
	m.jumpToMatch(m.matchAtOrAfter())
	m.setMatchStatus()
}

// clearSearch removes the query and its highlights.
func (m *readerModel) clearSearch() {
	m.searchInput = ""
	m.searchQuery = ""
	m.searchMatches = nil
	m.searchIndex = -1
	m.ensureLayout()
}

// matchAtOrAfter returns the first match that is not before the current
// passage, or the first match of the book when the search reaches the end.
func (m *readerModel) matchAtOrAfter() int {
	if len(m.searchMatches) == 0 {
		return -1
	}
	for i, match := range m.searchMatches {
		if match.Chapter < m.chapterIdx {
			continue
		}
		if match.Chapter > m.chapterIdx {
			return i
		}
		line := match.Line
		if match.Chapter < len(m.content.Chapters) {
			line += m.content.Chapters[match.Chapter].TitleHeight()
		}
		if line > m.lineOffset || (line == m.lineOffset && match.Start >= m.withinLineOffset) {
			return i
		}
	}
	return 0
}

// jumpToMatch moves the reading position to one match.
func (m *readerModel) jumpToMatch(index int) {
	if m.content == nil || index < 0 || index >= len(m.searchMatches) {
		return
	}
	match := m.searchMatches[index]
	if match.Chapter < 0 || match.Chapter >= len(m.content.Chapters) {
		return
	}
	m.ensureLayout()
	ch := m.content.Chapters[match.Chapter]
	m.setRow(m.layout.lineStart(match.Chapter, ch.TitleHeight()+match.Line))
	m.searchIndex = index
}

// stepMatch moves to the next or previous match of the active search.
func (m *readerModel) stepMatch(delta int) {
	total := len(m.searchMatches)
	if total == 0 {
		if m.searchQuery != "" {
			m.setStatus(fmt.Sprintf("No matches for %q", m.searchQuery), false)
		}
		return
	}
	next := (m.searchIndex + delta) % total
	if next < 0 {
		next += total
	}
	m.pushHistory()
	m.jumpToMatch(next)
	m.setMatchStatus()
}

// setMatchStatus names the current match in the status row.
func (m *readerModel) setMatchStatus() {
	if total := len(m.searchMatches); total > 0 && m.searchIndex >= 0 {
		m.setStatus(fmt.Sprintf("%d of %d matches · ] next · [ previous · esc clears", m.searchIndex+1, total), false)
	}
}

// searchRow is the footer row of the open search prompt.
func (m readerModel) searchRow(width int) string {
	const label = "Find: "
	room := max(width-lipgloss.Width(label)-1, 0)
	row := readDim.Render(label) + readText.Render(fitTail(m.searchInput, room)) + accentStyle.Render("▏")
	hint := "  enter find · esc cancel"
	if lipgloss.Width(row)+lipgloss.Width(hint) <= width {
		row += readDim.Render(hint)
	}
	return fitLine(row, width)
}

// styledRuns renders one row with its inline styles and search matches on top
// of base. Every run carries the base style, so the reset at the end of an
// italic word never drops the colour of the text after it.
func styledRuns(text string, spans, matches []reader.Span, base lipgloss.Style) string {
	return styledRunsMarked(text, spans, matches, nil, base)
}

// styledRunsMarked renders one row with its inline styles, highlight or
// selection backgrounds, and search matches on top of base. Every run carries
// the base style, so the reset at the end of an italic word never drops the
// colour of the text after it.
func styledRunsMarked(text string, spans, matches []reader.Span, marks []rowMark, base lipgloss.Style) string {
	if len(spans) == 0 && len(matches) == 0 && len(marks) == 0 {
		return text
	}
	bounds := []int{0, len(text)}
	for _, span := range spans {
		bounds = append(bounds, min(max(span.Start, 0), len(text)), min(max(span.End, 0), len(text)))
	}
	for _, span := range matches {
		bounds = append(bounds, min(max(span.Start, 0), len(text)), min(max(span.End, 0), len(text)))
	}
	for _, mark := range marks {
		bounds = append(bounds, min(max(mark.Start, 0), len(text)), min(max(mark.End, 0), len(text)))
	}
	slices.Sort(bounds)
	bounds = slices.Compact(bounds)
	var b strings.Builder
	for i := 0; i+1 < len(bounds); i++ {
		start, end := bounds[i], bounds[i+1]
		if start >= end {
			continue
		}
		italic, bold, under, hit := false, false, false, false
		var bg color.Color
		for _, span := range spans {
			if span.Start <= start && end <= span.End {
				italic = italic || span.Italic
				bold = bold || span.Bold
				under = under || span.Under
			}
		}
		for _, span := range matches {
			if span.Start <= start && end <= span.End {
				hit = true
			}
		}
		for _, mark := range marks {
			if mark.Start <= start && end <= mark.End && mark.Bg != nil {
				bg = mark.Bg
			}
		}
		run := base
		if italic {
			run = run.Italic(true)
		}
		if bold {
			run = run.Bold(true)
		}
		if under {
			run = run.Underline(true)
		}
		if hit {
			bg = colorSelection
		}
		if bg != nil {
			run = run.Background(bg)
		}
		b.WriteString(run.Render(text[start:end]))
	}
	return b.String()
}

// bookFooter reports whether the footer shows the two centred book rows
// instead of the control row.
func (m *readerModel) bookFooter() bool {
	return m.prefs.ShowFooter && m.prefs.Progress == "book"
}

// bookRow centres one footer row of the book footer.
func (m readerModel) bookRow(width int, text string) string {
	text = truncate(text, width)
	pad := max((width-lipgloss.Width(text))/2, 0)
	return strings.Repeat(" ", pad) + readDim.Render(text)
}

// pageCount returns the current page and the page count of this terminal
// layout.
func (m *readerModel) pageCount() (int, int) {
	m.ensureLayout()
	capacity := m.textCapacity()
	total := max((len(m.layout.rows)+capacity-1)/capacity, 1)
	return m.rowIndex()/capacity + 1, total
}

func (m *readerModel) progressText() string {
	percent := fmt.Sprintf("%d%%", m.percent())
	page, total := m.pageCount()
	pages := fmt.Sprintf("p%d/%d", page, total)
	switch m.prefs.Progress {
	case "pages":
		return pages
	case "book":
		return fmt.Sprintf("%d / %d", page, total)
	case "both":
		return percent + " · " + pages
	case "none":
		return ""
	default:
		return percent
	}
}

// OpenBookMsg contains parsed content and the last known paragraph positions.
// Origin identifies the screen to return to on cancellation or failure.
type OpenBookMsg struct {
	Content             *reader.BookContent
	BookHash, BookTitle string
	BookAuthor          string
	BookPath            string
	Position            *reader.Position
	PositionErr         error
	PositionSavedAt     time.Time
	Cloud               *resumePoint
	CloudErr            error
	Sync                *cloudLink
	Err                 error
	Origin              screen
}
