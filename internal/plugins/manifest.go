// Package plugins loads termcast Plugin SDK v1 manifests and talks to
// persistent plugin subprocesses over JSON Lines stdio.
package plugins

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0froq/termcast/internal/paths"
)

const (
	ModeRoot   = "root"
	ModePrefix = "prefix"
	ModeBoth   = "both"

	DefaultTimeoutMS = 3000
	MinTimeoutMS     = 100
	MaxTimeoutMS     = 30000
)

var (
	prefixRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	idRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
)

// Manifest describes one plugin declared by a TOML file in a plugin directory.
type Manifest struct {
	ID          string
	Path        string
	Name        string
	Description string
	Command     string
	Args        []string
	Mode        string
	Prefix      string
	Enabled     bool
	TimeoutMS   int
}

type rawManifest struct {
	Name        string   `toml:"name"`
	Description string   `toml:"description"`
	Command     string   `toml:"command"`
	Args        []string `toml:"args"`
	Mode        string   `toml:"mode"`
	Prefix      string   `toml:"prefix"`
	Enabled     *bool    `toml:"enabled"`
	TimeoutMS   int      `toml:"timeout_ms"`
}

// ParseManifest validates a plugin manifest and applies defaults. The plugin
// ID is derived from the manifest filename.
func ParseManifest(path string, data []byte) (Manifest, error) {
	var raw rawManifest
	if _, err := toml.Decode(string(data), &raw); err != nil {
		return Manifest{}, fmt.Errorf("plugin %s: %w", path, err)
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	id := strings.ToLower(strings.TrimSpace(base))
	if !idRe.MatchString(id) {
		return Manifest{}, fmt.Errorf("plugin %s: filename must produce an id matching %s", path, idRe)
	}
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		return Manifest{}, fmt.Errorf("plugin %s: name is required", path)
	}
	command := strings.TrimSpace(raw.Command)
	if command == "" {
		return Manifest{}, fmt.Errorf("plugin %s: command is required", path)
	}
	command, err := paths.Expand(command)
	if err != nil {
		return Manifest{}, fmt.Errorf("plugin %s: command: %w", path, err)
	}
	args := make([]string, 0, len(raw.Args))
	for i, arg := range raw.Args {
		expanded, err := paths.Expand(arg)
		if err != nil {
			return Manifest{}, fmt.Errorf("plugin %s: args[%d]: %w", path, i, err)
		}
		args = append(args, expanded)
	}
	mode := strings.ToLower(strings.TrimSpace(raw.Mode))
	prefix := strings.ToLower(strings.TrimSpace(raw.Prefix))
	if mode == "" {
		if prefix != "" {
			mode = ModePrefix
		} else {
			mode = ModeRoot
		}
	}
	switch mode {
	case ModeRoot:
		if prefix != "" {
			return Manifest{}, fmt.Errorf("plugin %s: prefix requires mode %q or %q", path, ModePrefix, ModeBoth)
		}
	case ModePrefix, ModeBoth:
		if prefix == "" {
			return Manifest{}, fmt.Errorf("plugin %s: mode %q requires a prefix", path, mode)
		}
	default:
		return Manifest{}, fmt.Errorf("plugin %s: mode %q must be root, prefix or both", path, raw.Mode)
	}
	if prefix != "" && !prefixRe.MatchString(prefix) {
		return Manifest{}, fmt.Errorf("plugin %s: prefix %q must match %s", path, prefix, prefixRe)
	}
	timeout := raw.TimeoutMS
	if timeout == 0 {
		timeout = DefaultTimeoutMS
	}
	if timeout < MinTimeoutMS || timeout > MaxTimeoutMS {
		return Manifest{}, fmt.Errorf("plugin %s: timeout_ms must be between %d and %d", path, MinTimeoutMS, MaxTimeoutMS)
	}
	enabled := true
	if raw.Enabled != nil {
		enabled = *raw.Enabled
	}
	return Manifest{
		ID:          id,
		Path:        path,
		Name:        name,
		Description: strings.TrimSpace(raw.Description),
		Command:     command,
		Args:        args,
		Mode:        mode,
		Prefix:      prefix,
		Enabled:     enabled,
		TimeoutMS:   timeout,
	}, nil
}

// ScanDirs loads top-level *.toml manifests from dirs. Missing directories are
// skipped. Invalid manifests are joined into the returned error while valid
// manifests are kept.
func ScanDirs(dirs []string) ([]Manifest, error) {
	var out []Manifest
	var errs []error
	seenIDs := map[string]string{}
	seenPaths := map[string]bool{}
	for _, raw := range dirs {
		dir, err := paths.Expand(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("plugin dir %q: %w", raw, err))
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			errs = append(errs, err)
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".toml") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			if seenPaths[path] {
				continue
			}
			seenPaths[path] = true
			data, err := os.ReadFile(path)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			m, err := ParseManifest(path, data)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if prev, dup := seenIDs[m.ID]; dup {
				errs = append(errs, fmt.Errorf("plugin %s: duplicate id %q (already used by %s)", path, m.ID, prev))
				continue
			}
			seenIDs[m.ID] = path
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Path < out[j].Path
	})
	return out, errors.Join(errs...)
}

// Active returns the enabled manifests in their existing order.
func Active(list []Manifest) []Manifest {
	out := make([]Manifest, 0, len(list))
	for _, m := range list {
		if m.Enabled {
			out = append(out, m)
		}
	}
	return out
}

// SupportsRoot reports whether the plugin contributes results to root search.
func (m Manifest) SupportsRoot() bool {
	return m.Mode == ModeRoot || m.Mode == ModeBoth
}

// SupportsPrefix reports whether the plugin has its own prefix view.
func (m Manifest) SupportsPrefix() bool {
	return (m.Mode == ModePrefix || m.Mode == ModeBoth) && m.Prefix != ""
}
