// Package setup installs quick-terminal integration for Ghostty and Rex plus a
// shell shortcut for launching termcast.
package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	startMarker       = "# >>> termcast >>>"
	endMarker         = "# <<< termcast <<<"
	ghosttyKeybind    = "keybind = global:cmd+grave_accent=toggle_quick_terminal"
	rexAction         = "client.quick_terminal.toggle"
	rexDefaultKey     = "cmd+`"
	quickTerminalName = "quick-terminal"
)

// Options configures setup. Zero fields resolve from the environment.
type Options struct {
	Home       string
	Executable string
	Shell      string
	AppsDir    string
	DryRun     bool
}

// Result describes what setup changed for each integration point.
type Result struct {
	DryRun bool

	ShellRC      string
	ShellChanged bool
	ShellNote    string

	GhosttyConfig  string
	GhosttyChanged bool
	GhosttyNote    string

	RexShortcuts string
	RexChanged   bool
	RexNote      string
}

// Run applies the setup changes, or only reports them with DryRun.
func Run(opts Options) (Result, error) {
	home := opts.Home
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return Result{}, err
		}
	}
	exe := opts.Executable
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return Result{}, err
		}
	}
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	shell := opts.Shell
	if shell == "" {
		shell = os.Getenv("SHELL")
	}
	if shell == "" {
		shell = "/bin/zsh"
	}
	appsDir := opts.AppsDir
	if appsDir == "" {
		appsDir = "/Applications"
	}

	res := Result{DryRun: opts.DryRun}

	rcPath, kind, err := shellRCPath(home, shell)
	if err != nil {
		return res, err
	}
	res.ShellRC = rcPath
	if err := applyShell(opts, rcPath, kind, exe, &res); err != nil {
		return res, err
	}

	if err := applyGhostty(opts, home, appsDir, &res); err != nil {
		return res, err
	}

	if err := applyRex(opts, home, appsDir, &res); err != nil {
		return res, err
	}

	return res, nil
}

// Text renders a short report for the CLI.
func (r Result) Text() string {
	var b strings.Builder
	if r.DryRun {
		b.WriteString("termcast setup (dry run)\n")
	} else {
		b.WriteString("termcast setup\n")
	}
	writeLine := func(label, path string, changed bool, note string) {
		if path == "" {
			return
		}
		status := "unchanged"
		if changed {
			if r.DryRun {
				status = "would update"
			} else {
				status = "updated"
			}
		}
		fmt.Fprintf(&b, "  %-8s %s: %s", label, path, status)
		if note != "" {
			fmt.Fprintf(&b, " (%s)", note)
		}
		b.WriteByte('\n')
	}
	writeLine("shell", r.ShellRC, r.ShellChanged, r.ShellNote)
	if r.GhosttyConfig == "" {
		b.WriteString("  ghostty  not detected\n")
	} else {
		writeLine("ghostty", r.GhosttyConfig, r.GhosttyChanged, r.GhosttyNote)
	}
	if r.RexShortcuts == "" {
		b.WriteString("  rex      not detected\n")
	} else {
		writeLine("rex", r.RexShortcuts, r.RexChanged, r.RexNote)
	}
	if r.ShellChanged || r.GhosttyChanged || r.RexChanged {
		b.WriteString("\nRestart Ghostty and Rex to load quick-terminal changes.\n")
	}
	return b.String()
}

func applyShell(opts Options, rcPath, kind, exe string, res *Result) error {
	block, err := shellBlock(kind, exe)
	if err != nil {
		return err
	}
	existing, err := readOptionalFile(rcPath)
	if err != nil {
		return err
	}
	updated, changed, err := upsertManagedBlock(existing, block)
	if err != nil {
		return fmt.Errorf("shell rc %s: %w", rcPath, err)
	}
	res.ShellChanged = changed
	if !changed {
		res.ShellNote = "already configured"
		return nil
	}
	res.ShellNote = "tc alias and quick-terminal hooks"
	if opts.DryRun {
		return nil
	}
	return writeFilePreservingMode(rcPath, []byte(updated))
}

