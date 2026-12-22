package webterm

import (
	"fmt"
	"path/filepath"
	"strings"
)

func shellInvocation(shell, exe, cwd, configPath string) ([]string, error) {
	base := filepath.Base(shell)
	quote := posixQuote
	switch base {
	case "zsh", "bash", "sh":
	case "fish":
		quote = fishQuote
	default:
		return nil, fmt.Errorf("termcast web: unsupported shell %q (supported: zsh, bash, sh, fish)", shell)
	}
	command := "exec env TERM_PROGRAM=iTerm.app " + quote(exe)
	if cwd != "" {
		command += " --cwd " + quote(cwd)
	}
	if configPath != "" {
		command += " --config " + quote(configPath)
	}
	return []string{"-l", "-i", "-c", command}, nil
}

func childEnv(environ []string) []string {
	drop := map[string]bool{
		"TMUX":                   true,
		"TMUX_PANE":              true,
		"STY":                    true,
		"TERM_PROGRAM":           true,
		"TERM_PROGRAM_VERSION":   true,
		"KITTY_WINDOW_ID":        true,
		"LC_TERMINAL":            true,
		"LC_TERMINAL_VERSION":    true,
		"GHOSTTY_QUICK_TERMINAL": true,
		"REX_BLOCK":              true,
		"REX_BIN_DIR":            true,
		"REX_SERVER":             true,
		"REX_SESSION":            true,
	}
	out := make([]string, 0, len(environ)+2)
	hasTerm, hasColor := false, false
	for _, item := range environ {
		key, _, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		if drop[key] {
			continue
		}
		switch key {
		case "TERM":
			out = append(out, "TERM=xterm-256color")
			hasTerm = true
		case "COLORTERM":
			out = append(out, "COLORTERM=truecolor")
			hasColor = true
		default:
			out = append(out, item)
		}
	}
	if !hasTerm {
		out = append(out, "TERM=xterm-256color")
	}
	if !hasColor {
		out = append(out, "COLORTERM=truecolor")
	}
	return out
}

func posixQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func fishQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}
