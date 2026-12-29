package tui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/aliefe04/colophon/internal/reader"
)

const (
	defaultCellW = 10
	defaultCellH = 20
)

var terminalDarkBackground = true

var (
	launchViewerHook func(cmd *exec.Cmd) error
	trackedTempFiles []string
	tempFilesMu      sync.Mutex
	tempFilesClosed  bool
)

func resetOriginalExports() {
	tempFilesMu.Lock()
	tempFilesClosed = false
	tempFilesMu.Unlock()
}

func createOriginalExport() (*os.File, error) {
	tempFilesMu.Lock()
	defer tempFilesMu.Unlock()
	if tempFilesClosed {
		return nil, fmt.Errorf("reader session has closed")
	}
	file, err := os.CreateTemp("", "colophon-photo-*.png")
	if err != nil {
		return nil, err
	}
	trackedTempFiles = append(trackedTempFiles, file.Name())
	return file, nil
}

func originalSessionClosed() bool {
	tempFilesMu.Lock()
	defer tempFilesMu.Unlock()
	return tempFilesClosed
}

func cleanupTempFiles() {
	tempFilesMu.Lock()
	defer tempFilesMu.Unlock()
	tempFilesClosed = true
	for _, f := range trackedTempFiles {
		_ = os.Remove(f)
	}
	trackedTempFiles = nil
}

func cellSize(cellW, cellH int) (int, int) {
	if cellW <= 0 || cellH <= 0 {
		return defaultCellW, defaultCellH
	}
	return cellW, cellH
}

// calcInlineImageGeometry computes aspect-correct columns and rows for inline placement.
func calcInlineImageGeometry(cols, maxHeight, imgW, imgH int, cellW, cellH int) (dispCols, dispRows int) {
	cols = max(cols, 1)
	if imgW <= 0 || imgH <= 0 {
		return cols, 1
	}
	cellW, cellH = cellSize(cellW, cellH)
	limit := 60
	if maxHeight > 0 {
		limit = min(maxHeight, 60)
	}
	cellAspect := float64(cellW) / float64(cellH)
	targetRows := int(math.Round(float64(cols) * cellAspect * float64(imgH) / float64(imgW)))
	if targetRows > limit {
		dispRows = limit
		wScale := float64(limit) * float64(cellH) * float64(imgW) / (float64(cellW) * float64(imgH))
		dispCols = min(max(int(math.Round(wScale)), 1), cols)
	} else {
		dispRows = max(targetRows, 1)
		dispCols = cols
	}
	return dispCols, dispRows
}

// calcImageRows computes aspect-correct terminal rows for inline image placement.
func calcImageRows(cols, maxHeight, imgW, imgH, cellW, cellH int) int {
	if imgW <= 0 || imgH <= 0 {
		return 1
	}
	_, rows := calcInlineImageGeometry(cols, maxHeight, imgW, imgH, cellW, cellH)
	return rows
}

// photoPlaceholderRows returns the layout rows an embedded photo occupies.
// Picture rows stay blank because Bubble Tea draws the picture over them.
func photoPlaceholderRows(photo reader.EmbeddedImage, width int, options flowOptions) []string {
	if options.imageMode == "hidden" {
		return nil
	}
	caption := cleanBookText(strings.TrimSpace(photo.Alt))
	if caption == "" {
		caption = "Photo"
	}
	captionRow := truncate("["+caption+"] I:view", width)
	if options.imageMode == "captions" {
		return []string{captionRow}
	}
	if photo.Problem != "" || len(photo.Data) == 0 {
		message := photo.Problem
		if message == "" {
			message = "empty photo data"
		}
		rows := wrapText("[Photo unavailable: "+message+"]", width)
		return append(rows, captionRow)
	}
	cellW, cellH := cellSize(options.cellW, options.cellH)
	count := calcImageRows(width, options.imageHeight, photo.Width, photo.Height, cellW, cellH)
	rows := make([]string, count+1)
	blank := strings.Repeat(" ", width)
	for i := range count {
		rows[i] = blank
	}
	rows[count] = captionRow
	return rows
}

type viewerGeometry struct {
	dispCols, dispRows int
	cropCols, cropRows int
	cropX, cropY       int
	cropW, cropH       int
	colPos, rowPos     int
}

