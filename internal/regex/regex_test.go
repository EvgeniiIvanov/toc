package regex

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompileLanguage(t *testing.T) {
	tests := []struct {
		name           string
		pattern        string
		accept, reject []string
	}{
		{
			name:    "single literal",
			pattern: "a",
			accept:  []string{"a"},
			reject:  []string{"", "aa", "b"},
		},
		{
			name:    "implicit concatenation",
			pattern: "abc",
			accept:  []string{"abc"},
			reject:  []string{"", "ab", "abcd", "acb"},
		},
		{
			name:    "alternation",
			pattern: "a|b",
			accept:  []string{"a", "b"},
			reject:  []string{"", "ab", "c"},
		},
		{
			name:    "concatenation binds tighter than alternation",
			pattern: "a|bc",
			accept:  []string{"a", "bc"},
			reject:  []string{"", "ab", "abc", "b", "c"},
		},
		{
			name:    "alternation of concatenations",
			pattern: "ab|cd",
			accept:  []string{"ab", "cd"},
			reject:  []string{"", "a", "b", "c", "d", "abcd"},
		},
		{
			name:    "chained alternation",
			pattern: "a|b|c",
			accept:  []string{"a", "b", "c"},
			reject:  []string{"", "ab", "d"},
		},
		{
			name:    "postfix star",
			pattern: "a*",
			accept:  []string{"", "a", "aaaa"},
			reject:  []string{"b", "ab", "ba"},
		},
		{
			name:    "star applies to preceding atom",
			pattern: "ab*",
			accept:  []string{"a", "ab", "abbb"},
			reject:  []string{"", "b", "ba", "aab"},
		},
		{
			name:    "postfix plus",
			pattern: "a+",
			accept:  []string{"a", "aa", "aaa"},
			reject:  []string{"", "b", "ab"},
		},
		{
			name:    "postfix question mark",
			pattern: "a?",
			accept:  []string{"", "a"},
			reject:  []string{"aa", "b"},
		},
		{
			name:    "grouped star",
			pattern: "(ab)*",
			accept:  []string{"", "ab", "abab", "ababab"},
			reject:  []string{"a", "b", "aba", "abba"},
		},
		{
			name:    "concatenation with grouped star",
			pattern: "a(b|c)*",
			accept:  []string{"a", "ab", "ac", "abcb", "accc"},
			reject:  []string{"", "b", "c", "aab", "abca"},
		},
		{
			name:    "grouped plus",
			pattern: "(a|b)+",
			accept:  []string{"a", "b", "ab", "ba", "abba"},
			reject:  []string{"", "c", "abc"},
		},
		{
			name:    "nested groups with plus",
			pattern: "((a|b)c)+",
			accept:  []string{"ac", "bc", "acbc", "bcac"},
			reject:  []string{"", "a", "b", "c", "acb", "abc"},
		},
		{
			name:    "parenthesized star of star",
			pattern: "(a*)*",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b", "ab"},
		},
		{
			name:    "parenthesized optional plus",
			pattern: "(a+)?",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b", "ab"},
		},
		{
			name:    "grouped concatenation with plus",
			pattern: "(ab?)+",
			accept:  []string{"a", "ab", "aa", "aab", "aba", "abab"},
			reject:  []string{"", "b", "abb", "ba"},
		},
		{
			name:    "star and plus combined",
			pattern: "a*b+",
			accept:  []string{"b", "ab", "aab", "abb", "aaabbb"},
			reject:  []string{"", "a", "ba", "bba"},
		},
		{
			name:    "optional before literal",
			pattern: "(a|b)?c",
			accept:  []string{"c", "ac", "bc"},
			reject:  []string{"", "abc", "cc", "a"},
		},
		{
			name:    "nested groups with trailing literal",
			pattern: "(a(b|c))*d",
			accept:  []string{"d", "abd", "acd", "abacd", "acabd", "ababd"},
			reject:  []string{"", "ab", "abdab", "abcd", "abdacd", "acbbd"},
		},
		{
			name:    "combined nested groups",
			pattern: "((a|b)(c|d))*",
			accept:  []string{"", "ac", "bd", "acbd", "bdbd"},
			reject:  []string{"a", "c", "acb", "abcd"},
		},
		{
			name:    "sequence of optionals",
			pattern: "a?b?c?",
			accept:  []string{"", "a", "b", "c", "ab", "abc", "bc", "ac"},
			reject:  []string{"aa", "ba", "abcd"},
		},
		{
			name:    "alternation with concatenated branches",
			pattern: "a(b|c)d|e",
			accept:  []string{"abd", "acd", "e"},
			reject:  []string{"", "ad", "abcd", "ae", "a"},
		},
		{
			name:    "dot is a literal rune",
			pattern: "a.b",
			accept:  []string{"a.b"},
			reject:  []string{"axb", "ab", "a..b"},
		},
		{
			name:    "unicode alternation",
			pattern: "λ|é",
			accept:  []string{"λ", "é"},
			reject:  []string{"", "λé", "à"},
		},
		{
			name:    "unicode with quantifiers",
			pattern: "α+β?",
			accept:  []string{"α", "αα", "αβ", "ααβ"},
			reject:  []string{"", "β", "αβα", "a"},
		},
		{
			name:    "unicode concatenation and groups",
			pattern: "(λé)?",
			accept:  []string{"", "λé"},
			reject:  []string{"λ", "é", "λéλé"},
		},
		{
			name:    "unicode literals with star",
			pattern: "日本*",
			accept:  []string{"日", "日本", "日本本"},
			reject:  []string{"", "本", "日本語"},
		},
		{
			name:    "empty pattern is epsilon",
			pattern: "",
			accept:  []string{""},
			reject:  []string{"a", " "},
		},
		{
			name:    "empty group is epsilon",
			pattern: "()",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "trailing empty alternative is epsilon",
			pattern: "a|",
			accept:  []string{"", "a"},
			reject:  []string{"aa", "b"},
		},
		{
			name:    "leading empty alternative is epsilon",
			pattern: "|a",
			accept:  []string{"", "a"},
			reject:  []string{"aa", "b"},
		},
		{
			name:    "only alternation is epsilon",
			pattern: "|",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "multiple empty alternatives are epsilon",
			pattern: "a||b",
			accept:  []string{"", "a", "b"},
			reject:  []string{"ab", "c"},
		},
		{
			name:    "whitespace is a literal rune",
			pattern: " ",
			accept:  []string{" "},
			reject:  []string{"", "a"},
		},
		{
			name:    "internal whitespace is significant",
			pattern: "a b",
			accept:  []string{"a b"},
			reject:  []string{"", "ab", "a  b"},
		},
		{
			name:    "escaped star",
			pattern: `\*`,
			accept:  []string{"*"},
			reject:  []string{"", "a", "**"},
		},
		{
			name:    "escaped star inside concatenation",
			pattern: `a\*b`,
			accept:  []string{"a*b"},
			reject:  []string{"ab", "a**b", "aaab"},
		},
		{
			name:    "escaped operators",
			pattern: `\+\?\||\(\)`,
			accept:  []string{"+?|", "()"},
			reject:  []string{"", "+?", "( )"},
		},
		{
			name:    "escaped backslash",
			pattern: `\\`,
			accept:  []string{`\`},
			reject:  []string{"", "/", `\\`},
		},
		{
			name:    "escaped backslash followed by star",
			pattern: `\\*`,
			accept:  []string{"", `\`, `\\`},
			reject:  []string{"/", "a"},
		},
		{
			name:    "escaped non-metacharacter is literal",
			pattern: `\a`,
			accept:  []string{"a"},
			reject:  []string{`\a`, ""},
		},
		{
			name:    "backslash does not introduce C-style escapes",
			pattern: `\n`,
			accept:  []string{"n"},
			reject:  []string{"\n", ""},
		},
		{
			name:    "counted repetition punctuation is literal",
			pattern: "a{2}",
			accept:  []string{"a{2}"},
			reject:  []string{"aa", "a", ""},
		},
		{
			name:    "character class punctuation is literal",
			pattern: "[ab]",
			accept:  []string{"[ab]"},
			reject:  []string{"a", "b", "ab"},
		},
		{
			name:    "anchor punctuation is literal",
			pattern: "^a$",
			accept:  []string{"^a$"},
			reject:  []string{"a", "", "a$"},
		},
		{
			name:    "backreference syntax is an escaped literal",
			pattern: `a\1`,
			accept:  []string{"a1"},
			reject:  []string{"aa", `a\1`, "a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLanguage(t, tt.pattern, tt.accept, tt.reject)
		})
	}
}

func TestCompileSyntaxErrors(t *testing.T) {
	tests := []struct {
		name         string
		pattern      string
		wantContains string
	}{
		{name: "unclosed group at end", pattern: "(", wantContains: "missing closing ')'"},
		{name: "unclosed group with content", pattern: "(a", wantContains: "missing closing ')'"},
		{name: "unclosed nested group", pattern: "((a|b)", wantContains: "missing closing ')'"},
		{name: "unmatched closing paren", pattern: ")", wantContains: "unexpected ')'"},
		{name: "trailing closing paren", pattern: "a)", wantContains: "unexpected ')'"},
		{name: "extra closing paren", pattern: "(a))", wantContains: "unexpected ')'"},
		{name: "leading star", pattern: "*", wantContains: "unexpected repetition"},
		{name: "leading plus", pattern: "+a", wantContains: "unexpected repetition"},
		{name: "leading question mark", pattern: "?a", wantContains: "unexpected repetition"},
		{name: "star after empty alternative", pattern: "a|*", wantContains: "unexpected repetition"},
		{name: "star inside empty group", pattern: "(*)", wantContains: "unexpected repetition"},
		{name: "nested star", pattern: "a**", wantContains: "nested repetition"},
		{name: "nested plus", pattern: "a++", wantContains: "nested repetition"},
		{name: "nested question mark", pattern: "a??", wantContains: "nested repetition"},
		{name: "non-greedy syntax is rejected", pattern: "a+?", wantContains: "nested repetition"},
		{name: "star plus is rejected", pattern: "a*+", wantContains: "nested repetition"},
		{name: "lookahead syntax is rejected", pattern: "(?=a)", wantContains: "unexpected repetition"},
		{name: "trailing backslash", pattern: `\`, wantContains: "trailing backslash"},
		{name: "trailing backslash after literal", pattern: `a\`, wantContains: "trailing backslash"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nfa, err := Compile(tt.pattern)
			if err == nil {
				t.Fatalf("Compile(%q) error = nil, want syntax error", tt.pattern)
			}
			if nfa != nil {
				t.Errorf("Compile(%q) returned non-nil NFA on error", tt.pattern)
			}
			if !strings.Contains(err.Error(), tt.wantContains) {
				t.Errorf("Compile(%q) error = %q, want it to contain %q", tt.pattern, err, tt.wantContains)
			}
			if !strings.HasPrefix(err.Error(), "regex: ") {
				t.Errorf("Compile(%q) error = %q, want prefix %q", tt.pattern, err, "regex: ")
			}
		})
	}
}

func TestCompileProducesValidDeterministicNFA(t *testing.T) {
	patterns := []string{
		"",
		"a",
		"a|b*c+",
		"(λ|é)?",
		`\(a\)\\`,
		"((a|b)*c)+d?",
	}
	for _, pattern := range patterns {
		t.Run(pattern, func(t *testing.T) {
			first, err := Compile(pattern)
			if err != nil {
				t.Fatalf("Compile(%q) error: %v", pattern, err)
			}
			if err := first.Validate(); err != nil {
				t.Fatalf("Compile(%q) NFA is invalid: %v", pattern, err)
			}
			firstDOT, err := first.DOT()
			if err != nil {
				t.Fatalf("DOT() after Compile(%q) error: %v", pattern, err)
			}

			second, err := Compile(pattern)
			if err != nil {
				t.Fatalf("second Compile(%q) error: %v", pattern, err)
			}
			if !reflect.DeepEqual(first, second) {
				t.Errorf("Compile(%q) produced different NFAs across runs", pattern)
			}
			secondDOT, err := second.DOT()
			if err != nil {
				t.Fatalf("second DOT() after Compile(%q) error: %v", pattern, err)
			}
			if firstDOT != secondDOT {
				t.Errorf("Compile(%q) produced different DOT output across runs:\nfirst:\n%s\nsecond:\n%s", pattern, firstDOT, secondDOT)
			}
		})
	}
}

func TestCompileDOTThompsonEpsilonSelfLoop(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "star of empty group produces epsilon self-loop",
			pattern: "()*",
			want: `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  q2 [shape=circle];
  start -> q0;
  q0 -> q1 [label="ε"];
  q0 -> q2 [label="ε"];
  q2 -> q1 [label="ε"];
  q2 -> q2 [label="ε"];
}
`,
		},
		{
			name:    "star of nullable alternation",
			pattern: "(a|)*",
			want: `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  q2 [shape=circle];
  q3 [shape=circle];
  q4 [shape=circle];
  q5 [shape=circle];
  q6 [shape=circle];
  start -> q0;
  q0 -> q1 [label="ε"];
  q0 -> q2 [label="ε"];
  q2 -> q4 [label="ε"];
  q2 -> q6 [label="ε"];
  q3 -> q1 [label="ε"];
  q3 -> q2 [label="ε"];
  q4 -> q5 [label="a"];
  q5 -> q3 [label="ε"];
  q6 -> q3 [label="ε"];
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nfa, err := Compile(tt.pattern)
			if err != nil {
				t.Fatalf("Compile(%q) error: %v", tt.pattern, err)
			}
			got, err := nfa.DOT()
			if err != nil {
				t.Fatalf("DOT() after Compile(%q) error: %v", tt.pattern, err)
			}
			if got != tt.want {
				t.Fatalf("DOT() after Compile(%q) mismatch:\ngot:\n%s\nwant:\n%s", tt.pattern, got, tt.want)
			}
		})
	}
}

