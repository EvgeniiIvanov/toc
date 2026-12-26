package automata

import "testing"

func TestDFAAccepts(t *testing.T) {
	// Partial DFA for a(b|c)*.
	partial := &DFA{
		NumStates: 2,
		Alphabet:  []rune{'a', 'b', 'c'},
		Delta: []map[rune]State{
			{'a': 1},
			{'b': 1, 'c': 1},
		},
		Start:  0,
		Accept: map[State]bool{1: true},
	}

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "accepts single a", input: "a", want: true},
		{name: "accepts a followed by b", input: "ab", want: true},
		{name: "accepts a followed by cb", input: "acb", want: true},
		{name: "rejects empty string when start is not accepting", input: "", want: false},
		{name: "rejects missing transition from start", input: "b", want: false},
		{name: "rejects missing transition mid-path", input: "aa", want: false},
		{name: "rejects missing transition for unknown rune", input: "ax", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := partial.Accepts(tt.input); got != tt.want {
				t.Errorf("Accepts(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestDFAAcceptsEmptyAndPartialAutomata(t *testing.T) {
	t.Run("accepts empty string when start is accepting", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 1,
			Delta:     []map[rune]State{nil},
			Start:     0,
			Accept:    map[State]bool{0: true},
		}
		if !dfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if dfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false`)
		}
	})

	t.Run("empty language rejects everything including empty string", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 1,
			Alphabet:  []rune{'a'},
			Delta:     []map[rune]State{{'a': 0}},
			Start:     0,
			Accept:    map[State]bool{},
		}
		for _, input := range []string{"", "a", "aaaa"} {
			if dfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false for empty language", input)
			}
		}
	})

	t.Run("epsilon language accepts only empty string", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 1,
			Delta:     []map[rune]State{nil},
			Start:     0,
			Accept:    map[State]bool{0: true},
		}
		if !dfa.Accepts("") {
			t.Error(`Accepts("") = false, want true for {epsilon}`)
		}
		for _, input := range []string{"a", "aa"} {
			if dfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false for {epsilon}", input)
			}
		}
	})

	t.Run("nil transition rows are partial transitions", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 2,
			Delta:     []map[rune]State{nil, nil},
			Start:     1,
			Accept:    map[State]bool{1: true},
		}
		if !dfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if dfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false`)
		}
	})

	t.Run("nonzero start ignores unrelated state zero", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune]State{
				{},
				{'a': 0},
			},
			Start:  1,
			Accept: map[State]bool{0: true},
		}
		if dfa.Accepts("") {
			t.Error(`Accepts("") = true, want false; state 0 is not the start state`)
		}
		if !dfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		if dfa.Accepts("aa") {
			t.Error(`Accepts("aa") = true, want false`)
		}
	})

	t.Run("unicode runes are consumed as runes", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 3,
			Alphabet:  []rune{'λ', 'é'},
			Delta: []map[rune]State{
				{'λ': 1},
				{'é': 2},
				{},
			},
			Start:  0,
			Accept: map[State]bool{2: true},
		}
		if !dfa.Accepts("λé") {
			t.Error(`Accepts("λé") = false, want true`)
		}
		for _, input := range []string{"λ", "λe", "é", "λéx"} {
			if dfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})
}

