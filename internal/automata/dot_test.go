package automata

import (
	"os/exec"
	"strings"
	"testing"
)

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
  q0 -> q0 [label="U+000A"];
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

func TestDOTLabelsRenderVisibleForms(t *testing.T) {
	runes := []rune{'\x01', '\t', '\n', '\r', ' ', '"', '\\', '\x7f', '\u0085', 'é', 'ε'}
	delta := make(map[rune][]State, len(runes))
	for _, r := range runes {
		delta[r] = []State{0}
	}
	n := &NFA{
		NumStates: 1,
		Alphabet:  runes,
		Delta:     []map[rune][]State{delta},
		Epsilon:   [][]State{{0}},
		Start:     0,
		Accept:    map[State]bool{0: true},
	}

	want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
  q0 -> q0 [label="ε"];
  q0 -> q0 [label="U+0001"];
  q0 -> q0 [label="TAB"];
  q0 -> q0 [label="U+000A"];
  q0 -> q0 [label="U+000D"];
  q0 -> q0 [label="SPACE"];
  q0 -> q0 [label="\""];
  q0 -> q0 [label="\\"];
  q0 -> q0 [label="U+007F"];
  q0 -> q0 [label="U+0085"];
  q0 -> q0 [label="é"];
  q0 -> q0 [label="U+03B5"];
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

func TestDOTLabelsDisambiguateCombiningMarkAndLatinOpenE(t *testing.T) {
	runes := []rune{'\u0301', 'ɛ', 'ε'}
	delta := make(map[rune][]State, len(runes))
	for _, r := range runes {
		delta[r] = []State{0}
	}
	n := &NFA{
		NumStates: 1,
		Alphabet:  runes,
		Delta:     []map[rune][]State{delta},
		Epsilon:   [][]State{{0}},
		Start:     0,
		Accept:    map[State]bool{0: true},
	}

	want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
  q0 -> q0 [label="ε"];
  q0 -> q0 [label="U+025B"];
  q0 -> q0 [label="U+0301"];
  q0 -> q0 [label="U+03B5"];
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

func TestDOTLabelsRenderInvisibleBlankAndConfusableRunes(t *testing.T) {
	runes := []rune{
		'\u3164', '\u115F', '\u1160', '\uFFA0', '\u2800',
		'\u03F5', '\u212F', '\u00A0', '\u3000', 'ε', 'ɛ', '\u0301',
	}
	delta := make(map[rune][]State, len(runes))
	for _, r := range runes {
		delta[r] = []State{0}
	}
	n := &NFA{
		NumStates: 1,
		Alphabet:  runes,
		Delta:     []map[rune][]State{delta},
		Epsilon:   [][]State{{0}},
		Start:     0,
		Accept:    map[State]bool{0: true},
	}

	want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
  q0 -> q0 [label="ε"];
  q0 -> q0 [label="U+00A0"];
  q0 -> q0 [label="U+025B"];
  q0 -> q0 [label="U+0301"];
  q0 -> q0 [label="U+03B5"];
  q0 -> q0 [label="U+03F5"];
  q0 -> q0 [label="U+115F"];
  q0 -> q0 [label="U+1160"];
  q0 -> q0 [label="U+212F"];
  q0 -> q0 [label="U+2800"];
  q0 -> q0 [label="U+3000"];
  q0 -> q0 [label="U+3164"];
  q0 -> q0 [label="U+FFA0"];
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

func TestDOTIgnoresFalseInRangeAcceptEntries(t *testing.T) {
	t.Run("DFA", func(t *testing.T) {
		d := &DFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune]State{
				{'a': 1},
				{},
			},
			Start:  0,
			Accept: map[State]bool{0: false, 1: true},
		}
		want := `digraph dfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  start -> q0;
  q0 -> q1 [label="a"];
}
`
		got, err := d.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("NFA", func(t *testing.T) {
		n := &NFA{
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
		want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  start -> q0;
  q0 -> q1 [label="a"];
}
`
		got, err := n.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("DFA false-valued target", func(t *testing.T) {
		d := &DFA{
			NumStates: 2,
			Alphabet:  []rune{'a'},
			Delta: []map[rune]State{
				{'a': 1},
				{},
			},
			Start:  0,
			Accept: map[State]bool{0: true, 1: false},
		}
		want := `digraph dfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  q1 [shape=circle];
  start -> q0;
  q0 -> q1 [label="a"];
}
`
		got, err := d.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("NFA false-valued target", func(t *testing.T) {
		n := &NFA{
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
		want := `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  q1 [shape=circle];
  start -> q0;
  q0 -> q1 [label="a"];
}
`
		got, err := n.DOT()
		if err != nil {
			t.Fatalf("DOT() error: %v", err)
		}
		if got != want {
			t.Fatalf("DOT() mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestDOTGraphvizParseSmoke(t *testing.T) {
	if _, err := exec.LookPath("dot"); err != nil {
		t.Skip("Graphviz dot is not installed")
	}

	n := &NFA{
		NumStates: 1,
		Alphabet:  []rune{'\x01', '\t', '\n', '\r', ' ', '"', '\\', '\x7f', 'ε'},
		Delta: []map[rune][]State{{
			'\x01': {0}, '\t': {0}, '\n': {0}, '\r': {0}, ' ': {0},
			'"': {0}, '\\': {0}, '\x7f': {0}, 'ε': {0},
		}},
		Epsilon: [][]State{{0}},
		Start:   0,
		Accept:  map[State]bool{0: true},
	}
	dot, err := n.DOT()
	if err != nil {
		t.Fatalf("DOT() error: %v", err)
	}

	cmd := exec.Command("dot", "-Tsvg")
	cmd.Stdin = strings.NewReader(dot)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dot -Tsvg failed: %v\noutput:\n%s\ninput DOT:\n%s", err, out, dot)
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
