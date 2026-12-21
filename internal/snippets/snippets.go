package snippets

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Snippet is one TOML file in the snippets directory.
type Snippet struct {
	Title       string
	Description string
	Keywords    []string
	Content     string
	Path        string
}

type rawSnippet struct {
	Title       string   `toml:"title"`
	Description string   `toml:"description"`
	Keywords    []string `toml:"keywords"`
	Content     string   `toml:"content"`
}

// LoadDir reads every *.toml file in dir as one snippet. A missing directory
// returns no snippets and no error.
func LoadDir(dir string) ([]Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Snippet
	var errs []error
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".toml") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Errorf("snippet %s: %w", path, err))
			continue
		}
		var raw rawSnippet
		if _, err := toml.Decode(string(data), &raw); err != nil {
			errs = append(errs, fmt.Errorf("snippet %s: %w", path, err))
			continue
		}
		if strings.TrimSpace(raw.Content) == "" {
			errs = append(errs, fmt.Errorf("snippet %s: missing content", path))
			continue
		}
		title := strings.TrimSpace(raw.Title)
		if title == "" {
			title = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		}
		out = append(out, Snippet{
			Title:       title,
			Description: strings.TrimSpace(raw.Description),
			Keywords:    raw.Keywords,
			Content:     raw.Content,
			Path:        path,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Title != out[j].Title {
			return out[i].Title < out[j].Title
		}
		return out[i].Path < out[j].Path
	})
	return out, errors.Join(errs...)
}

var tokenRe = regexp.MustCompile(`\{(date|time|datetime)(?::([^}]*))?\}|\{clipboard\}|\{cursor\}|\{argument\s+name=(?:"([^"]*)"|'([^']*)')\}|\{input\}`)

// FindArgs returns the unique interactive placeholder names in order:
// argument names from {argument name="..."} and "input" for {input}.
func FindArgs(content string) []string {
	matches := tokenRe.FindAllStringSubmatch(content, -1)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		full := m[0]
		var name string
		switch {
		case strings.HasPrefix(full, "{argument"):
			name = m[3]
			if name == "" {
				name = m[4]
			}
		case full == "{input}":
			name = "input"
		default:
			continue
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// RenderOptions carries the values needed to expand a snippet template.
type RenderOptions struct {
	Now       time.Time
	Clipboard string
	Args      map[string]string
}

// Render expands template variables. It returns ok=false when an interactive
// argument has no supplied value. {cursor} is removed in copy mode.
func Render(content string, opts RenderOptions) (string, bool) {
	matches := tokenRe.FindAllStringSubmatchIndex(content, -1)
	var b strings.Builder
	pos := 0
	for _, idx := range matches {
		b.WriteString(content[pos:idx[0]])
		token := content[idx[0]:idx[1]]
		sub := func(group int) string {
			si, ei := idx[2*group], idx[2*group+1]
			if si < 0 || ei < 0 {
				return ""
			}
			return content[si:ei]
		}
		switch {
		case strings.HasPrefix(token, "{argument"):
			name := sub(3)
			if name == "" {
				name = sub(4)
			}
			value, ok := opts.Args[name]
			if !ok {
				return "", false
			}
			b.WriteString(value)
		case token == "{input}":
			value, ok := opts.Args["input"]
			if !ok {
				return "", false
			}
			b.WriteString(value)
		case token == "{clipboard}":
			b.WriteString(opts.Clipboard)
		case token == "{cursor}":
			// Cursor markers are dropped in copy mode.
		default:
			key := sub(1)
			layout := sub(2)
			switch key {
			case "date":
				if layout == "" {
					layout = "2006-01-02"
				}
			case "time":
				if layout == "" {
					layout = "15:04"
				}
			case "datetime":
				if layout == "" {
					layout = "2006-01-02 15:04"
				}
			}
			b.WriteString(opts.Now.Format(layout))
		}
		pos = idx[1]
	}
	b.WriteString(content[pos:])
	return b.String(), true
}