func TestCompilePostfixOnEmptyConstructs(t *testing.T) {
	tests := []struct {
		name           string
		pattern        string
		accept, reject []string
	}{
		{
			name:    "star of empty group",
			pattern: "()*",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "plus of empty group",
			pattern: "()+",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "question mark of empty group",
			pattern: "()?",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "star of empty alternative",
			pattern: "(|)*",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "plus of empty alternative",
			pattern: "(|)+",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "question mark of empty alternative",
			pattern: "(|)?",
			accept:  []string{""},
			reject:  []string{"a"},
		},
		{
			name:    "star of trailing empty alternative",
			pattern: "(a|)*",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b"},
		},
		{
			name:    "plus of trailing empty alternative",
			pattern: "(a|)+",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b"},
		},
		{
			name:    "question mark of trailing empty alternative",
			pattern: "(a|)?",
			accept:  []string{"", "a"},
			reject:  []string{"aa", "b"},
		},
		{
			name:    "star of leading empty alternative",
			pattern: "(|a)*",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b"},
		},
		{
			name:    "plus of leading empty alternative",
			pattern: "(|a)+",
			accept:  []string{"", "a", "aa"},
			reject:  []string{"b"},
		},
		{
			name:    "question mark of leading empty alternative",
			pattern: "(|a)?",
			accept:  []string{"", "a"},
			reject:  []string{"aa", "b"},
		},
		{
			name:    "star of multiple empty alternatives",
			pattern: "(a||b)*",
			accept:  []string{"", "a", "b", "ab", "ba"},
			reject:  []string{"c"},
		},
		{
			name:    "nested postfix on empty constructs",
			pattern: "((|)*)+",
			accept:  []string{""},
			reject:  []string{"a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLanguage(t, tt.pattern, tt.accept, tt.reject)
		})
	}
}

