package tui

import (
	"regexp"
	"strings"
	"testing"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plainText(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func TestWrapTextPrefersWordBreaksOverPlaceholderSlashes(t *testing.T) {
	lines := wrapText(`Hi {argument name="Name"}! Today is {date:2006/01/02}.`, 48)
	if len(lines) != 2 {
		t.Fatalf("lines = %q, want 2 lines", lines)
	}
	if lines[0] != `Hi {argument name="Name"}! Today is` || lines[1] != `{date:2006/01/02}.` {
		t.Fatalf("lines = %q", lines)
	}
}

func TestWrapTextStillBreaksLongPathsAtSlashes(t *testing.T) {
	lines := wrapText("Path: /tmp/termcast-ui-shots/home/Library/Application Support/termcast/clipboard/demo.png", 48)
	if len(lines) < 2 {
		t.Fatalf("lines = %q, want wrapped lines", lines)
	}
	if strings.TrimSpace(lines[0]) == "Path:" {
		t.Fatalf("lines = %q, want slash break inside the path", lines)
	}
	for _, line := range lines {
		if w := visibleWidth(line); w > 48 {
			t.Fatalf("line %q is %d wide, want <= 48", line, w)
		}
	}
}

func TestPreviewMetadataAlignsValuesAndWrapsHangingPath(t *testing.T) {
	m := New(Options{})
	m.results = []Candidate{{
		Key:     "clip:1",
		Title:   "Image 2706×1646",
		Preview: "Dimensions: 2706×1646\nFormat: PNG\nSize: 274.9 KB\nSource: Lody\nCopied: 2026-12-24 11:54\nPath: /Users/oQ/Library/Application Support/termcast/clipboard/be30063094b363c5ed75480a8efcb59c2756270cdd0f05bb55d2e66e2356af43.png",
	}}
	m.selected = 0
	lines, placement := m.renderPreview(48, 20)
	if placement != nil {
		t.Fatal("preview placement != nil, want text only")
	}
	plainLines := strings.Split(plainText(strings.Join(lines, "\n")), "\n")
	for _, line := range plainLines {
		if w := visibleWidth(line); w > 48 {
			t.Fatalf("line %q is %d wide, want <= 48", line, w)
		}
	}
	joined := strings.Join(plainLines, "\n")
	for _, want := range []string{
		"Dimensions: 2706×1646",
		"    Format: PNG",
		"      Size: 274.9 KB",
		"    Source: Lody",
		"    Copied: 2026-12-24 11:54",
		"      Path: /Users/oQ/Library/Application",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("preview missing %q:\n%s", want, joined)
		}
	}
	pathLine := -1
	for i, line := range plainLines {
		if strings.HasPrefix(strings.TrimSpace(line), "Path:") {
			pathLine = i
			break
		}
	}
	if pathLine < 0 || pathLine+1 >= len(plainLines) {
		t.Fatalf("path preview did not wrap:\n%s", joined)
	}
	if !strings.HasPrefix(plainLines[pathLine+1], strings.Repeat(" ", 12)) {
		t.Fatalf("wrapped path line %q lacks 12-space hanging indent", plainLines[pathLine+1])
	}
}

func TestListColumnsFitShortSubtitles(t *testing.T) {
	m := New(Options{})
	m.width, m.height = 118, 34
	m.results = []Candidate{
		{Key: "snippet:a", Title: "Release Checklist", Subtitle: "Pre-flight list before launch"},
		{Key: "snippet:b", Title: "Build Status", Subtitle: "Show the latest local build status"},
		{Key: "currency:x", Title: "100 USD = 710.00 CNY", Subtitle: "Currency  ·  Enter to copy"},
		{Key: "unit:y", Title: "3 cm = 1.18 in", Subtitle: "Unit conversion  ·  Enter to copy"},
		{Key: "clip:z", Title: "Image 1280×720 · PNG · 209.0 KB", Subtitle: "Image · Preview · Dec 21 12:23"},
	}

	plain := plainText(strings.Join(m.renderListLines(67, 10), "\n"))
	for _, want := range []string{
		"Pre-flight list before launch",
		"Show the latest local build status",
		"Currency  ·  Enter to copy",
		"Unit conversion  ·  Enter to copy",
		"Image 1280×720 · PNG · 209.0 KB",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("list missing %q:\n%s", want, plain)
		}
	}
}

func TestActionPanelHighlightsWholeSelectedRow(t *testing.T) {
	m := New(Options{})
	m.width, m.height = 118, 34
	m.actionPanel = true
	m.actionCand = Candidate{
		Key:     "clip:test",
		Title:   "Image 1280×720",
		Actions: []Action{{Label: "Copy"}, {Label: "Paste"}},
	}
	lines, _, _ := m.renderActionPanel(118)

	var selected string
	for _, line := range lines {
		if strings.Contains(plainText(line), "Copy") {
			selected = line
			break
		}
	}
	if selected == "" {
		t.Fatalf("selected action row not found in %q", lines)
	}
	afterCopy := selected[strings.Index(selected, "Copy")+len("Copy"):]
	bgStart := strings.Index(afterCopy, "\x1b[48;2;43;43;43m")
	if bgStart < 0 {
		t.Fatalf("selected row tail is not highlighted: %q", afterCopy)
	}
	tail := afterCopy[bgStart:]
	if !regexp.MustCompile(`\x1b\[48;2;43;43;43m {20,}`).MatchString(tail) {
		t.Fatalf("selected row highlight stops at the label: %q", tail)
	}
}

func visibleWidth(s string) int {
	w := 0
	for _, r := range plainText(s) {
		if r == '\t' {
			continue
		}
		if r >= 0x1100 && (r <= 0x115f || (r >= 0x2e80 && r <= 0xa4cf) || (r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) || (r >= 0xfe30 && r <= 0xfe6f) || (r >= 0xff00 && r <= 0xff60)) {
			w += 2
		} else {
			w++
		}
	}
	return w
}
