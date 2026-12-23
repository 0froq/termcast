package fuzzy

import (
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func keys(rs []Ranked) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Candidate.Key
	}
	return out
}

func TestRankMatchesAnyTextAndExcludesNonMatches(t *testing.T) {
	cands := []Candidate{
		{Key: "chrome", Texts: []string{"Google Chrome", "com.google.Chrome"}, Weight: 1, Order: 1},
		{Key: "calc", Texts: []string{"Calculator"}, Weight: 1, Order: 2},
	}
	got := Rank("chr", cands, testNow)
	if len(got) != 1 || got[0].Candidate.Key != "chrome" {
		t.Fatalf("Rank(chr) = %v, want only chrome", keys(got))
	}
	if got[0].Score <= 0 {
		t.Errorf("Score = %d, want positive fzf score", got[0].Score)
	}
	got = Rank("com.google", cands, testNow)
	if len(got) != 1 || got[0].Candidate.Key != "chrome" {
		t.Fatalf("Rank(com.google) = %v, want chrome via second text", keys(got))
	}
	if got := Rank("zzz", cands, testNow); len(got) != 0 {
		t.Errorf("Rank(zzz) = %v, want empty", keys(got))
	}
}

func TestRankPrefersContiguousMatch(t *testing.T) {
	cands := []Candidate{
		{Key: "gapped", Texts: []string{"xxgxxixxt"}, Weight: 1, Order: 0},
		{Key: "contiguous", Texts: []string{"gitlab"}, Weight: 1, Order: 1},
	}
	got := Rank("git", cands, testNow)
	if len(got) != 2 || got[0].Candidate.Key != "contiguous" {
		t.Errorf("Rank(git) = %v, want contiguous match first over gapped", keys(got))
	}
	if got[0].Score <= got[1].Score {
		t.Errorf("scores = %d, %d; want contiguous higher", got[0].Score, got[1].Score)
	}
}

func TestRankWeightUsageRecencyAndTieBreak(t *testing.T) {
	// Equal match text, so raw fzf score is identical; ranking comes from boosts.
	mk := func(key string, mutate func(*Candidate)) Candidate {
		c := Candidate{Key: key, Texts: []string{"terminal"}, Weight: 1}
		mutate(&c)
		return c
	}

	weighted := []Candidate{
		mk("low", func(c *Candidate) { c.Order = 0 }),
		mk("high", func(c *Candidate) { c.Weight = 2; c.Order = 1 }),
	}
	if got := keys(Rank("terminal", weighted, testNow)); len(got) != 2 || got[0] != "high" {
		t.Errorf("weight order = %v, want high first", got)
	}

	usage := []Candidate{
		mk("unused", func(c *Candidate) { c.Order = 0 }),
		mk("used", func(c *Candidate) { c.Usage = 3; c.Order = 1 }),
	}
	if got := keys(Rank("terminal", usage, testNow)); len(got) != 2 || got[0] != "used" {
		t.Errorf("usage order = %v, want used first", got)
	}

	recent := []Candidate{
		mk("stale", func(c *Candidate) { c.Usage = 1; c.LastUsed = testNow.Add(-30 * 24 * time.Hour); c.Order = 0 }),
		mk("recent", func(c *Candidate) { c.Usage = 1; c.LastUsed = testNow.Add(-time.Hour); c.Order = 1 }),
	}
	if got := keys(Rank("terminal", recent, testNow)); len(got) != 2 || got[0] != "recent" {
		t.Errorf("recency order = %v, want recent first", got)
	}

	ties := []Candidate{
		mk("b", func(c *Candidate) { c.Order = 1 }),
		mk("a", func(c *Candidate) { c.Order = 0 }),
	}
	if got := keys(Rank("terminal", ties, testNow)); len(got) != 2 || got[0] != "a" {
		t.Errorf("tie order = %v, want lower Order first", got)
	}
}

func TestRankKeywordsAreSubstringOnlyAndIgnoreShortQueries(t *testing.T) {
	cands := []Candidate{
		{Key: "delta", Texts: []string{"Delta"}, Keywords: []string{"application"}, Weight: 1, Order: 0},
	}
	if got := Rank("ci", cands, testNow); len(got) != 0 {
		t.Fatalf("Rank(ci) = %v, want no match on a keyword subsequence", keys(got))
	}
	if got := Rank("cation", cands, testNow); len(got) != 1 || got[0].Candidate.Key != "delta" {
		t.Fatalf("Rank(cation) = %v, want delta via keyword substring", keys(got))
	}
	if got := Rank("cation", []Candidate{
		{Key: "x", Texts: []string{"unrelated"}, Keywords: []string{"not-a-match"}, Order: 0},
	}, testNow); len(got) != 0 {
		t.Fatalf("Rank(cation) = %v, want no unrelated keyword match", keys(got))
	}
	if got := Rank("pp", cands, testNow); len(got) != 0 {
		t.Fatalf("Rank(pp) = %v, want short queries to ignore keywords", keys(got))
	}
	if got := Rank("app", cands, testNow); len(got) != 1 {
		t.Fatalf("Rank(app) = %v, want keyword substring match", keys(got))
	}
}

