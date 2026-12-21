package emoji

import "testing"

// Search ranks the embedded dataset with fzf and respects aliases.

func TestSearchHitsKnownEmoji(t *testing.T) {
	lib, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Len() < 1000 {
		t.Fatalf("loaded %d emoji, want full dataset", lib.Len())
	}

	cases := []string{"感动", "破防", "holding back tears"}
	for _, q := range cases {
		got := lib.Search(q)
		if len(got) == 0 || got[0].Emoji != "🥹" {
			t.Errorf("Search(%q) first = %+v, want 🥹 first", q, first(got))
		}
	}
	foundTear := false
	for _, e := range lib.Search("tears") {
		if e.Emoji == "🥹" {
			foundTear = true
			break
		}
	}
	if !foundTear {
		t.Error("Search(tears) did not include 🥹")
	}
	got := lib.Search("感动")
	if got[0].Title() != "🥹 Face holding back tears" {
		t.Errorf("Title = %q, want 🥹 Face holding back tears", got[0].Title())
	}
	if got := lib.Search("holding back tears"); len(got) == 0 || got[0].Title() != "🥹 Face holding back tears" {
		t.Errorf("English label search = %+v, want 🥹 first", first(got))
	}
	if found := lib.Search("zzzzzzzz"); len(found) != 0 {
		t.Errorf("nonsense query = %+v, want none", found[:min(3, len(found))])
	}
	if all := lib.Search(""); len(all) < 1000 {
		t.Errorf("empty query results = %d, want full list", len(all))
	}
}

func TestConfigAliases(t *testing.T) {
	lib, err := Load(map[string][]string{"😀": {"自定义别名xyz"}})
	if err != nil {
		t.Fatal(err)
	}
	got := lib.Search("自定义别名xyz")
	if len(got) == 0 || got[0].Emoji != "😀" {
		t.Errorf("custom alias search = %+v, want 😀 first", first(got))
	}
}

func first(entries []Entry) any {
	if len(entries) == 0 {
		return nil
	}
	return entries[0]
}
