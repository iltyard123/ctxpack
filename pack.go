package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type Snippet struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Text  string   `json:"text"`
	Score float64  `json:"score"`
	Tags  []string `json:"tags,omitempty"`
}

type Result struct {
	Budget     int       `json:"budget"`
	UsedTokens int       `json:"used_tokens"`
	Snippets   []Snippet `json:"snippets"`
	Omitted    int       `json:"omitted"`
}

func EstimateTokens(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	return (utf8.RuneCountInString(s) + 3) / 4
}

func snippetTokens(s Snippet) int {
	return EstimateTokens(s.Title) + EstimateTokens(s.Text) + 8
}

func FilterByScore(in []Snippet, min float64) []Snippet {
	out := make([]Snippet, 0, len(in))
	for _, s := range in {
		if s.Score >= min {
			out = append(out, s)
		}
	}
	return out
}

func Pack(in []Snippet, budget int) (Result, error) {
	if budget <= 0 {
		return Result{}, errors.New("budget must be positive")
	}

	ranked := append([]Snippet(nil), in...)
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Score == ranked[j].Score {
			return ranked[i].ID < ranked[j].ID
		}
		return ranked[i].Score > ranked[j].Score
	})

	result := Result{Budget: budget, Snippets: make([]Snippet, 0, len(ranked))}
	for _, s := range ranked {
		cost := snippetTokens(s)
		if result.UsedTokens+cost > budget {
			result.Omitted++
			continue
		}
		result.Snippets = append(result.Snippets, s)
		result.UsedTokens += cost
	}
	return result, nil
}

func RenderText(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# context budget %d, used %d, omitted %d\n\n", r.Budget, r.UsedTokens, r.Omitted)
	for _, s := range r.Snippets {
		fmt.Fprintf(&b, "## %s (%s)\n\n%s\n\n", s.Title, s.ID, strings.TrimSpace(s.Text))
	}
	return b.String()
}
