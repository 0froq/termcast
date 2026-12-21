package scripts

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/0froq/termcast/internal/paths"
)

// Arg is one declared script command argument.
type Arg struct {
	Type        string `json:"type"`
	Placeholder string `json:"placeholder"`
}

// Script is one executable script command with parsed header metadata.
type Script struct {
	Path        string
	Title       string
	Description string
	Mode        string // silent | inline | fullOutput
	Icon        string
	Arguments   []Arg
}

// RunResult captures the outcome of executing a script command.
type RunResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// ExecFunc executes a program and returns stdout, stderr, exit code and a
// spawn error (nil for non-zero exits).
type ExecFunc func(ctx context.Context, dir, name string, args ...string) (stdout, stderr string, exitCode int, err error)

var (
	metaRe   = regexp.MustCompile(`^\s*#\s*@termcast\.([A-Za-z0-9_]+)\s*(.*)$`)
	argKeyRe = regexp.MustCompile(`^argument(\d+)$`)
)

// ParseScript reads the leading metadata comment block from r.
func ParseScript(path string, r io.Reader) (Script, error) {
	base := filepath.Base(path)
	s := Script{
		Path:  path,
		Title: strings.TrimSuffix(base, filepath.Ext(base)),
		Mode:  "silent",
	}
	type indexedArg struct {
		n   int
		arg Arg
	}
	var indexed []indexedArg

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), 64*1024)
	lineNo := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineNo++
		if lineNo == 1 && strings.HasPrefix(line, "#!") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "#") {
			break
		}
		m := metaRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key, value := m[1], strings.TrimSpace(m[2])
		switch {
		case key == "title":
			if value != "" {
				s.Title = value
			}
		case key == "description":
			s.Description = value
		case key == "mode":
			switch value {
			case "silent", "inline", "fullOutput":
				s.Mode = value
			default:
				return Script{}, fmt.Errorf("script %s: invalid mode %q", path, value)
			}
		case key == "icon":
			s.Icon = value
		case argKeyRe.MatchString(key):
			n, _ := strconv.Atoi(argKeyRe.FindStringSubmatch(key)[1])
			var arg Arg
			if err := json.Unmarshal([]byte(value), &arg); err != nil {
				return Script{}, fmt.Errorf("script %s: %s: %w", path, key, err)
			}
			indexed = append(indexed, indexedArg{n: n, arg: arg})
		}
	}
	if err := scanner.Err(); err != nil {
		return Script{}, err
	}
	sort.Slice(indexed, func(i, j int) bool { return indexed[i].n < indexed[j].n })
	for _, a := range indexed {
		s.Arguments = append(s.Arguments, a.arg)
	}
	return s, nil
}

// ScanDirs scans configured directories for executable script commands. Only
// top-level files in each directory are considered; missing directories are
// skipped.
func ScanDirs(dirs []string) ([]Script, error) {
	var out []Script
	var errs []error
	seen := map[string]bool{}
	for _, raw := range dirs {
		dir, err := paths.Expand(raw)
		if err != nil {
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
			if entry.IsDir() {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			if seen[path] {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
				continue
			}
			f, err := os.Open(path)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			s, parseErr := ParseScript(path, f)
			closeErr := f.Close()
			if parseErr != nil {
				errs = append(errs, parseErr)
				continue
			}
			if closeErr != nil {
				errs = append(errs, closeErr)
				continue
			}
			seen[path] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Title != out[j].Title {
			return out[i].Title < out[j].Title
		}
		return out[i].Path < out[j].Path
	})
	return out, errors.Join(errs...)
}

// Execute runs the script with args in dir through ex (OSExec when nil).
func Execute(ctx context.Context, s Script, args []string, dir string, ex ExecFunc) RunResult {
	if ex == nil {
		ex = OSExec
	}
	stdout, stderr, code, err := ex(ctx, dir, s.Path, args...)
	return RunResult{Stdout: stdout, Stderr: stderr, ExitCode: code, Err: err}
}

// OSExec executes a command capturing stdout and stderr separately. A
// non-zero exit status is reported as exitCode with err nil; err is set only
// when the command could not be started.
func OSExec(ctx context.Context, dir, name string, args ...string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode(), nil
	}
	return stdout.String(), stderr.String(), -1, err
}
