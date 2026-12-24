package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/0froq/termcast/internal/releasenotes"
)

const defaultRepo = "0froq/termcast"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	var positional []string
	repo := defaultRepo
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--repo" {
			i++
			if i >= len(args) {
				fmt.Fprintln(os.Stderr, "release-thanks: --repo requires a value")
				return 1
			}
			repo = args[i]
			continue
		}
		if strings.HasPrefix(arg, "-") {
			fmt.Fprintf(os.Stderr, "release-thanks: unknown flag %q\n", arg)
			return 1
		}
		positional = append(positional, arg)
	}
	if len(positional) != 3 {
		fmt.Fprintln(os.Stderr, "usage: release-thanks <notes-file> <from> <to> [--repo owner/repo]")
		return 1
	}
	notesPath, from, to := positional[0], positional[1], positional[2]
	notes, err := os.ReadFile(notesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-thanks: %v\n", err)
		return 1
	}
	rawCommits, err := gitOutput("log", "--no-merges", "--format=%H%x09%ae", from+".."+to)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-thanks: git log: %v\n", err)
		return 1
	}
	var commits []releasenotes.Commit
	for _, line := range strings.Split(string(rawCommits), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		commits = append(commits, releasenotes.Commit{Hash: parts[0], AuthorEmail: parts[1]})
	}
	rawPast, err := gitOutput("log", "--format=%aE", from)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-thanks: git log: %v\n", err)
		return 1
	}
	pastEmails := map[string]bool{}
	for _, email := range strings.Split(string(rawPast), "\n") {
		email = strings.TrimSpace(email)
		if email != "" {
			pastEmails[email] = true
		}
	}
	loginCache := map[string]string{}
	loginFor := func(sha string) string {
		if login, ok := loginCache[sha]; ok {
			return login
		}
		out, err := ghOutput("api", fmt.Sprintf("repos/%s/commits/%s", repo, sha), "--jq", ".author.login // empty")
		login := ""
		if err == nil {
			login = strings.TrimSpace(string(out))
		}
		loginCache[sha] = login
		return login
	}
	updated := releasenotes.AppendThanks(string(notes), commits, pastEmails, loginFor)
	if err := os.WriteFile(notesPath, []byte(updated), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "release-thanks: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "Updated %s\n", notesPath)
	return 0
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

func ghOutput(args ...string) ([]byte, error) {
	return exec.Command("gh", args...).Output()
}