func calcViewerGeometry(w, capacity, imgW, imgH, cellW, cellH int, zoom float64, panX, panY int) viewerGeometry {
	if imgW <= 0 || imgH <= 0 {
		return viewerGeometry{dispCols: 1, dispRows: 1, cropCols: 1, cropRows: 1, cropW: 1, cropH: 1, colPos: 1, rowPos: 2}
	}
	cellW, cellH = cellSize(cellW, cellH)
	vpW := float64(w * cellW)
	vpH := float64(capacity * cellH)
	scale := math.Min(vpW/float64(imgW), vpH/float64(imgH)) * zoom
	dispCols := max(int(math.Round(float64(imgW)*scale/float64(cellW))), 1)
	dispRows := max(int(math.Round(float64(imgH)*scale/float64(cellH))), 1)

	cropCols := min(dispCols, w)
	cropRows := min(dispRows, capacity)

	clampedPanX := min(max(panX, 0), max(dispCols-w, 0))
	clampedPanY := min(max(panY, 0), max(dispRows-capacity, 0))

	cropX := int(math.Round(float64(clampedPanX) * float64(imgW) / float64(dispCols)))
	cropY := int(math.Round(float64(clampedPanY) * float64(imgH) / float64(dispRows)))
	cropW := int(math.Round(float64(cropCols) * float64(imgW) / float64(dispCols)))
	cropH := int(math.Round(float64(cropRows) * float64(imgH) / float64(dispRows)))

	cropX = min(max(cropX, 0), imgW-1)
	cropY = min(max(cropY, 0), imgH-1)
	cropW = min(max(cropW, 1), imgW-cropX)
	cropH = min(max(cropH, 1), imgH-cropY)

	rowPos := 2
	colPos := 1
	if cropCols < w {
		colPos = 1 + (w-cropCols)/2
	}
	if cropRows < capacity {
		rowPos = 2 + (capacity-cropRows)/2
	}

	return viewerGeometry{
		dispCols: dispCols,
		dispRows: dispRows,
		cropCols: cropCols,
		cropRows: cropRows,
		cropX:    cropX,
		cropY:    cropY,
		cropW:    cropW,
		cropH:    cropH,
		colPos:   colPos,
		rowPos:   rowPos,
	}
}

func grayscaleImage(src image.Image) image.Image {
	bounds := src.Bounds()
	gray := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			c := color.NRGBAModel.Convert(src.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			v := uint8((299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)) / 1000)
			gray.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: c.A})
		}
	}
	return gray
}

type photoCacheKey struct {
	address imageAddress
	gray    bool
}

type photoCacheEntry struct {
	img image.Image
	err error
}

func (m *readerModel) decodePhoto(address imageAddress, gray bool) (image.Image, error) {
	if m.content == nil || address.chapter < 0 || address.chapter >= len(m.content.Chapters) {
		return nil, fmt.Errorf("image is not in this book")
	}
	ch := m.content.Chapters[address.chapter]
	if address.index < 0 || address.index >= len(ch.Images) {
		return nil, fmt.Errorf("image is not in this book")
	}
	key := photoCacheKey{address: address, gray: gray}
	if m.photoCache != nil {
		if entry, ok := m.photoCache[key]; ok {
			return entry.img, entry.err
		}
	}
	var entry photoCacheEntry
	photo := ch.Images[address.index]
	switch {
	case photo.Problem != "":
		entry.err = fmt.Errorf("%s", photo.Problem)
	case len(photo.Data) == 0:
		entry.err = fmt.Errorf("empty photo data")
	default:
		img, _, err := image.Decode(bytes.NewReader(photo.Data))
		if err != nil {
			entry.err = fmt.Errorf("image cannot be decoded")
		} else if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
			entry.err = fmt.Errorf("image is empty")
		} else {
			if gray {
				img = grayscaleImage(img)
			}
			entry.img = img
		}
	}
	if m.photoCache != nil {
		m.photoCache[key] = entry
	}
	return entry.img, entry.err
}

func (m readerModel) imageKey(address imageAddress, gray bool) string {
	return fmt.Sprintf("%s:%d:%d:%t", m.bookHash, address.chapter, address.index, gray)
}

