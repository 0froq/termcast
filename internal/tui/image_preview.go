package tui

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

const maxInlineImageBytes = 2 << 20

// detectImageProtocol picks the inline-image escape protocol the current
// terminal supports, or an empty string for the plain metadata fallback.
func detectImageProtocol(getenv func(string) string) string {
	if getenv == nil {
		return ""
	}
	if getenv("KITTY_WINDOW_ID") != "" {
		return "kitty"
	}
	term := strings.ToLower(getenv("TERM"))
	if strings.Contains(term, "kitty") || strings.Contains(term, "ghostty") {
		return "kitty"
	}
	tp := strings.ToLower(getenv("TERM_PROGRAM"))
	switch tp {
	case "ghostty":
		return "kitty"
	case "iterm.app", "iterm2", "wezterm":
		return "iterm2"
	}
	if strings.EqualFold(getenv("LC_TERMINAL"), "iTerm2") {
		return "iterm2"
	}
	return ""
}

// kittyImageSequence builds a chunked Kitty graphics protocol command that
// transmits a PNG and displays it in cols x rows cells.
func kittyImageSequence(png []byte, cols, rows int) string {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	encoded := base64.StdEncoding.EncodeToString(png)
	var b strings.Builder
	const chunkSize = 4096
	first := true
	for len(encoded) > 0 {
		n := len(encoded)
		if n > chunkSize {
			n = chunkSize
		}
		chunk := encoded[:n]
		encoded = encoded[n:]
		more := 0
		if len(encoded) > 0 {
			more = 1
		}
		b.WriteString("\x1b_G")
		if first {
			fmt.Fprintf(&b, "a=T,f=100,c=%d,r=%d,m=%d;", cols, rows, more)
			first = false
		} else {
			fmt.Fprintf(&b, "m=%d;", more)
		}
		b.WriteString(chunk)
		b.WriteString("\x1b\\")
	}
	return b.String()
}

// iterm2ImageSequence builds an iTerm2/WezTerm inline image escape sequence.
func iterm2ImageSequence(png []byte, cols, rows int) string {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	return fmt.Sprintf("\x1b]1337;File=inline=1;width=%d;height=%d;preserveAspectRatio=1:%s\x07",
		cols, rows, base64.StdEncoding.EncodeToString(png))
}

func imagePreviewSequence(path string, cols, rows int, getenv func(string) string) (string, bool) {
	if path == "" {
		return "", false
	}
	proto := detectImageProtocol(getenv)
	if proto == "" {
		return "", false
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() <= 0 || info.Size() > maxInlineImageBytes {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	switch proto {
	case "kitty":
		return kittyImageSequence(data, cols, rows), true
	case "iterm2":
		return iterm2ImageSequence(data, cols, rows), true
	}
	return "", false
}
