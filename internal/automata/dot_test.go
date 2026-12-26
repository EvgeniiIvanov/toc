package automata

import "testing"

func TestDFADOT(t *testing.T) {
	d := &DFA{
		NumStates: 2,
		Alphabet:  []rune{'b', 'a'},
		Delta: []map[rune]State{
			{'b': 0, 'a': 1},
			{'b': 1, 'a': 1},
		},
		Start:  0,
		Accept: map[State]bool{1: true},
	}

	want := `digraph dfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  start -> q0;
  q0 -> q1 [label="a"];
  q0 -> q0 [label="b"];
  q1 -> q1 [label="a"];
  q1 -> q1 [label="b"];
}
`

	for i := 0; i < 100; i++ {
		got, err := d.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch on iteration %d:\ngot:\n%s\nwant:\n%s", i, got, want)
		}
	}
}

func TestDFADOTIncludesAllStatesAndPartialTransitions(t *testing.T) {
	d := &DFA{
		NumStates: 3,
		Alphabet:  []rune{'a'},
		Delta: []map[rune]State{
			nil,
			{},
			{'a': 0},
		},
		Start:  1,
		Accept: map[State]bool{1: true},
	}
	want := `digraph dfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  q2 [shape=circle];
  start -> q1;
  q2 -> q0 [label="a"];
}
`
	got, err := d.DOT()
	if err != nil {
		t.Fatalf("DOT() error: %v", err)
	}
	if got != want {
		t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestDFADOTEscapesLabels(t *testing.T) {
	d := &DFA{
		NumStates: 1,
		Alphabet:  []rune{'\n', '"', '\\'},
		Delta: []map[rune]State{
			{'"': 0, '\\': 0, '\n': 0},
		},
		Start:  0,
		Accept: map[State]bool{0: true},
	}
	want := `digraph dfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
  q0 -> q0 [label="\n"];
  q0 -> q0 [label="\""];
  q0 -> q0 [label="\\"];
}
`
	got, err := d.DOT()
	if err != nil {
		t.Fatalf("DOT() error: %v", err)
	}
	if got != want {
		t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestDFADOTRejectsInvalidAutomaton(t *testing.T) {
	d := &DFA{
		NumStates: 0,
	}
	got, err := d.DOT()
	if err == nil {
		t.Fatal("DOT() error = nil, want validation error")
	}
	if got != "" {
		t.Errorf("DOT() output = %q, want empty on error", got)
	}
}

func TestNFADOT(t *testing.T) {
	n := &NFA{
		NumStates: 3,
		Alphabet:  []rune{'λ', 'a'},
		Delta: []map[rune][]State{
			{'λ': {2}, 'a': {2, 1, 2}},
			{},
			{'a': {1}},
		},
		Epsilon: [][]State{
			{2, 1, 2},
			{2},
			nil,
		},
		Start:  0,
		Accept: map[State]bool{2: true, 1: true},
	}

	want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  q2 [shape=doublecircle];
  start -> q0;
  q0 -> q1 [label="ε"];
  q0 -> q2 [label="ε"];
  q0 -> q1 [label="a"];
  q0 -> q2 [label="a"];
  q0 -> q2 [label="λ"];
  q1 -> q2 [label="ε"];
  q2 -> q1 [label="a"];
}
`

	for i := 0; i < 100; i++ {
		got, err := n.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch on iteration %d:\ngot:\n%s\nwant:\n%s", i, got, want)
		}
	}
}

func TestNFADOTEscapesLabels(t *testing.T) {
	n := &NFA{
		NumStates: 1,
		Alphabet:  []rune{'\\', '"'},
		Delta: []map[rune][]State{
			{'\\': {0}, '"': {0}},
		},
		Epsilon: [][]State{{0}},
		Start:   0,
		Accept:  map[State]bool{0: true},
	}
	want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
  q0 -> q0 [label="ε"];
  q0 -> q0 [label="\""];
  q0 -> q0 [label="\\"];
}
`
	got, err := n.DOT()
	if err != nil {
		t.Fatalf("DOT() error: %v", err)
	}
	if got != want {
		t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestNFADOTRejectsInvalidAutomaton(t *testing.T) {
	n := &NFA{
		NumStates: 2,
		Delta:     []map[rune][]State{{}},
		Epsilon:   [][]State{{}, {}},
		Start:     0,
	}
	got, err := n.DOT()
	if err == nil {
		t.Fatal("DOT() error = nil, want validation error")
	}
	if got != "" {
		t.Errorf("DOT() output = %q, want empty on error", got)
	}
}
