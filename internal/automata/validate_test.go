package automata

import (
	"strings"
	"testing"
)

func validTestDFA() *DFA {
	return &DFA{
		NumStates: 2,
		Alphabet:  []rune{'a', 'b'},
		Delta: []map[rune]State{
			{'a': 1},
			{'b': 1},
		},
		Start:  0,
		Accept: map[State]bool{1: true},
	}
}

func TestDFAValidate(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(*DFA)
		custom       *DFA
		wantErr      bool
		wantContains string
	}{
		{
			name: "valid complete-looking partial DFA",
		},
		{
			name: "valid empty alphabet with no transitions",
			custom: &DFA{
				NumStates: 1,
				Delta:     []map[rune]State{nil},
				Start:     0,
			},
		},
		{
			name: "nil accept map is valid",
			mutate: func(d *DFA) {
				d.Accept = nil
			},
		},
		{
			name: "zero states is invalid",
			mutate: func(d *DFA) {
				d.NumStates = 0
			},
			wantErr:      true,
			wantContains: "NumStates",
		},
		{
			name: "negative states is invalid",
			mutate: func(d *DFA) {
				d.NumStates = -1
			},
			wantErr:      true,
			wantContains: "NumStates",
		},
		{
			name: "delta shorter than NumStates",
			mutate: func(d *DFA) {
				d.Delta = d.Delta[:1]
			},
			wantErr:      true,
			wantContains: "Delta",
		},
		{
			name: "delta longer than NumStates",
			mutate: func(d *DFA) {
				d.Delta = append(d.Delta, nil)
			},
			wantErr:      true,
			wantContains: "Delta",
		},
		{
			name: "negative start",
			mutate: func(d *DFA) {
				d.Start = -1
			},
			wantErr:      true,
			wantContains: "Start",
		},
		{
			name: "start equal to NumStates",
			mutate: func(d *DFA) {
				d.Start = 2
			},
			wantErr:      true,
			wantContains: "Start",
		},
		{
			name: "accepting state too high",
			mutate: func(d *DFA) {
				d.Accept[2] = true
			},
			wantErr:      true,
			wantContains: "accepting",
		},
		{
			name: "accepting state negative even with false value",
			mutate: func(d *DFA) {
				d.Accept[-1] = false
			},
			wantErr:      true,
			wantContains: "accepting",
		},
		{
			name: "duplicate alphabet rune",
			mutate: func(d *DFA) {
				d.Alphabet = []rune{'a', 'a', 'b'}
			},
			wantErr:      true,
			wantContains: "duplicate",
		},
		{
			name: "transition rune missing from alphabet",
			mutate: func(d *DFA) {
				d.Alphabet = []rune{'b'}
			},
			wantErr:      true,
			wantContains: "not in alphabet",
		},
		{
			name: "transition destination negative",
			mutate: func(d *DFA) {
				d.Delta[0]['a'] = -1
			},
			wantErr:      true,
			wantContains: "out-of-range",
		},
		{
			name: "transition destination equal to NumStates",
			mutate: func(d *DFA) {
				d.Delta[0]['a'] = 2
			},
			wantErr:      true,
			wantContains: "out-of-range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := validTestDFA()
			if tt.custom != nil {
				d = tt.custom
			}
			if tt.mutate != nil {
				tt.mutate(d)
			}
			checkValidateResult(t, d.Validate(), tt.wantErr, tt.wantContains)
		})
	}

	t.Run("nil receiver", func(t *testing.T) {
		var d *DFA
		checkValidateResult(t, d.Validate(), true, "nil")
	})
}

func validTestNFA() *NFA {
	return &NFA{
		NumStates: 2,
		Alphabet:  []rune{'a', 'b'},
		Delta: []map[rune][]State{
			{'a': {1}},
			{'b': {1}},
		},
		Epsilon: [][]State{{1}, nil},
		Start:   0,
		Accept:  map[State]bool{1: true},
	}
}

