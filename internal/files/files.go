package files

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/paths"
)

// File is one file search result with its metadata.
type File struct {
	Path    string
	Name    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

// Options configure a Searcher.
type Options struct {
	Sources  []string
	ScanDirs []string
	Limit    int
	Runner   executil.Runner
}

// Searcher queries Spotlight (mdfind) and/or configured directories.
type Searcher struct {
	sources  []string
	scanDirs []string
	limit    int
	runner   executil.Runner
}

func New(opts Options) *Searcher {
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	runner := opts.Runner
	if runner == nil {
		runner = executil.OS()
	}
	return &Searcher{
		sources:  append([]string(nil), opts.Sources...),
		scanDirs: append([]string(nil), opts.ScanDirs...),
		limit:    limit,
		runner:   runner,
	}
}

// Search finds files matching query. Queries shorter than 2 runes return no
// results without touching any source.
func (s *Searcher) Search(ctx context.Context, query string) ([]File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q := strings.TrimSpace(query)
	if utf8.RuneCountInString(q) < 2 {
		return nil, nil
	}
	seen := map[string]bool{}
	var pathsList []string
	add := func(raw string) {
		p := strings.TrimSpace(raw)
		if p == "" {
			return
		}
		if !filepath.IsAbs(p) {
			if abs, err := filepath.Abs(p); err == nil {
				p = abs
			}
		}
		p = filepath.Clean(p)
		if !seen[p] {
			seen[p] = true
			pathsList = append(pathsList, p)
		}
	}

	for _, src := range s.sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		switch src {
		case "spotlight":
			out, err := s.runner.Run(ctx, "mdfind", "-name", q)
			if err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				return nil, fmt.Errorf("mdfind: %w", err)
			}
			for _, line := range strings.Split(string(out), "\n") {
				add(line)
			}
		case "scan":
			if err := s.scanQuery(ctx, q, add); err != nil {
				return nil, err
			}
		}
	}

	results := make([]File, 0, min(len(pathsList), s.limit))
	for _, p := range pathsList {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info, err := os.Stat(p)
		if err != nil || info.IsDir() {
			continue
		}
		results = append(results, File{
			Path:    p,
			Name:    filepath.Base(p),
			Size:    info.Size(),
			ModTime: info.ModTime(),
			IsDir:   info.IsDir(),
		})
		if len(results) >= s.limit {
			break
		}
	}
	return results, nil
}

func (s *Searcher) scanQuery(ctx context.Context, query string, add func(string)) error {
	needle := strings.ToLower(query)
	for _, raw := range s.scanDirs {
		root, err := paths.Expand(raw)
		if err != nil {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d == nil {
				return nil
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			name := d.Name()
			if d.IsDir() {
				if path == root {
					return nil
				}
				if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.Contains(strings.ToLower(name), needle) {
				add(path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Open opens a file with the default application.
func Open(ctx context.Context, file File, r executil.Runner) error {
	_, err := r.Run(ctx, "open", file.Path)
	return err
}

// Reveal reveals a file in Finder.
func Reveal(ctx context.Context, file File, r executil.Runner) error {
	_, err := r.Run(ctx, "open", "-R", file.Path)
	return err
}

// OpenWithArgs returns the `open` arguments to open filePath with the given
// app bundle path.
func OpenWithArgs(appPath, filePath string) []string {
	return []string{"-a", appPath, filePath}
}

// FormatSize formats a byte count for previews.
func FormatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	v := float64(bytes)
	for i, unit := range units {
		v /= 1024
		if v < 1024 || i == len(units)-1 {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
	}
	return fmt.Sprintf("%d B", bytes)
}