func applyGhostty(opts Options, home, appsDir string, res *Result) error {
	path, detected := ghosttyConfigPath(home, appsDir)
	if !detected {
		return nil
	}
	res.GhosttyConfig = path
	existing, err := readOptionalFile(path)
	if err != nil {
		return err
	}
	if hasGhosttyQuickBind(existing) {
		res.GhosttyNote = "quick terminal keybind already configured"
		return nil
	}
	block := managedBlock(ghosttyKeybind)
	updated, changed, err := upsertManagedBlock(existing, block)
	if err != nil {
		return fmt.Errorf("ghostty config %s: %w", path, err)
	}
	res.GhosttyChanged = changed
	if !changed {
		res.GhosttyNote = "already configured"
		return nil
	}
	res.GhosttyNote = "quick terminal keybind cmd+grave_accent"
	if opts.DryRun {
		return nil
	}
	return writeFilePreservingMode(path, []byte(updated))
}

func applyRex(opts Options, home, appsDir string, res *Result) error {
	path, detected := rexShortcutsPath(home, appsDir)
	if !detected {
		return nil
	}
	res.RexShortcuts = path
	existing, err := readOptionalFile(path)
	if err != nil {
		return err
	}
	doc := map[string]any{}
	if strings.TrimSpace(existing) != "" {
		if err := json.Unmarshal([]byte(existing), &doc); err != nil {
			return fmt.Errorf("rex shortcuts %s: %w", path, err)
		}
	}
	changed, key, err := ensureRexQuickTerminalShortcut(doc)
	if err != nil {
		return fmt.Errorf("rex shortcuts %s: %w", path, err)
	}
	res.RexChanged = changed
	if !changed {
		res.RexNote = "quick terminal shortcut already configured"
		if key != "" {
			res.RexNote += ": " + key
		}
		return nil
	}
	res.RexNote = "quick terminal shortcut " + rexDefaultKey
	if opts.DryRun {
		return nil
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFilePreservingMode(path, data)
}

func shellRCPath(home, shell string) (string, string, error) {
	base := filepath.Base(shell)
	switch base {
	case "zsh":
		if zdot := os.Getenv("ZDOTDIR"); zdot != "" {
			return filepath.Join(zdot, ".zshrc"), base, nil
		}
		return filepath.Join(home, ".zshrc"), base, nil
	case "bash":
		return filepath.Join(home, ".bashrc"), base, nil
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish"), base, nil
	default:
		return "", "", fmt.Errorf("unsupported shell %q; supported shells are zsh, bash and fish", shell)
	}
}

func shellBlock(kind, exe string) (string, error) {
	switch kind {
	case "zsh", "bash":
		quotedExe := posixQuote(exe)
		aliasCmd := posixDoubleQuote(exe) + ` --cwd "$PWD"`
		runCmd := quotedExe + ` --cwd "$PWD"`
		body := strings.Join([]string{
			"alias tc=" + posixQuote(aliasCmd),
			`if [ -n "$GHOSTTY_QUICK_TERMINAL" ]; then`,
			"  " + runCmd,
			"  exit",
			"fi",
			`if [ -n "$REX_BLOCK" ] && [ -n "$REX_BIN_DIR" ] && [ -x "$REX_BIN_DIR/rex" ]; then`,
			`  if "$REX_BIN_DIR/rex" session inspect --json 2>/dev/null | grep '"label"[[:space:]]*:[[:space:]]*"` + quickTerminalName + `"' >/dev/null; then`,
			"    " + runCmd,
			"    exit",
			"  fi",
			"fi",
		}, "\n")
		return managedBlock(body), nil
	case "fish":
		quotedExe := fishQuote(exe)
		aliasCmd := fishQuote(exe) + " --cwd $PWD"
		runCmd := quotedExe + ` --cwd "$PWD"`
		body := strings.Join([]string{
			"alias tc " + fishQuote(aliasCmd),
			`if test -n "$GHOSTTY_QUICK_TERMINAL"`,
			"    " + runCmd,
			"    exit",
			"end",
			`if test -n "$REX_BLOCK"; and test -n "$REX_BIN_DIR"; and test -x "$REX_BIN_DIR/rex"`,
			`    if "$REX_BIN_DIR/rex" session inspect --json 2>/dev/null | string match -q '*"label": "` + quickTerminalName + `"*'`,
			"        " + runCmd,
			"        exit",
			"    end",
			"end",
		}, "\n")
		return managedBlock(body), nil
	default:
		return "", fmt.Errorf("unsupported shell %q", kind)
	}
}

func ghosttyConfigPath(home, appsDir string) (string, bool) {
	xdg := os.Getenv("XDG_CONFIG_HOME")
	candidates := []string{}
	if xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, "ghostty", "config"))
	}
	candidates = append(candidates,
		filepath.Join(home, ".config", "ghostty", "config"),
		filepath.Join(home, "Library", "Application Support", "com.mitchellh.ghostty", "config"),
	)
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
	}
	if info, err := os.Stat(filepath.Join(appsDir, "Ghostty.app")); err == nil && info.IsDir() {
		if xdg != "" {
			return filepath.Join(xdg, "ghostty", "config"), true
		}
		return filepath.Join(home, ".config", "ghostty", "config"), true
	}
	return "", false
}

