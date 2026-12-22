package tui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestImageRowsForWidth(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 90))
	cases := []struct {
		name         string
		img          image.Image
		cols         int
		cellW, cellH int
		want         int
	}{
		{"wide 16:9", img, 40, 10, 20, 12},
		{"small width", img, 1, 10, 20, 1},
		{"narrow cells", img, 40, 10, 10, 23},
		{"nil image", nil, 40, 10, 20, 0},
		{"zero cols", img, 0, 10, 20, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := imageRowsForWidth(tc.img, tc.cols, tc.cellW, tc.cellH); got != tc.want {
				t.Fatalf("imageRowsForWidth = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSquareBox(t *testing.T) {
	cases := []struct {
		name         string
		maxW, maxH   int
		cellW, cellH int
		wantW, wantH int
	}{
		{"default cell", 12, 20, 10, 20, 12, 6},
		{"limited height", 8, 3, 10, 20, 6, 3},
		{"narrow pane", 4, 10, 10, 20, 4, 2},
		{"square cells", 6, 10, 10, 10, 6, 6},
		{"zero box", 0, 10, 10, 20, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, h := squareBox(tc.maxW, tc.maxH, tc.cellW, tc.cellH)
			if w != tc.wantW || h != tc.wantH {
				t.Fatalf("squareBox = %dx%d, want %dx%d", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func writeTestPNG(t *testing.T, width, height int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 30, G: 120, B: 220, A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "image.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRenderPreviewPlacesClipboardImage(t *testing.T) {
	path := writeTestPNG(t, 160, 90)
	m := &Model{
		width: 118, height: 34,
		cellWidth: 10, cellHeight: 20,
		imageSupportKnown: true,
		results:           []Candidate{{Key: "clip:1", Title: "Image", Preview: "Source: Test", ImagePath: path}},
	}
	lines, placement := m.renderPreview(44, 20)
	if len(lines) > 20 {
		t.Fatalf("preview lines = %d, want at most 20", len(lines))
	}
	if placement == nil {
		t.Fatal("expected image placement")
	}
	if placement.img == nil || placement.x != 0 || placement.y != 2 {
		t.Fatalf("placement = %+v", placement)
	}
	if placement.width != 44 || placement.height != 13 {
		t.Fatalf("placement size = %dx%d, want 44x13", placement.width, placement.height)
	}
	if lines[2] == "" {
		t.Fatal("image row should carry the redraw token")
	}
	if m.imageMiss[path] {
		t.Fatal("image should have decoded")
	}
}

func TestRenderMainImageOffsets(t *testing.T) {
	path := writeTestPNG(t, 160, 90)
	wide := &Model{
		width: 118, height: 34,
		cellWidth: 10, cellHeight: 20,
		results: []Candidate{{Key: "clip:1", Title: "Image", Preview: "Source: Test", ImagePath: path}},
	}
	_, images := wide.renderMain(29)
	if len(images) != 1 {
		t.Fatalf("wide images = %d, want 1", len(images))
	}
	if images[0].x != 70 || images[0].y != 2 {
		t.Fatalf("wide placement = (%d,%d), want (70,2)", images[0].x, images[0].y)
	}

	narrow := &Model{
		width: 78, height: 28,
		cellWidth: 10, cellHeight: 20,
		results: []Candidate{{Key: "clip:1", Title: "Image", Preview: "Source: Test", ImagePath: path}},
	}
	_, images = narrow.renderMain(23)
	if len(images) != 1 {
		t.Fatalf("narrow images = %d, want 1", len(images))
	}
	// height 23 -> previewH 9, listH 13, preview origin y=14, content origin +2.
	if images[0].x != 0 || images[0].y != 16 {
		t.Fatalf("narrow placement = (%d,%d), want (0,16)", images[0].x, images[0].y)
	}
}

func TestViewIncludesClipboardImage(t *testing.T) {
	path := writeTestPNG(t, 160, 90)
	m := &Model{
		width: 118, height: 34,
		cellWidth: 10, cellHeight: 20,
		imageSupportKnown: true,
		results:           []Candidate{{Key: "clip:1", Title: "Image", Preview: "Source: Test", ImagePath: path}},
	}
	v := m.View()
	if len(v.Images) != 1 {
		t.Fatalf("view images = %d, want 1", len(v.Images))
	}
	im := v.Images[0]
	if im.X != 70 || im.Y != 5 || im.Width != 48 || im.Height != 14 {
		t.Fatalf("view image = (%d,%d) %dx%d, want (70,5) 48x14", im.X, im.Y, im.Width, im.Height)
	}
}

func TestImageRowTokenChangesWithEpoch(t *testing.T) {
	m := &Model{}
	cand := Candidate{Key: "clip:1"}
	a := m.imageRowToken(cand, 48, 14)
	m.imageEpoch++
	b := m.imageRowToken(cand, 48, 14)
	if a == b {
		t.Fatal("token should change when image epoch changes")
	}
	if lipgloss.Width(a) != 0 || lipgloss.Width(b) != 0 {
		t.Fatalf("token should be zero width, got %q and %q", a, b)
	}
}
