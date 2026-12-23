package fuzzy

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

type Candidate struct {
	Key   string
	Texts []string
	// Aliases are extra user-configured search terms. They match with the same
	// fzf algorithm as texts, work for short queries, and add AliasBoost when
	// an alias matches.
	Aliases    []string
	AliasBoost float64
	// ContextBoost is an additive boost for candidates related to the current
	// working directory or repository.
	ContextBoost float64
	// Keywords match as case-insensitive substrings for queries of at least
	// three runes, so generic category labels do not fuzzy-match short queries.
	Keywords []string
	Weight   float64
	Pinned   bool
	Usage    int
	LastUsed time.Time
	Order    int
	Target   any
}

type Ranked struct {
	Candidate Candidate
	Score     int
	Total     float64
}

var slabPool = sync.Pool{
	New: func() any { return util.MakeSlab(100*1024, 2048) },
}

// Rank scores candidates with fzf's FuzzyMatchV2 algorithm over each text
// field, keeping the best raw score per candidate, then adds the source
// weight and usage/recency boosts. An empty query matches everything.
func Rank(query string, cands []Candidate, now time.Time) []Ranked {
	out := make([]Ranked, 0, len(cands))
	if query == "" {
		for _, c := range cands {
			out = append(out, Ranked{Candidate: c, Total: c.Weight*10 + rankBoost(c, now) + c.ContextBoost})
		}
		sortRanked(out)
		return out
	}

	slab := slabPool.Get().(*util.Slab)
	defer slabPool.Put(slab)
	pattern := []rune(strings.ToLower(query))
	keywordQuery := strings.ToLower(strings.TrimSpace(query))
	checkKeywords := len([]rune(keywordQuery)) >= 3

	for _, c := range cands {
		best := 0
		matched := false
		aliasMatched := false
		for _, text := range c.Texts {
			if text == "" {
				continue
			}
			if score, ok := fuzzyScore(text, pattern, slab); ok && (!matched || score > best) {
				best = score
				matched = true
			}
		}
		for _, alias := range c.Aliases {
			if alias == "" {
				continue
			}
			score, ok := fuzzyScore(alias, pattern, slab)
			if !ok {
				continue
			}
			aliasMatched = true
			if !matched || score > best {
				best = score
				matched = true
			}
		}
		if checkKeywords && !matched {
			for _, keyword := range c.Keywords {
				if strings.Contains(strings.ToLower(keyword), keywordQuery) {
					best = 1
					matched = true
					break
				}
			}
		}
		if !matched {
			continue
		}
		boost := c.Weight*10 + rankBoost(c, now) + c.ContextBoost
		if aliasMatched {
			boost += c.AliasBoost
		}
		total := float64(best) + boost
		out = append(out, Ranked{Candidate: c, Score: best, Total: total})
	}
	sortRanked(out)
	return out
}

func fuzzyScore(text string, pattern []rune, slab *util.Slab) (int, bool) {
	chars := util.ToChars([]byte(strings.ToLower(text)))
	res, _ := algo.FuzzyMatchV2(false, true, true, &chars, pattern, false, slab)
	if res.Start < 0 || res.End < 0 {
		return 0, false
	}
	return res.Score, true
}

const pinnedBoost = 100000

func rankBoost(c Candidate, now time.Time) float64 {
	if c.Pinned {
		return pinnedBoost + usageBoost(c, now)
	}
	return usageBoost(c, now)
}

func usageBoost(c Candidate, now time.Time) float64 {
	boost := float64(min(c.Usage, 20)) * 8
	if !c.LastUsed.IsZero() {
		age := now.Sub(c.LastUsed)
		if age < 0 {
			age = 0
		}
		const window = 7 * 24 * time.Hour
		if age < window {
			boost += 30 * (1 - float64(age)/float64(window))
		}
	}
	return boost
}

func sortRanked(out []Ranked) {
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Total != b.Total {
			return a.Total > b.Total
		}
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Candidate.Order != b.Candidate.Order {
			return a.Candidate.Order < b.Candidate.Order
		}
		return a.Candidate.Key < b.Candidate.Key
	})
}