func rexShortcutsPath(home, appsDir string) (string, bool) {
	path := filepath.Join(home, "Library", "Application Support", "com.superlogical.rex", "Shortcuts", "shortcuts.json")
	initFile := filepath.Join(home, ".config", "rex", "init.lua")
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return path, true
	}
	if info, err := os.Stat(initFile); err == nil && !info.IsDir() {
		return path, true
	}
	if info, err := os.Stat(filepath.Join(appsDir, "Rex.app")); err == nil && info.IsDir() {
		return path, true
	}
	return "", false
}

func hasGhosttyQuickBind(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(trimmed, "toggle_quick_terminal") {
			return true
		}
	}
	return false
}

func ensureRexQuickTerminalShortcut(doc map[string]any) (changed bool, existingKey string, err error) {
	layer, ok := doc["layer"].(map[string]any)
	if !ok {
		if raw, exists := doc["layer"]; exists && raw != nil {
			return false, "", errors.New("layer must be an object")
		}
		layer = map[string]any{}
		doc["layer"] = layer
	}
	bindings, ok := layer["bindings"].([]any)
	if !ok {
		if raw, exists := layer["bindings"]; exists && raw != nil {
			return false, "", errors.New("layer.bindings must be an array")
		}
		bindings = []any{}
	}
	for _, raw := range bindings {
		binding, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		action, _ := binding["action"].(string)
		if action != rexAction {
			continue
		}
		if keys, ok := binding["keys"].([]any); ok && len(keys) > 0 {
			if s, ok := keys[0].(string); ok {
				return false, s, nil
			}
			return false, "", nil
		}
	}
	bindings = append(bindings, map[string]any{
		"action": rexAction,
		"keys":   []any{rexDefaultKey},
		"source": "settings",
	})
	layer["bindings"] = bindings
	if _, ok := layer["name"].(string); !ok {
		layer["name"] = "settings"
	}
	if _, ok := layer["removals"]; !ok {
		layer["removals"] = []any{}
	}
	doc["layer"] = layer
	if _, ok := doc["version"]; !ok {
		doc["version"] = 1
	}
	if _, ok := doc["migrations"]; !ok {
		doc["migrations"] = []any{}
	}
	return true, "", nil
}

func managedBlock(body string) string {
	return startMarker + "\n" + body + "\n" + endMarker
}

func upsertManagedBlock(content, block string) (string, bool, error) {
	lines := []string{}
	if content != "" {
		trimmed := strings.TrimSuffix(content, "\n")
		if trimmed != "" {
			lines = strings.Split(trimmed, "\n")
		}
	}
	start, end := -1, -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == startMarker {
			if start >= 0 {
				return "", false, errors.New("duplicate start marker")
			}
			start = i
		}
		if trimmed == endMarker && start >= 0 {
			end = i
			break
		}
	}
	if (start >= 0) != (end >= 0) {
		return "", false, errors.New("unterminated termcast block")
	}
	blockLines := strings.Split(block, "\n")
	var out []string
	if start >= 0 {
		out = append(out, lines[:start]...)
		out = append(out, blockLines...)
		out = append(out, lines[end+1:]...)
	} else {
		out = append(out, lines...)
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, blockLines...)
	}
	result := strings.Join(out, "\n")
	if result != "" {
		result += "\n"
	}
	return result, result != content, nil
}

func readOptionalFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

func writeFilePreservingMode(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}

func posixQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func posixDoubleQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(s) + `"`
}

func fishQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}
