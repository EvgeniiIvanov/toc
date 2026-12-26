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
	patterns := []string{
		"", "()", "()*", "()+", "()?", "|", "a|", "|a", "a||b",
		"a", "b", "ab", "a|b", "a*", "a+", "a?", "ab*", "(ab)*",
		"a(b|a)*", "(a|b)+", "((a|b)a)+", "(a*)*", "(a+)?", "(a?)*",
		"a*b+", "(a|b)?a", "(a(b|a))*b", "a?b?a?", "a(b|a)b|a",
		"(a|)*", "(a|)+", "(a|)?", "(|a)*", "(|a)+", "(|a)?",
		"(a|b)*a(a|b)(a|b)",
	}
	inputs := exhaustiveStrings([]rune{'a', 'b'}, 5)

	for _, pattern := range patterns {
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
}
