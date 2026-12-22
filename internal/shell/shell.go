// Package shell manages the optional zsh integration that runs termcast inline
// when the user types a command followed by a space.
package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	beginMarker = "# >>> termcast shell integration >>>"
	endMarker   = "# <<< termcast shell integration <<<"
)

const zshSnippet = `# Managed by termcast shell install. Do not edit by hand.
# Typing "termcast <query>" keeps the zle line active and renders the panel below.

for _termcast_km in emacs viins; do
  if [[ "$(bindkey -M $_termcast_km ' ' 2>/dev/null)" == *termcast-space* ]]; then
    bindkey -M $_termcast_km ' ' self-insert
  fi
done
unfunction _termcast_space 2>/dev/null

typeset -g _termcast_panel_active=0
typeset -g _termcast_panel_query=""
typeset -g _termcast_panel_sel=0

_termcast_panel_clear() {
  (( _termcast_panel_active )) && zle -M ''
  _termcast_panel_active=0
  _termcast_panel_query=""
  _termcast_panel_sel=0
}

_termcast_panel_render() {
  if [[ "$BUFFER" != termcast\ * ]]; then
    _termcast_panel_clear
    return
  fi
  local query=${BUFFER#termcast }
  if [[ "$query" != "$_termcast_panel_query" ]]; then
    _termcast_panel_query=$query
    _termcast_panel_sel=0
  fi
  local width=${COLUMNS:-80}
  local height=$(( LINES - 2 ))
  (( height > 16 )) && height=16
  (( height < 6 )) && height=6
  local out
  out=$(command termcast shell panel --query "$query" --width "$width" --height "$height" --selection "$_termcast_panel_sel" 2>/dev/null) || {
    _termcast_panel_clear
    return
  }
  local meta=${out%%$'\n'*}
  out=${out#*$'\n'}
  [[ "$meta" == <-> ]] && _termcast_panel_sel=$meta
  zle -M "$out"
  _termcast_panel_active=1
}

_termcast_pre_redraw() {
  _termcast_panel_render
}

autoload -Uz add-zle-hook-widget
add-zle-hook-widget line-pre-redraw _termcast_pre_redraw

_termcast_select() {
  if [[ "$BUFFER" == termcast\ * ]] && (( _termcast_panel_active )); then
    _termcast_panel_sel=$(( _termcast_panel_sel + $1 ))
    (( _termcast_panel_sel < 0 )) && _termcast_panel_sel=0
    _termcast_panel_render
    zle -R
    return 0
  fi
  return 1
}

_termcast_up() {
  _termcast_select -1 || zle up-line-or-history
}
zle -N termcast-up _termcast_up

_termcast_down() {
  _termcast_select 1 || zle down-line-or-history
}
zle -N termcast-down _termcast_down

for _termcast_km in emacs viins; do
  bindkey -M $_termcast_km '^[[A' termcast-up
  bindkey -M $_termcast_km '^[[B' termcast-down
  bindkey -M $_termcast_km '^[OA' termcast-up
  bindkey -M $_termcast_km '^[OB' termcast-down
done

_termcast_accept_line() {
  if [[ "$BUFFER" == termcast\ * ]] && (( _termcast_panel_active )); then
    local query=${BUFFER#termcast }
    local out rc
    out=$(command termcast shell run --query "$query" --selection "$_termcast_panel_sel" 2>&1)
    rc=$?
    if (( rc == 0 )); then
      _termcast_panel_clear
      BUFFER=""
      zle reset-prompt
      return 0
    elif (( rc == 3 )); then
      local sel=$_termcast_panel_sel
      _termcast_panel_clear
      zle -I
      command termcast --inline --query "$query" --selection "$sel"
      BUFFER=""
      zle reset-prompt
      return 0
    elif (( rc == 4 )); then
      return 0
    fi
    zle -M "termcast: ${out:-could not run the selected item}"
    return 0
  fi
  zle accept-line
}
zle -N termcast-accept-line _termcast_accept_line
for _termcast_km in emacs viins; do
  bindkey -M $_termcast_km '^M' termcast-accept-line
done

unset _termcast_km
`

// Options configure a Manager. Empty fields use the current shell and home
// directory.
type Options struct {
	Shell       string
	RCPath      string
	SnippetPath string
}

// Manager installs and removes the managed shell integration files.
type Manager struct {
	shell       string
	rcPath      string
	snippetPath string
}

// Status describes the installed shell integration.
type Status struct {
	Shell       string
	RCPath      string
	SnippetPath string
	Installed   bool
}