func TestNFAValidate(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(*NFA)
		custom       *NFA
		wantErr      bool
		wantContains string
	}{
		{
			name: "valid complete-looking partial NFA",
		},
		{
			name: "valid partial NFA with nil rows, maps, and slices",
			custom: &NFA{
				NumStates: 2,
				Alphabet:  []rune{'a'},
				Delta: []map[rune][]State{
					nil,
					{'a': nil},
				},
				Epsilon: [][]State{nil, nil},
				Start:   0,
				Accept:  map[State]bool{0: true},
			},
		},
		{
			name: "nil accept map is valid",
			mutate: func(n *NFA) {
				n.Accept = nil
			},
		},
		{
			name: "zero states is invalid",
			mutate: func(n *NFA) {
				n.NumStates = 0
			},
			wantErr:      true,
			wantContains: "NumStates",
		},
		{
			name: "negative states is invalid",
			mutate: func(n *NFA) {
				n.NumStates = -1
			},
			wantErr:      true,
			wantContains: "NumStates",
		},
		{
			name: "delta shorter than NumStates",
			mutate: func(n *NFA) {
				n.Delta = n.Delta[:1]
			},
			wantErr:      true,
			wantContains: "Delta",
		},
		{
			name: "delta longer than NumStates",
			mutate: func(n *NFA) {
				n.Delta = append(n.Delta, nil)
			},
			wantErr:      true,
			wantContains: "Delta",
		},
		{
			name: "epsilon shorter than NumStates",
			mutate: func(n *NFA) {
				n.Epsilon = n.Epsilon[:1]
			},
			wantErr:      true,
			wantContains: "Epsilon",
		},
		{
			name: "epsilon longer than NumStates",
			mutate: func(n *NFA) {
				n.Epsilon = append(n.Epsilon, nil)
			},
			wantErr:      true,
			wantContains: "Epsilon",
		},
		{
			name: "negative start",
			mutate: func(n *NFA) {
				n.Start = -1
			},
			wantErr:      true,
			wantContains: "Start",
		},
		{
			name: "start equal to NumStates",
			mutate: func(n *NFA) {
				n.Start = 2
			},
			wantErr:      true,
			wantContains: "Start",
		},
		{
			name: "accepting state too high",
			mutate: func(n *NFA) {
				n.Accept[2] = true
			},
			wantErr:      true,
			wantContains: "accepting",
		},
		{
			name: "accepting state negative even with false value",
			mutate: func(n *NFA) {
				n.Accept[-1] = false
			},
			wantErr:      true,
			wantContains: "accepting",
		},
		{
			name: "duplicate alphabet rune",
			mutate: func(n *NFA) {
				n.Alphabet = []rune{'a', 'a', 'b'}
			},
			wantErr:      true,
			wantContains: "duplicate",
		},
		{
			name: "transition rune missing from alphabet",
			mutate: func(n *NFA) {
				n.Alphabet = []rune{'b'}
			},
			wantErr:      true,
			wantContains: "not in alphabet",
		},
		{
			name: "transition destination negative",
			mutate: func(n *NFA) {
				n.Delta[0]['a'] = []State{-1}
			},
			wantErr:      true,
			wantContains: "out-of-range",
		},
		{
			name: "transition destination equal to NumStates",
			mutate: func(n *NFA) {
				n.Delta[0]['a'] = []State{1, 2}
			},
			wantErr:      true,
			wantContains: "out-of-range",
		},
		{
			name: "epsilon destination negative",
			mutate: func(n *NFA) {
				n.Epsilon[0] = []State{-1}
			},
			wantErr:      true,
			wantContains: "epsilon",
		},
		{
			name: "epsilon destination equal to NumStates",
			mutate: func(n *NFA) {
				n.Epsilon[1] = []State{2}
			},
			wantErr:      true,
			wantContains: "epsilon",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := validTestNFA()
			if tt.custom != nil {
				n = tt.custom
			}
			if tt.mutate != nil {
				tt.mutate(n)
			}
			checkValidateResult(t, n.Validate(), tt.wantErr, tt.wantContains)
		})
	}

	t.Run("nil receiver", func(t *testing.T) {
		var n *NFA
		checkValidateResult(t, n.Validate(), true, "nil")
	})
}

func TestValidateErrorDeterminism(t *testing.T) {
	dfa := &DFA{
		NumStates: 2,
		Alphabet:  []rune{'a', 'a'},
		Delta: []map[rune]State{
			{'z': 9, 'b': -1, 'a': 0},
			nil,
		},
		Start:  5,
		Accept: map[State]bool{3: true, 2: true, -1: false},
	}
	firstDFA := dfa.Validate()
	if firstDFA == nil {
		t.Fatal("DFA.Validate() error = nil, want validation errors")
	}
	for i := 0; i < 100; i++ {
		if got := dfa.Validate(); got == nil || got.Error() != firstDFA.Error() {
			t.Fatalf("DFA.Validate() iteration %d = %v, want stable error %q", i, got, firstDFA)
		}
	}

	nfa := &NFA{
		NumStates: 2,
		Alphabet:  []rune{'a', 'a'},
		Delta: []map[rune][]State{
			{'z': {9}, 'b': {-1}, 'a': {0}},
			nil,
		},
		Epsilon: [][]State{{5, -1}, nil},
		Start:   5,
		Accept:  map[State]bool{3: true, 2: true, -1: false},
	}
	firstNFA := nfa.Validate()
	if firstNFA == nil {
		t.Fatal("NFA.Validate() error = nil, want validation errors")
	}
	for i := 0; i < 100; i++ {
		if got := nfa.Validate(); got == nil || got.Error() != firstNFA.Error() {
			t.Fatalf("NFA.Validate() iteration %d = %v, want stable error %q", i, got, firstNFA)
		}
	}
}

func checkValidateResult(t *testing.T, err error, wantErr bool, wantContains string) {
	t.Helper()
	if (err != nil) != wantErr {
		t.Fatalf("Validate() error = %v, wantErr %v", err, wantErr)
	}
	if wantContains != "" && !strings.Contains(err.Error(), wantContains) {
		t.Errorf("Validate() error = %q, want it to contain %q", err, wantContains)
	}
}