func TestCompileBlowupShapedPattern(t *testing.T) {
	// (a|b)*a(a|b)(a|b) accepts strings over {a, b} of length at least 3
	// whose third rune from the end is 'a', exercising the active-set NFA
	// simulation on the PLAN blowup-shaped pattern.
	const pattern = "(a|b)*a(a|b)(a|b)"
	accept := []string{
		"aaa", "aab", "aba", "abb",
		"aaaa", "baaa", "abaaa", "ababa", "bbaaa",
	}
	reject := []string{
		"", "a", "aa", "ab", "ba", "bb",
		"baa", "bab", "bba", "bbb", "abaa", "bbba",
		"abbaa", "abbab", "bbbaa", "bbbbb",
	}
	assertLanguage(t, pattern, accept, reject)
}

func assertLanguage(t *testing.T, pattern string, accept, reject []string) {
	t.Helper()
	nfa, err := Compile(pattern)
	if err != nil {
		t.Fatalf("Compile(%q) error: %v", pattern, err)
	}
	if err := nfa.Validate(); err != nil {
		t.Fatalf("Compile(%q) produced invalid NFA: %v", pattern, err)
	}
	for _, input := range accept {
		if !nfa.Accepts(input) {
			t.Errorf("Compile(%q).Accepts(%q) = false, want true", pattern, input)
		}
	}
	for _, input := range reject {
		if nfa.Accepts(input) {
			t.Errorf("Compile(%q).Accepts(%q) = true, want false", pattern, input)
		}
	}
}