func TestEpsilonClosure(t *testing.T) {
	t.Run("includes seeds and follows an epsilon chain", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 4,
			Delta:     []map[rune][]State{{}, {}, {}, {}},
			// State 0 is unrelated; its epsilon edge must not be followed.
			Epsilon: [][]State{{3}, {2}, nil, nil},
		}
		got := nfa.EpsilonClosure(map[State]bool{1: true})
		want := map[State]bool{1: true, 2: true}
		assertStateSet(t, got, want)
	})

	t.Run("false-valued seeds are not members and their successors are excluded", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 4,
			Delta:     []map[rune][]State{{}, {}, {}, {}},
			Epsilon:   [][]State{{3}, {2}, nil, {2}},
		}
		got := nfa.EpsilonClosure(map[State]bool{0: false, 3: false, 1: true})
		want := map[State]bool{1: true, 2: true}
		assertStateSet(t, got, want)
	})

	t.Run("false seed reached from a true seed is included and expanded", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 4,
			Delta:     []map[rune][]State{{}, {}, {}, {}},
			Epsilon:   [][]State{nil, {2}, {3}, nil},
		}
		got := nfa.EpsilonClosure(map[State]bool{1: true, 2: false})
		want := map[State]bool{1: true, 2: true, 3: true}
		assertStateSet(t, got, want)
	})

	t.Run("terminates on epsilon cycles", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 3,
			Delta:     []map[rune][]State{{}, {}, {}},
			Epsilon:   [][]State{{1}, {0, 2}, nil},
		}
		got := nfa.EpsilonClosure(map[State]bool{0: true})
		want := map[State]bool{0: true, 1: true, 2: true}
		assertStateSet(t, got, want)
	})

	t.Run("accepts empty input when epsilon path reaches accept", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Delta:     []map[rune][]State{{}, {}},
			Epsilon:   [][]State{{1}, nil},
			Start:     0,
			Accept:    map[State]bool{1: true},
		}
		if !nfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if nfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false`)
		}
	})

	t.Run("empty active set produces empty closure", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Delta:     []map[rune][]State{{}, {}},
			Epsilon:   [][]State{{1}, nil},
		}
		for name, seeds := range map[string]map[State]bool{
			"empty map":       {},
			"nil map":         nil,
			"all-false seeds": {0: false, 1: false},
		} {
			t.Run(name, func(t *testing.T) {
				got := nfa.EpsilonClosure(seeds)
				if len(got) != 0 {
					t.Errorf("closure has %d states, want 0: %v", len(got), got)
				}
			})
		}
	})

	t.Run("does not mutate input seeds or share the result map", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Delta:     []map[rune][]State{{}, {}},
			Epsilon:   [][]State{{1}, nil},
		}
		seeds := map[State]bool{0: true}
		got := nfa.EpsilonClosure(seeds)
		assertStateSet(t, got, map[State]bool{0: true, 1: true})
		assertStateSet(t, seeds, map[State]bool{0: true})

		got[State(99)] = true
		if seeds[State(99)] {
			t.Error("mutating closure result changed the input seeds map")
		}
	})

	t.Run("out of range seeds are kept without expanding rows", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 1,
			Delta:     []map[rune][]State{{}},
			Epsilon:   [][]State{{0}},
		}
		got := nfa.EpsilonClosure(map[State]bool{State(5): true, -1: true})
		want := map[State]bool{State(5): true, -1: true}
		assertStateSet(t, got, want)
	})
}

func TestNFAAccepts(t *testing.T) {
	t.Run("epsilon chain before and after consuming a rune", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 4,
			Alphabet:  []rune{'a'},
			Delta: []map[rune][]State{
				{},
				{},
				{'a': {3}},
				{},
			},
			Epsilon: [][]State{{1}, {2}, nil, nil},
			Start:   0,
			Accept:  map[State]bool{3: true},
		}
		if !nfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		for _, input := range []string{"", "aa", "b"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})

	t.Run("epsilon cycle that reaches accept", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 3,
			Delta:     []map[rune][]State{{}, {}, {}},
			Epsilon:   [][]State{{1}, {0, 2}, nil},
			Start:     0,
			Accept:    map[State]bool{2: true},
		}
		if !nfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if nfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false`)
		}
	})

	t.Run("epsilon cycle entered after consuming a rune", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 3,
			Alphabet:  []rune{'a'},
			Delta: []map[rune][]State{
				{'a': {1}},
				{},
				{},
			},
			Epsilon: [][]State{nil, {2}, {1}},
			Start:   0,
			Accept:  map[State]bool{2: true},
		}
		if !nfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		for _, input := range []string{"", "aa"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})

	t.Run("multiple paths where only one accepts", func(t *testing.T) {
		// Language {"a", "ab"}.
		nfa := &NFA{
			NumStates: 4,
			Alphabet:  []rune{'a', 'b'},
			Delta: []map[rune][]State{
				{'a': {1, 2}},
				{'b': {3}},
				{},
				{},
			},
			Epsilon: [][]State{nil, nil, nil, nil},
			Start:   0,
			Accept:  map[State]bool{2: true, 3: true},
		}
		for _, input := range []string{"a", "ab"} {
			if !nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = false, want true", input)
			}
		}
		for _, input := range []string{"", "b", "aa", "abb"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})

	t.Run("acceptance is tested only after all runes are consumed", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 3,
			Alphabet:  []rune{'a', 'b'},
			Delta: []map[rune][]State{
				{'a': {1}},
				{'b': {2}},
				{},
			},
			Epsilon: [][]State{nil, nil, nil},
			Start:   0,
			Accept:  map[State]bool{1: true},
		}
		if !nfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		for _, input := range []string{"", "ab", "abb"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})

	t.Run("nil delta rows and nil destination slices are partial transitions", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune][]State{
				{'a': nil},
				nil,
			},
			Epsilon: [][]State{nil, nil},
			Start:   0,
			Accept:  map[State]bool{0: true},
		}
		if !nfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		for _, input := range []string{"a", "aa"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})

	t.Run("empty language rejects everything including empty string", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 1,
			Alphabet:  []rune{'a'},
			Delta:     []map[rune][]State{{'a': {0}}},
			Epsilon:   [][]State{nil},
			Start:     0,
			Accept:    map[State]bool{},
		}
		for _, input := range []string{"", "a", "aaaa"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false for empty language", input)
			}
		}
	})

	t.Run("epsilon language accepts only empty string", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 1,
			Delta:     []map[rune][]State{nil},
			Epsilon:   [][]State{nil},
			Start:     0,
			Accept:    map[State]bool{0: true},
		}
		if !nfa.Accepts("") {
			t.Error(`Accepts("") = false, want true for {epsilon}`)
		}
		for _, input := range []string{"a", "aa"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false for {epsilon}", input)
			}
		}
	})

	t.Run("nonzero start ignores epsilon edges from unrelated state zero", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 4,
			Alphabet:  []rune{'a'},
			Delta:     []map[rune][]State{{}, {}, {}, {}},
			// Start is 1; state 0 has an epsilon path to accepting state 3.
			Epsilon: [][]State{{3}, {2}, nil, nil},
			Start:   1,
			Accept:  map[State]bool{3: true},
		}
		if nfa.Accepts("") {
			t.Error(`Accepts("") = true, want false; state 0 is not reachable from start`)
		}
		if nfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false`)
		}
	})

	t.Run("unicode runes are consumed as runes", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 3,
			Alphabet:  []rune{'λ', 'é'},
			Delta: []map[rune][]State{
				{'λ': {1}},
				{'é': {2}},
				{},
			},
			Epsilon: [][]State{nil, nil, nil},
			Start:   0,
			Accept:  map[State]bool{2: true},
		}
		if !nfa.Accepts("λé") {
			t.Error(`Accepts("λé") = false, want true`)
		}
		for _, input := range []string{"", "λ", "λe", "é", "λéx"} {
			if nfa.Accepts(input) {
				t.Errorf("Accepts(%q) = true, want false", input)
			}
		}
	})
}

func TestFalseInRangeAcceptEntriesAreNotAccepting(t *testing.T) {
	t.Run("DFA", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune]State{
				{'a': 1},
				{},
			},
			Start:  0,
			Accept: map[State]bool{0: false, 1: true},
		}
		if err := dfa.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		if dfa.Accepts("") {
			t.Error(`Accepts("") = true, want false for {0: false, 1: true}`)
		}
		if !dfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		if dfa.Accepts("aa") {
			t.Error(`Accepts("aa") = true, want false`)
		}
	})

	t.Run("NFA", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune][]State{
				{'a': {1}},
				{},
			},
			Epsilon: [][]State{nil, nil},
			Start:   0,
			Accept:  map[State]bool{0: false, 1: true},
		}
		if err := nfa.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		if nfa.Accepts("") {
			t.Error(`Accepts("") = true, want false for {0: false, 1: true}`)
		}
		if !nfa.Accepts("a") {
			t.Error(`Accepts("a") = false, want true`)
		}
		if nfa.Accepts("aa") {
			t.Error(`Accepts("aa") = true, want false`)
		}
	})

	t.Run("DFA transition into false-valued accept entry", func(t *testing.T) {
		dfa := &DFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune]State{
				{'a': 1},
				{},
			},
			Start:  0,
			Accept: map[State]bool{0: true, 1: false},
		}
		if !dfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if dfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false; state 1 has Accept[1] = false`)
		}
	})

	t.Run("NFA transition into false-valued accept entry", func(t *testing.T) {
		nfa := &NFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune][]State{
				{'a': {1}},
				{},
			},
			Epsilon: [][]State{nil, nil},
			Start:   0,
			Accept:  map[State]bool{0: true, 1: false},
		}
		if !nfa.Accepts("") {
			t.Error(`Accepts("") = false, want true`)
		}
		if nfa.Accepts("a") {
			t.Error(`Accepts("a") = true, want false; state 1 has Accept[1] = false`)
		}
	})
}