func (m readerModel) headerRows() int {
	if m.prefs.ShowHeader {
		return 2
	}
	return 0
}

func (m readerModel) footerRowsInView() int {
	if m.prefs.ShowFooter {
		return m.footerRows()
	}
	rows := 0
	if m.statusMsg != "" {
		rows++
	}
	if m.searchMode {
		rows++
	}
	return rows
}

// bodyViewport returns the body area of the reader frame that inline photos
// may cover.
func (m readerModel) bodyViewport() image.Rectangle {
	w, h := termSize(m.width, m.height)
	top := m.headerRows()
	bottom := max(h-m.footerRowsInView(), top)
	return image.Rect(0, top, w, bottom)
}

// viewerViewport returns the body area of the image viewer frame.
func (m readerModel) viewerViewport() image.Rectangle {
	w, h := termSize(m.width, m.height)
	capacity := max(h-4, 1)
	return image.Rect(0, 1, w, min(h, 1+capacity))
}

// viewImages returns the pictures Bubble Tea draws over the reader frame.
func (m readerModel) viewImages() []tea.Image {
	if !m.ready || tooSmall(m.width, m.height) || m.content == nil || len(m.content.Chapters) == 0 {
		return nil
	}
	if m.showImage {
		return m.viewerImages()
	}
	if m.showTOC || m.showHelp {
		return nil
	}
	if m.prefs.ImageMode != "color" && m.prefs.ImageMode != "grayscale" {
		return nil
	}
	m.ensureLayout()
	if m.layout == nil || len(m.layout.rows) == 0 {
		return nil
	}
	cols, column, totalWidth, margin := m.layoutColumns()
	pageSize := m.pageSize()
	promptRows := len(m.promptRows(totalWidth, pageSize))
	contentRows := pageSize - promptRows
	if contentRows <= 0 {
		return nil
	}
	bodyOriginY := m.headerRows() + m.verticalPadding() + promptRows
	start := m.rowIndex()
	end := min(start+cols*contentRows, len(m.layout.rows))
	cellW, cellH := cellSize(m.cellW, m.cellH)
	gray := m.prefs.ImageMode == "grayscale"
	viewport := m.bodyViewport()
	var images []tea.Image
	for i := start; i < end; i++ {
		row := m.layout.rows[i]
		if !row.photo {
			continue
		}
		// Each column draws the photo once, either at its first row or
		// where the visible part continues at the top of the column.
		offset := (i - start) % contentRows
		if row.imageRow != 0 && offset != 0 {
			continue
		}
		photo := m.content.Chapters[row.chapter].Images[row.imageIndex]
		dispCols, totalRows := calcInlineImageGeometry(column, m.prefs.ImageHeight, photo.Width, photo.Height, cellW, cellH)
		if row.imageRow >= totalRows || photo.Problem != "" || len(photo.Data) == 0 {
			continue
		}
		address := imageAddress{row.chapter, row.imageIndex}
		if img, err := m.decodePhoto(address, gray); err == nil && img != nil {
			col := (i - start) / contentRows
			left := margin + col*(column+columnGutterWidth)
			clip := viewport
			if cols > 1 {
				clip = clip.Intersect(image.Rect(left, bodyOriginY, left+column, bodyOriginY+contentRows))
			}
			images = append(images, tea.Image{
				Image:  img,
				Key:    m.imageKey(address, gray),
				X:      left + (column-dispCols)/2,
				Y:      bodyOriginY + offset - row.imageRow,
				Width:  dispCols,
				Height: totalRows,
				Fit:    tea.FitContain,
				Clip:   &clip,
			})
		}
	}
	return images
}

