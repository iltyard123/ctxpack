package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"    ", 0},
		{"a", 1},
		{"abcd", 1},
		{"abcde", 2},
	}
	for _, tc := range cases {
		if got := EstimateTokens(tc.in); got != tc.want {
			t.Fatalf("EstimateTokens(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestFilterByScore(t *testing.T) {
	in := []Snippet{{ID: "low", Score: 0.2}, {ID: "high", Score: 0.9}}
	got := FilterByScore(in, 0.5)
	if len(got) != 1 || got[0].ID != "high" {
		t.Fatalf("unexpected filtered snippets: %#v", got)
	}
}

func TestPackRespectsBudget(t *testing.T) {
	a := Snippet{ID: "a", Title: "A", Text: "first", Score: 0.9}
	b := Snippet{ID: "b", Title: "B", Text: "second", Score: 0.5}
	budget := snippetTokens(a) + snippetTokens(b) - 1
	result, err := Pack([]Snippet{b, a}, budget)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Snippets) != 1 || result.Snippets[0].ID != "a" {
		t.Fatalf("unexpected selection: %#v", result.Snippets)
	}
	if result.Omitted != 1 {
		t.Fatalf("Omitted = %d, want 1", result.Omitted)
	}
	if result.UsedTokens > budget {
		t.Fatalf("UsedTokens = %d, budget = %d", result.UsedTokens, budget)
	}
}

func TestPackRejectsZeroBudget(t *testing.T) {
	if _, err := Pack(nil, 0); err == nil {
		t.Fatal("expected error for zero budget")
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	valid := `{"id":"one","title":"One","text":"hello","score":1}`
	if err := os.WriteFile(filepath.Join(dir, "one.json"), []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignore"), 0o600); err != nil {
		t.Fatal(err)
	}
	snippets, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(snippets) != 1 || snippets[0].ID != "one" {
		t.Fatalf("unexpected snippets: %#v", snippets)
	}
}

func TestRenderText(t *testing.T) {
	result := Result{Budget: 100, UsedTokens: 12, Snippets: []Snippet{{ID: "one", Title: "One", Text: "hello"}}}
	out := RenderText(result)
	for _, want := range []string{"# context budget 100", "## One (one)", "hello"} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderText missing %q in %q", want, out)
		}
	}
}
