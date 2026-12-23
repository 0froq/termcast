package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const bundleAliasPrefix = "bundle:"

// aliasesFor resolves configured search aliases for a candidate. Exact
// candidate keys match directly; bundle:<CFBundleIdentifier> applies to apps
// regardless of install path. Aliases only affect matching and ranking, never
// the displayed title.
func (m *Model) aliasesFor(c Candidate) []string {
	if len(m.cfg.Aliases) == 0 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	add := func(values []string) {
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			key := strings.ToLower(value)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, value)
		}
	}
	add(m.cfg.Aliases[c.Key])
	if c.BundleID != "" {
		target := strings.ToLower(strings.TrimSpace(c.BundleID))
		for key, values := range m.cfg.Aliases {
			lowerKey := strings.ToLower(strings.TrimSpace(key))
			if !strings.HasPrefix(lowerKey, bundleAliasPrefix) {
				continue
			}
			if strings.TrimSpace(strings.TrimPrefix(lowerKey, bundleAliasPrefix)) == target {
				add(values)
			}
		}
	}
	return out
}

// contextMatch reports the first context term the candidate relates to and
// the configured additive boost. Context only applies to project-related
// candidate sources and matches case-insensitive token boundaries.
func (m *Model) contextMatch(c Candidate, aliases []string) (string, float64) {
	if !m.cfg.Ranking.Context || m.cfg.Ranking.ContextBoost <= 0 {
		return "", 0
	}
	if !contextEligible(c.Key) {
		return "", 0
	}
	terms := contextNames(m.cwd)
	if len(terms) == 0 {
		return "", 0
	}
	fields := contextFields(c, aliases)
	for _, term := range terms {
		for _, field := range fields {
			if containsContextTerm(field, term) {
				return term, m.cfg.Ranking.ContextBoost
			}
		}
	}
	return "", 0
}

// contextEligible limits context boosts to sources tied to local projects or
// files. Clipboard history, emoji, prefixes and dynamic converter results do
// not receive context boosts.
func contextEligible(key string) bool {
	kind := key
	if i := strings.IndexByte(key, ':'); i >= 0 {
		kind = key[:i]
	}
	switch kind {
	case "app", "script", "snippet", "file", "lo", "oo":
		return true
	default:
		return false
	}
}

func contextFields(c Candidate, aliases []string) []string {
	out := make([]string, 0, 3+len(c.Texts)+len(aliases))
	out = append(out, c.Key, c.Title)
	if c.BundleID != "" {
		out = append(out, c.BundleID)
	}
	out = append(out, c.Texts...)
	out = append(out, aliases...)
	return out
}

// contextNames returns the effective working directory base name and the
// enclosing git repository name, including the main repository name for a git
// worktree. Home and root directories are ignored.
func contextNames(cwd string) []string {
	if strings.TrimSpace(cwd) == "" {
		return nil
	}
	clean := filepath.Clean(cwd)
	if !filepath.IsAbs(clean) {
		if abs, err := filepath.Abs(clean); err == nil {
			clean = abs
		}
	}
	home := ""
	if h, err := os.UserHomeDir(); err == nil {
		home = filepath.Clean(h)
	}
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || name == "." || name == ".." || name == string(filepath.Separator) {
			return
		}
		lower := strings.ToLower(name)
		if seen[lower] {
			return
		}
		seen[lower] = true
		out = append(out, name)
	}
	if clean != home && clean != string(filepath.Separator) {
		add(filepath.Base(clean))
	}
	root := findGitRoot(clean)
	if root != "" && root != home && root != string(filepath.Separator) {
		add(gitRepoName(root))
	}
	return out
}

func findGitRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func gitRepoName(root string) string {
	gitPath := filepath.Join(root, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		return filepath.Base(root)
	}
	if info.IsDir() {
		return filepath.Base(root)
	}
	data, err := os.ReadFile(gitPath)
	if err == nil {
		line := strings.TrimSpace(string(data))
		if strings.HasPrefix(line, "gitdir:") {
			gitDir := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
			if gitDir != "" {
				if !filepath.IsAbs(gitDir) {
					gitDir = filepath.Join(root, gitDir)
				}
				if name := repoNameFromGitDir(gitDir); name != "" {
					return name
				}
			}
		}
	}
	return filepath.Base(root)
}

func repoNameFromGitDir(gitDir string) string {
	cur := filepath.Clean(gitDir)
	for {
		if filepath.Base(cur) == ".git" {
			return filepath.Base(filepath.Dir(cur))
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

func containsContextTerm(haystack, term string) bool {
	haystack = strings.ToLower(haystack)
	term = strings.ToLower(strings.TrimSpace(term))
	if haystack == "" || term == "" {
		return false
	}
	for start := 0; start <= len(haystack)-len(term); {
		i := strings.Index(haystack[start:], term)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(term)
		beforeOK := i == 0 || !isASCIIWord(haystack[i-1])
		afterOK := end == len(haystack) || !isASCIIWord(haystack[end])
		if beforeOK && afterOK {
			return true
		}
		start = i + 1
	}
	return false
}

func isASCIIWord(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

func annotatePreview(preview string, aliases []string, contextTerm string, contextBoost float64) string {
	var notes []string
	if len(aliases) > 0 {
		notes = append(notes, "Search aliases: "+strings.Join(aliases, ", "))
	}
	if contextTerm != "" && contextBoost > 0 {
		notes = append(notes, fmt.Sprintf("Context boost: +%s (matches %q)",
			strconv.FormatFloat(contextBoost, 'f', -1, 64), contextTerm))
	}
	if len(notes) == 0 {
		return preview
	}
	block := strings.Join(notes, "\n")
	if strings.TrimSpace(preview) == "" {
		return block
	}
	return preview + "\n\n" + block
}