func (m readerModel) viewerImages() []tea.Image {
	addresses := m.availableImages()
	if len(addresses) == 0 {
		return nil
	}
	selection := min(max(m.imageSelection, 0), len(addresses)-1)
	address := addresses[selection]
	photo := m.content.Chapters[address.chapter].Images[address.index]
	if photo.Problem != "" || len(photo.Data) == 0 {
		return nil
	}
	gray := m.prefs.ImageMode == "grayscale"
	img, err := m.decodePhoto(address, gray)
	if err != nil || img == nil {
		return nil
	}
	w, h := termSize(m.width, m.height)
	capacity := max(h-4, 1)
	cw, ch := cellSize(m.cellW, m.cellH)
	geom := calcViewerGeometry(w, capacity, img.Bounds().Dx(), img.Bounds().Dy(), cw, ch, m.imageZoom, m.imagePanX, m.imagePan)
	panX := min(max(m.imagePanX, 0), max(geom.dispCols-w, 0))
	panY := min(max(m.imagePan, 0), max(geom.dispRows-capacity, 0))
	viewport := m.viewerViewport()
	clip := viewport
	return []tea.Image{{
		Image:  img,
		Key:    m.imageKey(address, gray),
		X:      max((w-geom.dispCols)/2, 0) - panX,
		Y:      1 + max((capacity-geom.dispRows)/2, 0) - panY,
		Width:  geom.dispCols,
		Height: geom.dispRows,
		Fit:    tea.FitContain,
		Clip:   &clip,
	}}
}

type imageAddress struct{ chapter, index int }

func (m *readerModel) availableImages() []imageAddress {
	m.ensureLayout()
	return m.layout.addresses
}

func (m *readerModel) openImage() {
	addresses := m.availableImages()
	if len(addresses) == 0 {
		m.setStatus("This book has no embedded images", false)
		return
	}
	selected := 0
	for i, address := range addresses {
		photo := m.content.Chapters[address.chapter].Images[address.index]
		if address.chapter > m.chapterIdx || (address.chapter == m.chapterIdx && photo.LineOffset >= m.lineOffset) {
			selected = i
			break
		}
		selected = i
	}
	m.showImage = true
	m.imageSelection = selected
	m.imageZoom = 1
	m.imagePan = 0
	m.imageNotice = ""
	m.imagePanX = 0
}

func (m *readerModel) clampImagePan() {
	addresses := m.availableImages()
	if len(addresses) == 0 {
		m.imagePan, m.imagePanX = 0, 0
		return
	}
	selection := min(max(m.imageSelection, 0), len(addresses)-1)
	address := addresses[selection]
	photo := m.content.Chapters[address.chapter].Images[address.index]
	if photo.Problem != "" || len(photo.Data) == 0 {
		m.imagePan, m.imagePanX = 0, 0
		return
	}
	img, err := m.decodePhoto(address, m.prefs.ImageMode == "grayscale")
	if err != nil || img == nil {
		m.imagePan, m.imagePanX = 0, 0
		return
	}
	w, h := termSize(m.width, m.height)
	capacity := max(h-4, 1)
	cw, ch := cellSize(m.cellW, m.cellH)
	geom := calcViewerGeometry(w, capacity, img.Bounds().Dx(), img.Bounds().Dy(), cw, ch, m.imageZoom, 0, 0)
	m.imagePan = min(max(m.imagePan, 0), max(geom.dispRows-capacity, 0))
	m.imagePanX = min(max(m.imagePanX, 0), max(geom.dispCols-w, 0))
}

func (m *readerModel) imageView() string {
	w, h := termSize(m.width, m.height)
	addresses := m.availableImages()
	if len(addresses) == 0 {
		return frame(w, h, []string{titleRow(w, "Images", "")}, []string{"No embedded images"}, []string{"esc:reading"})
	}
	selection := min(max(m.imageSelection, 0), len(addresses)-1)
	address := addresses[selection]
	photo := m.content.Chapters[address.chapter].Images[address.index]
	capacity := max(h-4, 1)
	blank := strings.Repeat(" ", w)
	body := make([]string, capacity)
	for i := range body {
		body[i] = blank
	}
	if photo.Problem != "" || len(photo.Data) == 0 {
		message := photo.Problem
		if message == "" {
			message = "empty photo data"
		}
		copy(body, wrapText("Photo unavailable: "+message, max(w-2, 1)))
	} else if img, err := m.decodePhoto(address, m.prefs.ImageMode == "grayscale"); err != nil || img == nil {
		message := "image cannot be decoded"
		if err != nil {
			message = err.Error()
		}
		copy(body, wrapText("Photo unavailable: "+message, max(w-2, 1)))
	}
	caption := cleanBookText(photo.Alt)
	if caption == "" {
		caption = "Photo"
	}
	titleRight := fmt.Sprintf("%d/%d", selection+1, len(addresses))
	if m.protocol == tea.ImageProtocolHalfBlocks {
		titleRight = "[blocks] " + titleRight
	}
	footer := []string{
		truncate("n/p photo · +/- zoom", w),
		truncate("arrows pan · esc read", w),
		truncate("O:open original · 0:fit", w),
	}
	if w <= 25 {
		footer = []string{
			truncate("n/p photo +/- zoom", w),
			truncate("arrows pan esc back", w),
			truncate("O:original 0:fit", w),
		}
	}
	if m.imageNotice != "" {
		footer[len(footer)-1] = truncate(m.imageNotice, w)
	}
	return frame(w, h, []string{titleRow(w, caption, titleRight)}, body, footer)
}

