package regex

import (
	"regexp"
	"testing"
)

func exhaustiveStrings(alphabet []rune, maxLen int) []string {
	inputs := []string{""}
	level := []string{""}
	for length := 1; length <= maxLen; length++ {
		next := make([]string, 0, len(level)*len(alphabet))
		for _, prefix := range level {
			for _, r := range alphabet {
				next = append(next, prefix+string(r))
			}
		}
		inputs = append(inputs, next...)
		level = next
	}
	return inputs
}

func TestNaiveMatcherDifferential(t *testing.T) {
	patterns := []string{
		"", "()", "()*", "()+", "()?", "|", "a|", "|a", "a||b",
		"a", "b", "ab", "a|b", "a*", "a+", "a?", "ab*", "(ab)*",
		"(a|b)+", "(a*)*", "(a?)*", "(a+)?", "(a|)*", "(|a)+",
		"(a|b)*a(a|b)(a|b)", `a\*b`, `\*`,
		"(a*)+b", "(a?)*b", "(|a)*b",
	}
	inputs := exhaustiveStrings([]rune{'a', 'b', '*'}, 3)

	for _, pattern := range patterns {
		nfa, err := Compile(pattern)
		if err != nil {
			t.Fatalf("Compile(%q) error: %v", pattern, err)
		}
		root, err := parse(pattern)
		if err != nil {
			t.Fatalf("parse(%q) error: %v", pattern, err)
		}
		for _, input := range inputs {
			want := nfa.Accepts(input)
			got := naiveMatch(root, []rune(input))
			if got != want {
				t.Errorf("pattern %q input %q: naiveMatch=%v, NFA.Accepts=%v", pattern, input, got, want)
			}
		}
	}
}

func TestCompatibleRegexpDifferential(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		alphabet []rune
		maxLen   int
	}{
		{
			name: "core grammar patterns",
			patterns: []string{
				"", "()", "()*", "()+", "()?", "|", "a|", "|a", "a||b",
				"a", "b", "ab", "a|b", "a*", "a+", "a?", "ab*", "(ab)*",
				"a(b|a)*", "(a|b)+", "((a|b)a)+", "(a*)*", "(a+)?", "(a?)*",
				"a*b+", "(a|b)?a", "(a(b|a))*b", "a?b?a?", "a(b|a)b|a",
				"(a|)*", "(a|)+", "(a|)?", "(|a)*", "(|a)+", "(|a)?",
				"(a|b)*a(a|b)(a|b)",
			},
			alphabet: []rune{'a', 'b'},
			maxLen:   5,
		},
		{
			name:     "escaped metacharacters",
			patterns: []string{`a\*b`, `\*`, `\|`, `\\`},
			alphabet: []rune{'a', 'b', '*', '|', '\\'},
			maxLen:   3,
		},
		{
			name:     "nullable nested quantifiers with required suffix",
			patterns: []string{"(a*)+b", "(a?)*b", "(|a)*b", "()*b"},
			alphabet: []rune{'a', 'b'},
			maxLen:   4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputs := exhaustiveStrings(tt.alphabet, tt.maxLen)
			for _, pattern := range tt.patterns {
				nfa, err := Compile(pattern)
				if err != nil {
					t.Fatalf("Compile(%q) error: %v", pattern, err)
				}
				ref, err := regexp.Compile("^(?:" + pattern + ")$")
				if err != nil {
					t.Fatalf("regexp.Compile(%q) error: %v", pattern, err)
				}
				root, err := parse(pattern)
				if err != nil {
					t.Fatalf("parse(%q) error: %v", pattern, err)
				}
				for _, input := range inputs {
					want := ref.MatchString(input)
					if got := nfa.Accepts(input); got != want {
						t.Errorf("pattern %q input %q: NFA.Accepts=%v, regexp=%v", pattern, input, got, want)
					}
					if got := naiveMatch(root, []rune(input)); got != want {
						t.Errorf("pattern %q input %q: naiveMatch=%v, regexp=%v", pattern, input, got, want)
					}
				}
			}
		})
	}
}
