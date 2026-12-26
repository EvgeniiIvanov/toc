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
