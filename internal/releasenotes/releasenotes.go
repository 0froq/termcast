package releasenotes

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type Commit struct {
	Hash        string
	AuthorEmail string
	Subject     string
}

type Parsed struct {
	Type        string
	Scope       string
	Description string
	Breaking    bool
}

var conventional = regexp.MustCompile(`^([A-Za-z]+)(?:\(([^)]+)\))?(!)?:\s*(.+)$`)

// ParseConventional parses a Conventional Commits subject.
func ParseConventional(subject string) (Parsed, bool) {
	match := conventional.FindStringSubmatch(strings.TrimSpace(subject))
	if match == nil {
		return Parsed{}, false
	}
	return Parsed{
		Type:        strings.ToLower(match[1]),
		Scope:       strings.TrimSpace(match[2]),
		Description: strings.TrimSpace(match[4]),
		Breaking:    match[3] == "!",
	}, true
}

type section struct {
	emoji string
	title string
	items []string
}

// Render builds release notes for tag from the Conventional Commits in
// commits, linking to commit hashes and the GitHub compare view.
func Render(tag, from, repo string, commits []Commit) (string, error) {
	sections := []section{
		{emoji: "🚨", title: "Breaking Changes"},
		{emoji: "🚀", title: "Features"},
		{emoji: "🐞", title: "Bug Fixes"},
		{emoji: "🏎", title: "Performance"},
	}
	notable := 0
	for _, commit := range commits {
		parsed, ok := ParseConventional(commit.Subject)
		if !ok {
			continue
		}
		line := formatCommit(commit, parsed, repo)
		if parsed.Breaking {
			sections[0].items = append(sections[0].items, line)
			notable++
		}
		switch parsed.Type {
		case "feat":
			sections[1].items = append(sections[1].items, line)
			if !parsed.Breaking {
				notable++
			}
		case "fix":
			sections[2].items = append(sections[2].items, line)
			if !parsed.Breaking {
				notable++
			}
		case "perf":
			sections[3].items = append(sections[3].items, line)
			if !parsed.Breaking {
				notable++
			}
		}
	}
	if notable == 0 {
		return "", fmt.Errorf("no notable commits since %s", from)
	}
	var blocks []string
	for _, sec := range sections {
		if len(sec.items) == 0 {
			continue
		}
		blocks = append(blocks, fmt.Sprintf("### &nbsp;&nbsp;&nbsp;%s %s\n\n%s", sec.emoji, sec.title, strings.Join(sec.items, "\n")))
	}
	blocks = append(blocks, fmt.Sprintf("##### &nbsp;&nbsp;&nbsp;&nbsp;[View changes on GitHub](https://github.com/%s/compare/%s...%s)", repo, from, tag))
	return strings.Join(blocks, "\n\n") + "\n", nil
}

func formatCommit(commit Commit, parsed Parsed, repo string) string {
	short := commit.Hash
	if len(short) > 7 {
		short = short[:7]
	}
	line := parsed.Description
	if parsed.Scope != "" {
		line = "**" + parsed.Scope + "**: " + line
	}
	line += fmt.Sprintf(" ([<samp>(%s)</samp>](https://github.com/%s/commit/%s))", short, repo, commit.Hash)
	return "- " + line
}

// AppendThanks inserts Thanks and New contributors sections before a trailing
// GitHub compare footer. Commits whose author cannot be mapped to a GitHub
// login are omitted.
func AppendThanks(notes string, commits []Commit, pastEmails map[string]bool, loginFor func(sha string) string) string {
	if loginFor == nil {
		return notes
	}
	type emailEntry struct {
		login string
		count int
	}
	byEmail := map[string]*emailEntry{}
	for _, commit := range commits {
		email := strings.TrimSpace(commit.AuthorEmail)
		if email == "" {
			continue
		}
		if entry, ok := byEmail[email]; ok {
			entry.count++
			continue
		}
		entry := &emailEntry{count: 1}
		entry.login = strings.TrimSpace(loginFor(commit.Hash))
		byEmail[email] = entry
	}
	type person struct {
		login  string
		count  int
		emails []string
	}
	byLogin := map[string]*person{}
	for email, entry := range byEmail {
		if entry.login == "" {
			continue
		}
		p := byLogin[entry.login]
		if p == nil {
			p = &person{login: entry.login}
			byLogin[entry.login] = p
		}
		p.count += entry.count
		p.emails = append(p.emails, email)
	}
	people := make([]*person, 0, len(byLogin))
	for _, p := range byLogin {
		people = append(people, p)
	}
	sort.Slice(people, func(i, j int) bool {
		if people[i].count != people[j].count {
			return people[i].count > people[j].count
		}
		return people[i].login < people[j].login
	})
	var thanks, fresh []string
	for _, p := range people {
		thanks = append(thanks, "@"+p.login)
		isNew := true
		for _, email := range p.emails {
			if pastEmails[email] {
				isNew = false
				break
			}
		}
		if isNew {
			fresh = append(fresh, "@"+p.login)
		}
	}
	extra := thanksSection("🙌", "Thanks", thanks) + thanksSection("🎉", "New contributors", fresh)
	if extra == "" {
		return notes
	}
	marker := strings.LastIndex(notes, "#####")
	if marker == -1 {
		return strings.TrimRight(notes, "\n") + "\n" + extra
	}
	return strings.TrimRight(notes[:marker], "\n") + "\n" + extra + "\n" + notes[marker:]
}

func thanksSection(emoji, title string, names []string) string {
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("\n### &nbsp;&nbsp;&nbsp;%s %s\n\n%s\n", emoji, title, strings.Join(names, ", "))
}