func TestUniversalLanguageAcceptsAllStrings(t *testing.T) {
	dfa := &DFA{
		NumStates: 1,
		Alphabet:  []rune{'a', 'b'},
		Delta: []map[rune]State{
			{'a': 0, 'b': 0},
		},
		Start:  0,
		Accept: map[State]bool{0: true},
	}
	nfa := &NFA{
		NumStates: 1,
		Alphabet:  []rune{'a', 'b'},
		Delta: []map[rune][]State{
			{'a': {0}, 'b': {0}},
		},
		Epsilon: [][]State{nil},
		Start:   0,
		Accept:  map[State]bool{0: true},
	}

	for _, input := range allStringsUpTo([]rune{'a', 'b'}, 4) {
		if !dfa.Accepts(input) {
			t.Errorf("DFA.Accepts(%q) = false, want true for universal language", input)
		}
		if !nfa.Accepts(input) {
			t.Errorf("NFA.Accepts(%q) = false, want true for universal language", input)
		}
	}

	// Sigma is {a, b} and delta is partial: runes outside Sigma have no
	// transitions and must be rejected even by a Sigma* automaton.
	for _, input := range []string{"c", "ac"} {
		if dfa.Accepts(input) {
			t.Errorf("DFA.Accepts(%q) = true, want false for out-of-alphabet input", input)
		}
		if nfa.Accepts(input) {
			t.Errorf("NFA.Accepts(%q) = true, want false for out-of-alphabet input", input)
		}
	}
}

