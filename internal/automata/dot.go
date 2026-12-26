package automata

import (
	"fmt"
	"slices"
	"strings"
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
			fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", stateID(s), stateID(to), escapeDOTLabel(string(r)))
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
				fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n", stateID(s), stateID(to), escapeDOTLabel(string(r)))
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

// escapeDOTLabel escapes a label for use inside a double-quoted DOT string.
func escapeDOTLabel(label string) string {
	var b strings.Builder
	for _, r := range label {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}
