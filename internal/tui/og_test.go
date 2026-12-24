package tui

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func TestClipboardURLCandidateUsesCachedOGImage(t *testing.T) {
	dir := t.TempDir()
	pageURL := "https://example.com/article"
	cachePath := ogCachePath(dir, pageURL)
	if err := os.WriteFile(cachePath, []byte("cached"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &Model{ogDir: dir}
	m.clipItems = []store.ClipboardItem{
		{ID: 1, Kind: "text", Text: pageURL},
		{ID: 2, Kind: "text", Text: "plain text"},
	}
	m.buildClipboardCandidates()
	if len(m.clipCands) != 2 {
		t.Fatalf("clipCands = %d, want 2", len(m.clipCands))
	}
	if m.clipCands[0].URL != pageURL || m.clipCands[0].ImagePath != cachePath {
		t.Fatalf("url candidate = %+v, want URL %q and cached image %q", m.clipCands[0], pageURL, cachePath)
	}
	if m.clipCands[1].URL != "" || m.clipCands[1].ImagePath != "" {
		t.Fatalf("plain candidate = %+v, want no URL or image", m.clipCands[1])
	}
}

func TestClipboardURLIgnoresExpiredOGImage(t *testing.T) {
	dir := t.TempDir()
	pageURL := "https://example.com/old"
	cachePath := ogCachePath(dir, pageURL)
	if err := os.WriteFile(cachePath, []byte("cached"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-11 * time.Minute)
	if err := os.Chtimes(cachePath, old, old); err != nil {
		t.Fatal(err)
	}
	m := &Model{ogDir: dir}
	m.clipItems = []store.ClipboardItem{{ID: 1, Kind: "text", Text: pageURL}}
	m.buildClipboardCandidates()
	if len(m.clipCands) != 1 || m.clipCands[0].URL != pageURL || m.clipCands[0].ImagePath != "" {
		t.Fatalf("expired cache candidate = %+v, want URL without image", m.clipCands)
	}
	if path := m.cachedOGPath(pageURL); path != "" {
		t.Fatalf("cachedOGPath = %q, want expired cache ignored", path)
	}
}

func TestClipboardURLLoadingShowsPreviewIndicator(t *testing.T) {
	pageURL := "https://example.com/loading"
	m := New(Options{Config: config.Default()})
	m.mode = ModeClipboard
	m.results = []Candidate{{Key: "clip:1", Title: pageURL, Preview: pageURL, URL: pageURL}}
	m.selected = 0
	m.ogLoading = map[string]bool{pageURL: true}
	lines, placement := m.renderPreview(40, 12)
	if placement != nil {
		t.Fatal("loading preview placement != nil, want text only")
	}
	if !strings.Contains(strings.Join(lines, "\n"), "Loading OG image") {
		t.Fatalf("loading preview lines = %q, want Loading OG image indicator", lines)
	}
}

func TestClipboardURLFetchesOGImageAsync(t *testing.T) {
	dir := t.TempDir()
	pageURL := "https://example.com/post"
	imageData := testPNGData(t)
	fetched := 0
	m := &Model{
		cfg:           config.Default(),
		ogDir:         dir,
		nowFn:         time.Now,
		usage:         map[string]store.Usage{},
		favorites:     map[string]bool{},
		daemonRunning: true,
		ogFetch: func(ctx context.Context, rawURL string) ([]byte, error) {
			fetched++
			if rawURL != pageURL {
				t.Errorf("ogFetch URL = %q, want %q", rawURL, pageURL)
			}
			return imageData, nil
		},
	}
	m.clipItems = []store.ClipboardItem{{ID: 1, Kind: "text", Text: pageURL, CreatedAt: time.Now(), LastCopiedAt: time.Now()}}
	m.buildClipboardCandidates()
	m.mode = ModeClipboard
	m.rebuildCandidates()
	m.recomputeRanked()

	cmd := m.maybeRequestOGPreview()
	if cmd == nil {
		t.Fatal("maybeRequestOGPreview returned nil for URL candidate")
	}
	if !m.ogLoading[pageURL] {
		t.Fatal("ogLoading not set while OG image is pending")
	}
	msg := cmd()
	if fetched != 1 {
		t.Fatalf("fetched = %d, want 1", fetched)
	}
	m.Update(msg)
	if m.ogLoading[pageURL] {
		t.Fatal("ogLoading still set after OG preview completed")
	}
	if len(m.results) == 0 || m.results[0].ImagePath == "" {
		t.Fatalf("results after OG preview = %+v, want image path", m.results)
	}
	got, err := os.ReadFile(m.results[0].ImagePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, imageData) {
		t.Fatal("cached OG image bytes differ from fetched bytes")
	}
	if cmd := m.maybeRequestOGPreview(); cmd != nil {
		t.Fatal("maybeRequestOGPreview fetched again after preview was done")
	}
}

func testPNGData(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(1, 1, color.RGBA{G: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