func TestEpsilonClosureIdempotenceAndMonotonicity(t *testing.T) {
	nfas := []struct {
		name string
		nfa  *NFA
	}{
		{
			name: "acyclic branching epsilon graph",
			nfa: &NFA{
				NumStates: 4,
				Delta:     []map[rune][]State{{}, {}, {}, {}},
				Epsilon:   [][]State{{1, 2}, {3}, nil, nil},
			},
		},
		{
			name: "epsilon cycle with exit",
			nfa: &NFA{
				NumStates: 4,
				Delta:     []map[rune][]State{{}, {}, {}, {}},
				Epsilon:   [][]State{{1}, {2}, {0, 3}, nil},
			},
		},
	}

	seeds := make([]map[State]bool, 0, 16)
	for mask := 0; mask < 1<<4; mask++ {
		set := make(map[State]bool)
		for s := 0; s < 4; s++ {
			if mask&(1<<s) != 0 {
				set[State(s)] = true
			}
		}
		seeds = append(seeds, set)
	}

	for _, tt := range nfas {
		t.Run(tt.name, func(t *testing.T) {
			closures := make([]map[State]bool, len(seeds))
			for i, seed := range seeds {
				closure := tt.nfa.EpsilonClosure(seed)
				closures[i] = closure
				if idempotent := tt.nfa.EpsilonClosure(closure); !equalStateSet(idempotent, closure) {
					t.Fatalf("closure not idempotent for seeds %v: first=%v second=%v", seed, closure, idempotent)
				}
			}
			for i, left := range seeds {
				for j, right := range seeds {
					if !isStateSubset(left, right) {
						continue
					}
					if !isStateSubset(closures[i], closures[j]) {
						t.Fatalf("closure not monotone: seeds %v subset %v but closures %v and %v are not ordered",
							left, right, closures[i], closures[j])
					}
				}
			}
		})
	}
}

func TestNFAConsumingSelfLoopAcceptsRepeatedSymbols(t *testing.T) {
	nfa := &NFA{
		NumStates: 1,
		Alphabet:  []rune{'a'},
		Delta: []map[rune][]State{
			{'a': {0}},
		},
		Epsilon: [][]State{nil},
		Start:   0,
		Accept:  map[State]bool{0: true},
	}
	for _, input := range []string{"", "a", "aa", "aaaaa"} {
		if !nfa.Accepts(input) {
			t.Errorf("Accepts(%q) = false, want true", input)
		}
	}
	for _, input := range []string{"b", "ab", "aaab"} {
		if nfa.Accepts(input) {
			t.Errorf("Accepts(%q) = true, want false", input)
		}
	}
}

func allStringsUpTo(alphabet []rune, maxLen int) []string {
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

func equalStateSet(a, b map[State]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for s := range a {
		if !b[s] {
			return false
		}
	}
	return true
}

func isStateSubset(sub, super map[State]bool) bool {
	for s := range sub {
		if !super[s] {
			return false
		}
	}
	return true
}

func assertStateSet(t *testing.T, got, want map[State]bool) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("state set size = %d, want %d; got=%v want=%v", len(got), len(want), got, want)
	}
	for s := range want {
		if !got[s] {
			t.Errorf("state set missing %d; got=%v want=%v", s, got, want)
		}
	}
	for s := range got {
		if !want[s] {
			t.Errorf("state set has unexpected %d; got=%v want=%v", s, got, want)
		}
	}
}
