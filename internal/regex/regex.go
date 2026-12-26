// Package regex parses the PLAN regular-expression subset and compiles it to
// an epsilon-NFA in internal/automata using Thompson's construction.
//
// Supported grammar:
//
//	regex         := alternation
//	alternation   := concatenation ('|' concatenation)*
//	concatenation := repetition*
//	repetition    := atom ('*' | '+' | '?')?
//	atom          := literal | '(' alternation ')'
//	literal       := any rune except '|', '*', '+', '?', '(', ')', '\'
//	               | '\' any rune
//
// Precedence from highest to lowest is postfix repetition, concatenation, and
// alternation. Character classes, anchors, counted repetition {m,n}, lookaround,
// and backreferences are intentionally unsupported; their punctuation is
// treated as a literal rune unless it is one of the supported operators.
//
// Policies:
//   - The empty pattern, empty groups such as "()", and empty alternatives
//     such as "a|", "|a", or "|" denote the language {ε}. The syntax has no
//     notation for the empty language ∅.
//   - Whitespace is significant and matches itself literally.
//   - A backslash quotes the immediately following rune literally (for example
//     "\*" matches '*', "\\" matches '\', and "\a" matches 'a'). No C-style
//     escapes are interpreted, and a trailing backslash is a syntax error.
//   - Postfix operators cannot be stacked without parentheses: "a**" and
//     "a+?" are syntax errors. Group them instead, for example "(a*)*" or
//     "(a+)?". This avoids ambiguity with non-greedy quantifier syntax from
//     other regex dialects.
package regex

import (
	"slices"

	"github.com/EvgeniiIvanov/toc/internal/automata"
)

// Compile parses pattern and compiles it into a Thompson epsilon-NFA.
// It returns an error for malformed patterns without partially built output.
func Compile(pattern string) (*automata.NFA, error) {
	root, err := parse(pattern)
	if err != nil {
		return nil, err
	}

	b := newNFABuilder()
	frag := root.compile(b)

	alphabet := make([]rune, 0, len(b.alphabet))
	for r := range b.alphabet {
		alphabet = append(alphabet, r)
	}
	slices.Sort(alphabet)

	return &automata.NFA{
		NumStates: len(b.delta),
		Alphabet:  alphabet,
		Delta:     b.delta,
		Epsilon:   b.epsilon,
		Start:     frag.start,
		Accept:    map[automata.State]bool{frag.accept: true},
	}, nil
}
