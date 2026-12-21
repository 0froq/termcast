package emoji

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/0froq/termcast/internal/fuzzy"
)

//go:embed data/emoji.json
var dataJSON []byte

// Entry is one emoji with its English and Chinese labels and search tags.
type Entry struct {
	Emoji   string   `json:"e"`
	LabelEN string   `json:"le"`
	LabelZH string   `json:"lz"`
	Tags    []string `json:"t"`
}

// Title is the display line: English label first, Chinese fallback only when
// the English label is missing.
func (e Entry) Title() string {
	label := strings.TrimSpace(e.LabelEN)
	if label != "" {
		runes := []rune(label)
		runes[0] = unicode.ToUpper(runes[0])
		label = string(runes)
	} else {
		label = strings.TrimSpace(e.LabelZH)
	}
	if label == "" {
		return e.Emoji
	}
	return e.Emoji + " " + label
}

var builtinAliases = map[string][]string{
	"🥹": {"感动", "破防"},
}

// Library holds the embedded emoji dataset plus configured aliases.
type Library struct {
	entries    []Entry
	candidates []fuzzy.Candidate
	aliasHits  map[string][]int
}

// Load parses the embedded dataset and applies built-in plus configured
// aliases (emoji character -> extra search keywords).
func Load(aliases map[string][]string) (*Library, error) {
	var entries []Entry
	if err := json.Unmarshal(dataJSON, &entries); err != nil {
		return nil, fmt.Errorf("emoji data: %w", err)
	}
	extra := map[string][]string{}
	addExtra := func(emojiChar string, values []string) {
		for _, v := range values {
			v = strings.TrimSpace(v)
			if v != "" {
				extra[emojiChar] = append(extra[emojiChar], v)
			}
		}
	}
	for k, v := range builtinAliases {
		addExtra(k, v)
	}
	for k, v := range aliases {
		addExtra(k, v)
	}
	idx := make(map[string]int, len(entries))
	for i := range entries {
		idx[entries[i].Emoji] = i
	}
	for emojiChar, values := range extra {
		i, ok := idx[emojiChar]
		if !ok {
			continue
		}
		entries[i].Tags = appendUnique(entries[i].Tags, values...)
	}

	aliasHits := map[string][]int{}
	for emojiChar, values := range extra {
		i, ok := idx[emojiChar]
		if !ok {
			continue
		}
		for _, v := range values {
			key := strings.ToLower(strings.TrimSpace(v))
			if key == "" {
				continue
			}
			hits := aliasHits[key]
			found := false
			for _, existing := range hits {
				if existing == i {
					found = true
					break
				}
			}
			if !found {
				aliasHits[key] = append(hits, i)
			}
		}
	}

	lib := &Library{entries: entries, aliasHits: aliasHits}
	lib.candidates = make([]fuzzy.Candidate, len(entries))
	for i, e := range entries {
		texts := []string{e.Emoji, e.LabelEN, e.LabelZH, e.Title()}
		texts = append(texts, e.Tags...)
		lib.candidates[i] = fuzzy.Candidate{
			Key:    fmt.Sprintf("%d:%s", i, e.Emoji),
			Texts:  texts,
			Weight: 1,
			Order:  i,
		}
	}
	return lib, nil
}

func (l *Library) Len() int {
	if l == nil {
		return 0
	}
	return len(l.entries)
}

// Search ranks entries with fzf. Exact alias keywords for an emoji rank that
// emoji first. An empty query returns every entry in dataset order.
func (l *Library) Search(query string) []Entry {
	if l == nil {
		return nil
	}
	q := strings.TrimSpace(query)
	if q == "" {
		out := make([]Entry, len(l.entries))
		copy(out, l.entries)
		return out
	}
	if hits := l.aliasHits[strings.ToLower(q)]; len(hits) > 0 {
		used := make(map[int]bool, len(hits))
		out := make([]Entry, 0, len(l.entries))
		for _, i := range hits {
			if !used[i] {
				used[i] = true
				out = append(out, l.entries[i])
			}
		}
		remaining := make([]fuzzy.Candidate, 0, len(l.candidates)-len(used))
		for i, c := range l.candidates {
			if !used[i] {
				remaining = append(remaining, c)
			}
		}
		ranked := fuzzy.Rank(q, remaining, time.Time{})
		for _, r := range ranked {
			out = append(out, l.entries[r.Candidate.Order])
		}
		return out
	}
	ranked := fuzzy.Rank(q, l.candidates, time.Time{})
	out := make([]Entry, 0, len(ranked))
	for _, r := range ranked {
		out = append(out, l.entries[r.Candidate.Order])
	}
	return out
}

func appendUnique(existing []string, values ...string) []string {
	seen := make(map[string]bool, len(existing))
	for _, v := range existing {
		seen[strings.ToLower(v)] = true
	}
	for _, v := range values {
		key := strings.ToLower(v)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		existing = append(existing, v)
	}
	return existing
}
