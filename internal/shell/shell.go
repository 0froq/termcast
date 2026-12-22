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
# Typing "termcast " opens the inline launcher.
_termcast_space() {
  if [[ "$BUFFER" == "termcast" && "$CURSOR" -eq ${#BUFFER} ]]; then
    BUFFER=""
    zle -I
    command termcast --inline
    zle reset-prompt
  else
    zle self-insert
  fi
}
zle -N termcast-space _termcast_space
bindkey -M emacs ' ' termcast-space
bindkey -M viins ' ' termcast-space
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
