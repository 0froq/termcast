package tui

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"

	"github.com/0froq/termcast/internal/apps"
)

const (
	defaultCellWidth  = 10
	defaultCellHeight = 20
	appIconPixels     = 128
)

// viewImage is an image placement relative to a pane origin, in terminal cells.
type viewImage struct {
	img           image.Image
	x, y          int
	width, height int
}

func (m *Model) setImageCellSize(width, height int) {
	m.imageSupportKnown = true
	m.imageEpoch++
	if width <= 0 || height <= 0 {
		return
	}
	m.cellWidth, m.cellHeight = width, height
	if m.shellSession != nil {
		m.shellSession.cellWidth = width
		m.shellSession.cellHeight = height
	}
}

// imageRowToken returns a zero-width ANSI sequence that differs when the
// image or its placement changes. The preview puts it on the reserved image
// rows so Bubble Tea redraws those rows when the image comes or moves.
func (m *Model) imageRowToken(cand Candidate, width, height int) string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%s|%dx%d|%d|%t", cand.Key, width, height, m.imageEpoch, m.imageSupportKnown)
	n := 1 + int(h.Sum32()%256)
	return "\x1b[" + strings.Repeat("0;", n-1) + "0m"
}

func (m *Model) cellSize() (int, int) {
	if m.cellWidth > 0 && m.cellHeight > 0 {
		return m.cellWidth, m.cellHeight
	}
	return defaultCellWidth, defaultCellHeight
}

// imageRowsForWidth returns the cell rows needed to keep img's aspect ratio
// when it is cols cells wide.
func imageRowsForWidth(img image.Image, cols, cellW, cellH int) int {
	if img == nil || cols <= 0 || cellW <= 0 || cellH <= 0 {
		return 0
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return 0
	}
	rows := int(math.Ceil(float64(cols) * float64(cellW) * float64(b.Dy()) / (float64(cellH) * float64(b.Dx()))))
	if rows < 1 {
		rows = 1
	}
	return rows
}

// squareBox returns a cell box that is square in pixels, no larger than maxW
// columns and maxH rows.
func squareBox(maxW, maxH, cellW, cellH int) (int, int) {
	if maxW <= 0 || maxH <= 0 || cellW <= 0 || cellH <= 0 {
		return 0, 0
	}
	w := minInt(12, maxW)
	h := maxInt(1, int(math.Round(float64(w)*float64(cellW)/float64(cellH))))
	if h > maxH {
		h = maxH
		w = maxInt(1, int(math.Round(float64(h)*float64(cellH)/float64(cellW))))
		if w > maxW {
			w = maxW
		}
	}
	return w, h
}

func (m *Model) clipboardImage(path string) image.Image {
	if path == "" {
		return nil
	}
	if img, ok := m.imageCache[path]; ok {
		return img
	}
	if m.imageMiss[path] {
		return nil
	}
	if m.imageCache == nil {
		m.imageCache = map[string]image.Image{}
		m.imageMiss = map[string]bool{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		m.imageMiss[path] = true
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		m.imageMiss[path] = true
		return nil
	}
	m.imageCache[path] = img
	return img
}

func (m *Model) appIcon(path string) image.Image {
	if path == "" {
		return nil
	}
	if img, ok := m.iconCache[path]; ok {
		return img
	}
	if m.iconMiss[path] {
		return nil
	}
	if m.iconCache == nil {
		m.iconCache = map[string]image.Image{}
		m.iconMiss = map[string]bool{}
	}
	data, err := apps.IconPNG(path, appIconPixels)
	if err != nil {
		m.iconMiss[path] = true
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		m.iconMiss[path] = true
		return nil
	}
	m.iconCache[path] = img
	return img
}
