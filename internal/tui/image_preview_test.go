package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectImageProtocol(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"KITTY_WINDOW_ID": "1"}, "kitty"},
		{map[string]string{"TERM": "xterm-kitty"}, "kitty"},
		{map[string]string{"TERM_PROGRAM": "ghostty"}, "kitty"},
		{map[string]string{"TERM": "xterm-ghostty"}, "kitty"},
		{map[string]string{"TERM_PROGRAM": "iTerm.app"}, "iterm2"},
		{map[string]string{"LC_TERMINAL": "iTerm2"}, "iterm2"},
		{map[string]string{"TERM_PROGRAM": "WezTerm"}, "iterm2"},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, ""},
		{nil, ""},
	}
	for _, tc := range cases {
		got := detectImageProtocol(func(key string) string { return tc.env[key] })
		if got != tc.want {
			t.Errorf("detectImageProtocol(%v) = %q, want %q", tc.env, got, tc.want)
		}
	}
}

func TestImageSequences(t *testing.T) {
	small := []byte("hello")
	seq := kittyImageSequence(small, 10, 5)
	if !strings.HasPrefix(seq, "\x1b_Ga=T,f=100,c=10,r=5,m=0;") || !strings.Contains(seq, "aGVsbG8=") || !strings.HasSuffix(seq, "\x1b\\") {
		t.Errorf("kitty small sequence = %q", seq)
	}
	if strings.Contains(seq, "\n") {
		t.Error("kitty sequence contains newline")
	}

	large := make([]byte, 5000)
	for i := range large {
		large[i] = byte(i % 251)
	}
	bigSeq := kittyImageSequence(large, 8, 4)
	if !strings.HasPrefix(bigSeq, "\x1b_Ga=T,f=100,c=8,r=4,m=1;") {
		t.Errorf("kitty large prefix = %q", bigSeq[:40])
	}
	if !strings.Contains(bigSeq, "\x1b_Gm=0;") {
		t.Error("kitty large sequence missing final chunk")
	}
	if strings.Count(bigSeq, "\x1b_G") != 2 {
		t.Errorf("kitty large chunks = %d, want 2", strings.Count(bigSeq, "\x1b_G"))
	}

	it := iterm2ImageSequence(small, 10, 5)
	wantIt := "\x1b]1337;File=inline=1;width=10;height=5;preserveAspectRatio=1:aGVsbG8=\x07"
	if it != wantIt {
		t.Errorf("iterm2 sequence = %q, want %q", it, wantIt)
	}
}

func TestImagePreviewSequence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.png")
	if err := os.WriteFile(path, []byte("pngdata"), 0o644); err != nil {
		t.Fatal(err)
	}
	getenv := func(k string) string {
		if k == "TERM_PROGRAM" {
			return "iTerm.app"
		}
		return ""
	}
	seq, ok := imagePreviewSequence(path, 20, 8, getenv)
	if !ok || !strings.Contains(seq, "1337;File=inline=1") || !strings.Contains(seq, "cG5nZGF0YQ==") {
		t.Errorf("imagePreviewSequence iterm = %q, %v", seq, ok)
	}
	if _, ok := imagePreviewSequence(path, 20, 8, func(k string) string {
		if k == "TERM_PROGRAM" {
			return "Apple_Terminal"
		}
		return ""
	}); ok {
		t.Error("unsupported terminal should fall back")
	}
	big := filepath.Join(dir, "big.png")
	if err := os.WriteFile(big, make([]byte, 3<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := imagePreviewSequence(big, 20, 8, getenv); ok {
		t.Error("oversized image should fall back to metadata")
	}
}
