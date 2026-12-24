package releasenotes

import (
	"strings"
	"testing"
)

func TestRenderReleaseNotes(t *testing.T) {
	commits := []Commit{
		{Hash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", AuthorEmail: "alice@example.com", Subject: "feat(clipboard): preview og image"},
		{Hash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", AuthorEmail: "alice@example.com", Subject: "fix: scan symlinked apps"},
		{Hash: "cccccccccccccccccccccccccccccccccccccccc", AuthorEmail: "bob@example.com", Subject: "perf: hide quick terminal concurrently"},
		{Hash: "dddddddddddddddddddddddddddddddddddddddd", AuthorEmail: "bob@example.com", Subject: "docs: update readme"},
		{Hash: "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", AuthorEmail: "bob@example.com", Subject: "fix(api)!: drop old field"},
		{Hash: "ffffffffffffffffffffffffffffffffffffffff", AuthorEmail: "bob@example.com", Subject: "non conventional subject"},
	}
	notes, err := Render("v0.2.0", "v0.1.0", "0froq/termcast", commits)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"### &nbsp;&nbsp;&nbsp;🚨 Breaking Changes",
		"- **api**: drop old field ([<samp>(eeeeeee)</samp>](https://github.com/0froq/termcast/commit/eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee))",
		"### &nbsp;&nbsp;&nbsp;🚀 Features",
		"- **clipboard**: preview og image",
		"### &nbsp;&nbsp;&nbsp;🐞 Bug Fixes",
		"- scan symlinked apps",
		"### &nbsp;&nbsp;&nbsp;🏎 Performance",
		"- hide quick terminal concurrently",
		"##### &nbsp;&nbsp;&nbsp;&nbsp;[View changes on GitHub](https://github.com/0froq/termcast/compare/v0.1.0...v0.2.0)",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes missing %q:\n%s", want, notes)
		}
	}
	if strings.Contains(notes, "update readme") || strings.Contains(notes, "non conventional") {
		t.Errorf("notes included non-release commits:\n%s", notes)
	}
	if strings.Index(notes, "Breaking Changes") > strings.Index(notes, "Features") {
		t.Errorf("breaking section should come first:\n%s", notes)
	}
}

func TestRenderReleaseNotesWithoutNotableCommitsFails(t *testing.T) {
	_, err := Render("v0.2.0", "v0.1.0", "0froq/termcast", []Commit{{Subject: "docs: readme"}})
	if err == nil || !strings.Contains(err.Error(), "no notable commits") {
		t.Fatalf("err = %v, want no notable commits", err)
	}
}

func TestAppendThanks(t *testing.T) {
	commits := []Commit{
		{Hash: "a1", AuthorEmail: "alice@example.com"},
		{Hash: "a2", AuthorEmail: "alice@example.com"},
		{Hash: "b1", AuthorEmail: "bob@example.com"},
		{Hash: "c1", AuthorEmail: "carol@example.com"},
	}
	logins := map[string]string{"a1": "alice", "b1": "bob"}
	notes := "### Features\n\n- work\n\n##### [View changes on GitHub](https://example.com)\n"
	got := AppendThanks(notes, commits, map[string]bool{"alice@example.com": true}, func(sha string) string {
		return logins[sha]
	})
	for _, want := range []string{
		"### &nbsp;&nbsp;&nbsp;🙌 Thanks\n\n@alice, @bob",
		"### &nbsp;&nbsp;&nbsp;🎉 New contributors\n\n@bob",
		"##### [View changes on GitHub]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("thanks output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "@carol") {
		t.Errorf("unknown login should be omitted:\n%s", got)
	}
	if strings.Index(got, "🙌 Thanks") > strings.Index(got, "#####") {
		t.Errorf("thanks should be inserted before footer:\n%s", got)
	}
}
