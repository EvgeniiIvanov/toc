package automata

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// epsilonDOTLabel is the label used for epsilon transitions in DOT output.
const epsilonDOTLabel = "ε"

// DOT renders d as a deterministic Graphviz DOT digraph.
//
// States are declared in ascending State order, accepting states use the
// doublecircle shape, and the start state is marked by a point node named
// "start". Outgoing edges are emitted in ascending rune order. The input is
// validated first, so malformed automata return an error instead of producing
// misleading output.
func (d *DFA) DOT() (string, error) {
	if err := d.Validate(); err != nil {
		return "", fmt.Errorf("dot: %w", err)
	}

	var b strings.Builder
	b.WriteString("digraph dfa {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=circle];\n")
	b.WriteString("  start [shape=point];\n")
	for s := State(0); s < State(d.NumStates); s++ {
		shape := "circle"
		if d.Accept[s] {
			shape = "doublecircle"
		}
		fmt.Fprintf(&b, "  %s [shape=%s];\n", stateID(s), shape)
	}
	fmt.Fprintf(&b, "  start -> %s;\n", stateID(d.Start))
	for s := State(0); s < State(d.NumStates); s++ {
		for _, r := range sortedRunes(d.Delta[s]) {
			to := d.Delta[s][r]
			fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", stateID(s), stateID(to), dotRuneLabel(r))
		}
	}
	b.WriteString("}\n")
	return b.String(), nil
}

// DOT renders n as a deterministic Graphviz DOT digraph.
//
// States are declared in ascending State order, accepting states use the
// doublecircle shape, and the start state is marked by a point node named
// "start". For each state, epsilon edges are emitted first, then labeled
// edges in ascending rune order; targets and epsilon destinations are sorted
// and deduplicated. The input is validated first, so malformed automata
// return an error instead of producing misleading output.
func (n *NFA) DOT() (string, error) {
	if err := n.Validate(); err != nil {
		return "", fmt.Errorf("dot: %w", err)
	}

	var b strings.Builder
	b.WriteString("digraph nfa {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=circle];\n")
	b.WriteString("  start [shape=point];\n")
	for s := State(0); s < State(n.NumStates); s++ {
		shape := "circle"
		if n.Accept[s] {
			shape = "doublecircle"
		}
		fmt.Fprintf(&b, "  %s [shape=%s];\n", stateID(s), shape)
	}
	fmt.Fprintf(&b, "  start -> %s;\n", stateID(n.Start))
	for s := State(0); s < State(n.NumStates); s++ {
		for _, to := range sortedUniqueStates(n.Epsilon[s]) {
			fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", stateID(s), stateID(to), epsilonDOTLabel)
		}
		for _, r := range sortedRunes(n.Delta[s]) {
			for _, to := range sortedUniqueStates(n.Delta[s][r]) {
				fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", stateID(s), stateID(to), dotRuneLabel(r))
			}
		}
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func stateID(s State) string {
	return fmt.Sprintf("q%d", s)
}

func sortedUniqueStates(states []State) []State {
	if len(states) == 0 {
		return nil
	}
	out := slices.Clone(states)
	slices.Sort(out)
	return slices.Compact(out)
}

// dotRuneLabel renders a consuming transition rune as a DOT label literal.
// Printable runes are kept as themselves, except combining marks (Unicode
// category M), default-ignorable or blank characters, and epsilon-like
// confusables, which have no distinct visible form and are rendered as U+XXXX.
// Whitespace and non-printable runes use visible names or U+XXXX escapes so
// Graphviz formatting escapes (such as \n) are never confused with input
// symbols. A literal epsilon rune is rendered as U+03B5, Latin small letter
// open e as U+025B, Greek lunate epsilon as U+03F5, and script small e as
// U+212F so none can be mistaken for a true epsilon transition labeled ε.
func dotRuneLabel(r rune) string {
	switch r {
	case ' ':
		return "SPACE"
	case '\t':
		return "TAB"
	case 'ε':
		return "U+03B5"
	case 'ɛ':
		return "U+025B"
	case '\u03F5':
		return "U+03F5"
	case '\u212F':
		return "U+212F"
	}
	if !unicode.IsPrint(r) || unicode.IsMark(r) || isInvisibleDOTRune(r) {
		return fmt.Sprintf("U+%04X", r)
	}
	switch r {
	case '\\':
		return `\\`
	case '"':
		return `\"`
	}
	return string(r)
}

// isInvisibleDOTRune reports whether r is U+2800 or belongs to Unicode
// Other_Default_Ignorable_Code_Point (for example the Hangul fillers U+3164,
// U+115F, U+1160, and U+FFA0). These runes are classified as printable by
// unicode.IsPrint, so this helper complements dotRuneLabel's general
// non-printable and mark handling by forcing them to U+XXXX labels.
func isInvisibleDOTRune(r rune) bool {
	if r == '\u2800' {
		return true
	}
	return unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r)
}