func TestRankEmptyQueryReturnsAll(t *testing.T) {
	cands := []Candidate{
		{Key: "b", Texts: []string{"Beta"}, Weight: 1, Order: 1},
		{Key: "a", Texts: []string{"Alpha"}, Weight: 1, Order: 0},
	}
	got := Rank("", cands, testNow)
	if len(got) != 2 || got[0].Candidate.Key != "a" {
		t.Errorf("Rank empty = %v, want both with order a,b", keys(got))
	}
	if got[0].Score != 0 {
		t.Errorf("empty query score = %d, want 0", got[0].Score)
	}
}

func TestRankPinnedBeforeUsage(t *testing.T) {
	mk := func(key string, pinned bool, usage int) Candidate {
		return Candidate{Key: key, Texts: []string{"terminal"}, Weight: 1, Usage: usage, LastUsed: testNow, Pinned: pinned}
	}
	got := keys(Rank("terminal", []Candidate{
		mk("used", false, 20),
		mk("pinned", true, 0),
	}, testNow))
	if len(got) != 2 || got[0] != "pinned" {
		t.Errorf("pinned order = %v, want pinned first", got)
	}
	empty := keys(Rank("", []Candidate{
		mk("used", false, 20),
		mk("pinned", true, 0),
	}, testNow))
	if len(empty) != 2 || empty[0] != "pinned" {
		t.Errorf("empty query pinned order = %v, want pinned first", empty)
	}
}

func TestRankAliasesMatchAndBoost(t *testing.T) {
	aliased := Candidate{
		Key: "app:/Applications/Projector.app", Texts: []string{"Projector"},
		Aliases: []string{"slide deck"}, AliasBoost: 10, Weight: 1, Order: 0,
	}
	got := keys(Rank("slide", []Candidate{aliased}, testNow))
	if len(got) != 1 || got[0] != aliased.Key {
		t.Fatalf("Rank(slide) = %v, want alias-only match", got)
	}
	got = keys(Rank("sd", []Candidate{aliased}, testNow))
	if len(got) != 1 {
		t.Fatalf("alias short query = %v, want match", got)
	}
	if got := keys(Rank("zzz", []Candidate{aliased}, testNow)); len(got) != 0 {
		t.Fatalf("Rank(zzz) = %v, want no alias match", got)
	}
	cands := []Candidate{
		{Key: "plain", Texts: []string{"terminal"}, Weight: 1, Order: 0},
		{Key: "aliased", Texts: []string{"terminal"}, Aliases: []string{"term"}, AliasBoost: 10, Weight: 1, Order: 1},
	}
	if got := keys(Rank("term", cands, testNow)); len(got) != 2 || got[0] != "aliased" {
		t.Errorf("alias boost order = %v, want aliased first", got)
	}
	// Empty queries ignore aliases and fall back to existing order.
	if got := keys(Rank("", cands, testNow)); len(got) != 2 || got[0] != "plain" {
		t.Errorf("empty query alias order = %v, want plain first", got)
	}
}

func TestRankContextBoostKeepsExistingRankingSemantics(t *testing.T) {
	mk := func(key string, mutate func(*Candidate)) Candidate {
		c := Candidate{Key: key, Texts: []string{"terminal"}, Weight: 1}
		mutate(&c)
		return c
	}
	cands := []Candidate{
		mk("plain", func(c *Candidate) { c.Order = 0 }),
		mk("context", func(c *Candidate) { c.ContextBoost = 10; c.Order = 1 }),
	}
	if got := keys(Rank("terminal", cands, testNow)); len(got) != 2 || got[0] != "context" {
		t.Errorf("context query order = %v, want context first", got)
	}
	if got := keys(Rank("", cands, testNow)); len(got) != 2 || got[0] != "context" {
		t.Errorf("context empty order = %v, want context first", got)
	}
	pinned := []Candidate{
		mk("pinned", func(c *Candidate) { c.Pinned = true; c.Order = 0; c.ContextBoost = 0 }),
		mk("context", func(c *Candidate) { c.ContextBoost = 10; c.Order = 1 }),
	}
	if got := keys(Rank("terminal", pinned, testNow)); len(got) != 2 || got[0] != "pinned" {
		t.Errorf("pinned vs context order = %v, want pinned first", got)
	}
	if got := keys(Rank("", pinned, testNow)); len(got) != 2 || got[0] != "pinned" {
		t.Errorf("pinned vs context empty order = %v, want pinned first", got)
	}
	usage := []Candidate{
		mk("used", func(c *Candidate) { c.Usage = 3; c.Order = 0 }),
		mk("context", func(c *Candidate) { c.ContextBoost = 10; c.Order = 1 }),
	}
	if got := keys(Rank("terminal", usage, testNow)); len(got) != 2 || got[0] != "used" {
		t.Errorf("usage vs context order = %v, want usage first", got)
	}
}
