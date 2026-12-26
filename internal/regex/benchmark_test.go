package regex

import (
	"fmt"
	"strings"
	"testing"
)

// BenchmarkNFAvsBacktracking compares active-set NFA simulation with a
// benchmark-only naive recursive backtracking matcher on expanded forms of
// (a?){n}a{n}. The parser does not support counted repetition, so the patterns
// are written out explicitly. The size family stays small so ordinary benchmark
// runs complete in sensible time. Benchmark timings are measurements only, not
// assertions.
func BenchmarkNFAvsBacktracking(b *testing.B) {
	for _, n := range []int{10, 15, 20, 25} {
		pattern := strings.Repeat("(a?)", n) + strings.Repeat("a", n)
		input := strings.Repeat("a", n)

		nfa, err := Compile(pattern)
		if err != nil {
			b.Fatalf("Compile(n=%d): %v", n, err)
		}
		root, err := parse(pattern)
		if err != nil {
			b.Fatalf("parse(n=%d): %v", n, err)
		}
		runes := []rune(input)

		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.Run("ActiveSetNFA", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if !nfa.Accepts(input) {
						b.Fatal("NFA rejected benchmark input")
					}
				}
			})
			b.Run("NaiveBacktracking", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if !naiveMatch(root, runes) {
						b.Fatal("naive backtracking matcher rejected benchmark input")
					}
				}
			})
		})
	}
}

// naiveMatch is a deliberately naive reference matcher used by both the
// differential correctness tests and the benchmarks. It consumes the parsed
// AST from the same parser used by Compile, so it is not an independent parser
// oracle. It explores parse choices recursively with no memoization, so
// ambiguous patterns such as the expanded form of (a?){25}a{25} take
// exponential time.
func naiveMatch(root node, input []rune) bool {
	return naiveMatchFrom(root, input, 0, func(pos int) bool {
		return pos == len(input)
	})
}

func naiveMatchFrom(n node, input []rune, pos int, cont func(int) bool) bool {
	switch n := n.(type) {
	case epsilonNode:
		return cont(pos)
	case literalNode:
		return pos < len(input) && input[pos] == n.r && cont(pos+1)
	case concatNode:
		return naiveMatchFrom(n.left, input, pos, func(p int) bool {
			return naiveMatchFrom(n.right, input, p, cont)
		})
	case altNode:
		return naiveMatchFrom(n.left, input, pos, cont) || naiveMatchFrom(n.right, input, pos, cont)
	case starNode:
		return naiveMatchStar(n.sub, input, pos, cont)
	case plusNode:
		return naiveMatchFrom(n.sub, input, pos, func(p int) bool {
			return naiveMatchStar(n.sub, input, p, cont)
		})
	case questionNode:
		return naiveMatchFrom(n.sub, input, pos, cont) || cont(pos)
	}
	return false
}

func naiveMatchStar(sub node, input []rune, pos int, cont func(int) bool) bool {
	if naiveMatchFrom(sub, input, pos, func(p int) bool {
		if p == pos {
			return false
		}
		return naiveMatchStar(sub, input, p, cont)
	}) {
		return true
	}
	return cont(pos)
}
