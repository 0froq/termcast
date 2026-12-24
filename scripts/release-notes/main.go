package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/0froq/termcast/internal/releasenotes"
)

const defaultRepo = "0froq/termcast"

var tagPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$`)

type options struct {
	version string
	from    string
	to      string
	output  string
	write   bool
	force   bool
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: release-notes <version> [--from <ref>] [--to <ref>] [--write] [--force] [--output <file>]\n%v\n", err)
		return 1
	}
	tag := opts.version
	if !strings.HasPrefix(tag, "v") {
		tag = "v" + tag
	}
	if !tagPattern.MatchString(tag) {
		fmt.Fprintf(os.Stderr, "release-notes: invalid release version %q\n", opts.version)
		return 1
	}
	to := opts.to
	if to == "" {
		to = "HEAD"
	}
	from := opts.from
	if from == "" {
		out, err := gitOutput("describe", "--tags", "--abbrev=0", to)
		if err != nil || strings.TrimSpace(string(out)) == "" {
			fmt.Fprintln(os.Stderr, "release-notes: no previous tag found")
			return 1
		}
		from = strings.TrimSpace(string(out))
	}
	raw, err := gitOutput("log", "--no-merges", "--format=%H%x09%ae%x09%s", from+".."+to)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-notes: git log: %v\n", err)
		return 1
	}
	commits := parseGitLog(string(raw))
	notes, err := releasenotes.Render(tag, from, defaultRepo, commits)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-notes: %v\n", err)
		return 1
	}
	target := opts.output
	if opts.write {
		target = filepath.Join(".github", "release-notes", tag+".md")
	}
	if target == "" {
		fmt.Print(notes)
		return 0
	}
	if opts.write {
		if _, err := os.Stat(target); err == nil && !opts.force {
			fmt.Fprintf(os.Stderr, "release-notes: %s already exists (pass --force to overwrite)\n", target)
			return 1
		}
	}
	if err := writeFile(target, []byte(notes)); err != nil {
		fmt.Fprintf(os.Stderr, "release-notes: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "Wrote %s\n", target)
	return 0
}

func parseArgs(args []string) (options, error) {
	var opts options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errors.New("help requested")
		case arg == "--write":
			opts.write = true
		case arg == "--force":
			opts.force = true
		case arg == "--from" || arg == "--to" || arg == "--output":
			i++
			if i >= len(args) {
				return opts, fmt.Errorf("%s requires a value", arg)
			}
			switch arg {
			case "--from":
				opts.from = args[i]
			case "--to":
				opts.to = args[i]
			case "--output":
				opts.output = args[i]
			}
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			if opts.version != "" {
				return opts, fmt.Errorf("unexpected argument %q", arg)
			}
			opts.version = arg
		}
	}
	if opts.version == "" {
		return opts, errors.New("version is required")
	}
	return opts, nil
}

func parseGitLog(raw string) []releasenotes.Commit {
	var commits []releasenotes.Commit
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		commits = append(commits, releasenotes.Commit{
			Hash:        parts[0],
			AuthorEmail: parts[1],
			Subject:     parts[2],
		})
	}
	return commits
}

func gitOutput(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return out, fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(exitErr.Stderr)))
		}
		return out, err
	}
	return out, nil
}

func writeFile(path string, data []byte) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}