func (m readerModel) handleImageKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "esc", "I":
		m.showImage = false
		return m, nil
	case "ctrl+c":
		m.invalidate()
		return m, tea.Quit
	case "+", "=":
		m.imageZoom = math.Min(m.imageZoom*1.5, 8)
	case "-":
		m.imageZoom = math.Max(m.imageZoom/1.5, 1)
	case "0":
		m.imageZoom = 1
		m.imagePan, m.imagePanX = 0, 0
	case "n", "p":
		delta := 1
		if key == "p" {
			delta = -1
		}
		addresses := m.availableImages()
		m.imageSelection = min(max(m.imageSelection+delta, 0), max(len(addresses)-1, 0))
		m.imagePan, m.imagePanX = 0, 0
	case "down", "j":
		m.imagePan++
	case "up", "k":
		m.imagePan = max(m.imagePan-1, 0)
	case "right", "l":
		m.imagePanX += 2
	case "left", "h":
		m.imagePanX = max(m.imagePanX-2, 0)
	case "o", "O":
		addresses := m.availableImages()
		if len(addresses) > 0 {
			m.imageSelection = min(max(m.imageSelection, 0), len(addresses)-1)
			address := addresses[m.imageSelection]
			photo := m.content.Chapters[address.chapter].Images[address.index]
			m.imageNotice = "Opening original"
			return m, openOriginalPhotoCmd(photo, m.session)
		}
	}
	m.clampImagePan()
	return m, nil
}

func (m *readerModel) locateImage(chapter, index int) {
	m.ensureLayout()
	for i, row := range m.layout.rows {
		if row.photo && row.chapter == chapter && row.imageIndex == index {
			m.setRow(i)
			return
		}
	}
}

type openOriginalResultMsg struct {
	err     error
	session uint64
}

func openOriginalPhoto(photo reader.EmbeddedImage) error {
	if len(photo.Data) == 0 {
		return fmt.Errorf("empty photo data")
	}
	if photo.Problem != "" {
		return fmt.Errorf("%s", photo.Problem)
	}
	tmp, err := createOriginalExport()
	if err != nil {
		return fmt.Errorf("create original image: %w", err)
	}
	name := tmp.Name()
	defer func() {
		_ = tmp.Close()
		if originalSessionClosed() {
			_ = os.Remove(name)
		}
	}()
	if bytes.HasPrefix(photo.Data, []byte("\x89PNG\r\n\x1a\n")) {
		_, err = tmp.Write(photo.Data)
	} else {
		var img image.Image
		img, _, err = image.Decode(bytes.NewReader(photo.Data))
		if err == nil {
			encoder := png.Encoder{CompressionLevel: png.BestSpeed}
			err = encoder.Encode(tmp, img)
		}
	}
	if err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("prepare original image: %w", err)
	}
	if err = tmp.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("finish original image: %w", err)
	}
	if originalSessionClosed() {
		return fmt.Errorf("reader session has closed")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", name)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", name)
	default:
		cmd = exec.Command("xdg-open", name)
	}
	if launchViewerHook != nil {
		return launchViewerHook(cmd)
	}
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("open original image: %w", err)
	}
	return nil
}

func openOriginalPhotoCmd(photo reader.EmbeddedImage, session uint64) tea.Cmd {
	return func() tea.Msg {
		err := openOriginalPhoto(photo)
		return openOriginalResultMsg{err: err, session: session}
	}
}