// New creates a Manager for the detected or configured shell.
func New(opts Options) (*Manager, error) {
	shellName := strings.TrimSpace(opts.Shell)
	if shellName == "" {
		shellName = strings.TrimSpace(os.Getenv("SHELL"))
	}
	if shellName == "" {
		shellName = "zsh"
	}
	shellName = strings.TrimPrefix(filepath.Base(shellName), "-")
	switch shellName {
	case "zsh":
	default:
		return nil, fmt.Errorf("unsupported shell %q (supported: zsh)", shellName)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	rcPath := opts.RCPath
	if rcPath == "" {
		rcPath = filepath.Join(home, ".zshrc")
	}
	snippetPath := opts.SnippetPath
	if snippetPath == "" {
		snippetPath = filepath.Join(home, ".config", "termcast", "shell.zsh")
	}
	return &Manager{shell: shellName, rcPath: rcPath, snippetPath: snippetPath}, nil
}

// RCPath returns the shell startup file that sources the snippet.
func (m *Manager) RCPath() string { return m.rcPath }

// SnippetPath returns the generated shell snippet path.
func (m *Manager) SnippetPath() string { return m.snippetPath }

// Install writes the shell snippet and adds or refreshes its managed block in
// the shell startup file.
func (m *Manager) Install() error {
	if err := os.MkdirAll(filepath.Dir(m.snippetPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(m.snippetPath, []byte(zshSnippet), 0o644); err != nil {
		return err
	}

	data, mode, err := readFileIfExists(m.rcPath)
	if err != nil {
		return err
	}
	block := m.rcBlock()
	updated, err := upsertBlock(string(data), block)
	if err != nil {
		return fmt.Errorf("%s: %w", m.rcPath, err)
	}
	if err := os.MkdirAll(filepath.Dir(m.rcPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(m.rcPath, []byte(updated), mode)
}

// Uninstall removes the managed block from the shell startup file and deletes
// the snippet file.
func (m *Manager) Uninstall() error {
	data, mode, err := readFileIfExists(m.rcPath)
	if err != nil {
		return err
	}
	if len(data) > 0 {
		updated, changed, err := removeBlock(string(data))
		if err != nil {
			return fmt.Errorf("%s: %w", m.rcPath, err)
		}
		if changed {
			if err := os.WriteFile(m.rcPath, []byte(updated), mode); err != nil {
				return err
			}
		}
	}
	if err := os.Remove(m.snippetPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Status reports whether the snippet and startup block are present.
func (m *Manager) Status() (Status, error) {
	st := Status{Shell: m.shell, RCPath: m.rcPath, SnippetPath: m.snippetPath}
	if _, err := os.Stat(m.snippetPath); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return st, err
		}
	} else {
		data, _, err := readFileIfExists(m.rcPath)
		if err != nil {
			return st, err
		}
		st.Installed = hasBlock(string(data))
	}
	return st, nil
}

func (m *Manager) rcBlock() string {
	quoted := shellQuote(m.snippetPath)
	return beginMarker + "\n" +
		"if [[ -r " + quoted + " ]]; then\n" +
		"  source " + quoted + "\n" +
		"fi\n" +
		endMarker
}

func readFileIfExists(path string) ([]byte, os.FileMode, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0o644, nil
	}
	if err != nil {
		return nil, 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	return data, info.Mode().Perm(), nil
}

func upsertBlock(content, block string) (string, error) {
	start := strings.Index(content, beginMarker)
	if start >= 0 {
		relEnd := strings.Index(content[start:], endMarker)
		if relEnd < 0 {
			return "", errors.New("existing termcast block is missing its end marker")
		}
		end := start + relEnd + len(endMarker)
		if end == len(content) {
			return content[:start] + block + "\n", nil
		}
		return content[:start] + block + content[end:], nil
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + block + "\n", nil
}

func removeBlock(content string) (string, bool, error) {
	start := strings.Index(content, beginMarker)
	if start < 0 {
		return content, false, nil
	}
	relEnd := strings.Index(content[start:], endMarker)
	if relEnd < 0 {
		return "", false, errors.New("existing termcast block is missing its end marker")
	}
	end := start + relEnd + len(endMarker)
	if strings.HasPrefix(content[end:], "\n") {
		end++
	}
	return content[:start] + content[end:], true, nil
}

func hasBlock(content string) bool {
	start := strings.Index(content, beginMarker)
	if start < 0 {
		return false
	}
	return strings.Index(content[start:], endMarker) >= 0
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
