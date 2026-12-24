package tui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/og"
)

const ogCacheTTL = 10 * time.Minute

type ogPreviewMsg struct {
	seq  int
	url  string
	path string
}

func ogCachePath(dir, rawURL string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(rawURL)))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".img")
}

func (m *Model) cachedOGPath(rawURL string) string {
	if m.ogDir == "" {
		return ""
	}
	path := ogCachePath(m.ogDir, rawURL)
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 || time.Since(info.ModTime()) > ogCacheTTL {
		return ""
	}
	return path
}

func (m *Model) maybeRequestOGPreview() tea.Cmd {
	if m.ogPreviewCancel != nil {
		m.ogPreviewCancel()
		m.ogPreviewCancel = nil
	}
	m.ogPreviewSeq++
	seq := m.ogPreviewSeq
	m.ogLoading = map[string]bool{}
	cand, ok := m.selectedCandidate()
	if !ok || cand.URL == "" {
		return nil
	}
	if m.ogPreviewDone == nil {
		m.ogPreviewDone = map[string]bool{}
	}
	if path := m.cachedOGPath(cand.URL); path != "" {
		m.ogPreviewDone[cand.URL] = true
		m.applyOGImage(cand.URL, path)
		return nil
	}
	if m.ogPreviewDone[cand.URL] {
		return nil
	}
	if m.ogLoading == nil {
		m.ogLoading = map[string]bool{}
	}
	m.ogLoading[cand.URL] = true
	ctx, cancel := context.WithCancel(context.Background())
	m.ogPreviewCancel = cancel
	dir := m.ogDir
	fetch := m.ogFetch
	pageURL := cand.URL
	return func() tea.Msg {
		data, err := fetchOGImage(ctx, pageURL, fetch)
		if err != nil || dir == "" {
			return ogPreviewMsg{seq: seq, url: pageURL}
		}
		path, err := saveOGImage(dir, pageURL, data)
		if err != nil {
			return ogPreviewMsg{seq: seq, url: pageURL}
		}
		return ogPreviewMsg{seq: seq, url: pageURL, path: path}
	}
}

func fetchOGImage(ctx context.Context, pageURL string, fetch func(context.Context, string) ([]byte, error)) ([]byte, error) {
	if fetch != nil {
		return fetch(ctx, pageURL)
	}
	return og.Fetch(ctx, pageURL, nil)
}

func saveOGImage(dir, pageURL string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("empty OG image")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := ogCachePath(dir, pageURL)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (m *Model) handleOGPreview(msg ogPreviewMsg) (tea.Model, tea.Cmd) {
	if msg.seq != m.ogPreviewSeq && msg.path == "" {
		return m, nil
	}
	if msg.seq == m.ogPreviewSeq {
		delete(m.ogLoading, msg.url)
		if m.ogPreviewDone == nil {
			m.ogPreviewDone = map[string]bool{}
		}
		m.ogPreviewDone[msg.url] = true
	}
	if msg.path != "" {
		m.applyOGImage(msg.url, msg.path)
	}
	return m, nil
}

func (m *Model) applyOGImage(rawURL, path string) {
	changed := false
	for i := range m.clipCands {
		if m.clipCands[i].URL == rawURL && m.clipCands[i].ImagePath != path {
			m.clipCands[i].ImagePath = path
			changed = true
		}
	}
	if changed && m.mode == ModeClipboard {
		m.refreshResults()
	}
}
