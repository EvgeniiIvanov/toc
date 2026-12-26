package regex

import "github.com/EvgeniiIvanov/toc/internal/automata"

// fragment is the classic Thompson fragment pair: one entry state and one
// exit state of a sub-NFA.
type fragment struct {
	start  automata.State
	accept automata.State
}

// nfaBuilder appends states and transitions in deterministic source order.
type nfaBuilder struct {
	delta    []map[rune][]automata.State
	epsilon  [][]automata.State
	alphabet map[rune]bool
}

func newNFABuilder() *nfaBuilder {
	return &nfaBuilder{alphabet: make(map[rune]bool)}
}

func (b *nfaBuilder) newState() automata.State {
	s := automata.State(len(b.delta))
	b.delta = append(b.delta, map[rune][]automata.State{})
	b.epsilon = append(b.epsilon, nil)
	return s
}

func (b *nfaBuilder) addTransition(from automata.State, r rune, to automata.State) {
	if b.delta[from] == nil {
		b.delta[from] = make(map[rune][]automata.State)
	}
	b.delta[from][r] = append(b.delta[from][r], to)
	b.alphabet[r] = true
}

func (b *nfaBuilder) addEpsilon(from, to automata.State) {
	b.epsilon[from] = append(b.epsilon[from], to)
}

// compile builds a Thompson fragment whose start and accept states are fresh
// within b. Epsilon nodes use a single accepting state with no transitions.
func (epsilonNode) compile(b *nfaBuilder) fragment {
	s := b.newState()
	return fragment{start: s, accept: s}
}

func (n literalNode) compile(b *nfaBuilder) fragment {
	start := b.newState()
	accept := b.newState()
	b.addTransition(start, n.r, accept)
	return fragment{start: start, accept: accept}
}

func (n concatNode) compile(b *nfaBuilder) fragment {
	left := n.left.compile(b)
	right := n.right.compile(b)
	b.addEpsilon(left.accept, right.start)
	return fragment{start: left.start, accept: right.accept}
}

func (n altNode) compile(b *nfaBuilder) fragment {
	start := b.newState()
	accept := b.newState()
	left := n.left.compile(b)
	right := n.right.compile(b)
	b.addEpsilon(start, left.start)
	b.addEpsilon(start, right.start)
	b.addEpsilon(left.accept, accept)
	b.addEpsilon(right.accept, accept)
	return fragment{start: start, accept: accept}
}

func (n starNode) compile(b *nfaBuilder) fragment {
	start := b.newState()
	accept := b.newState()
	sub := n.sub.compile(b)
	b.addEpsilon(start, accept)
	b.addEpsilon(start, sub.start)
	b.addEpsilon(sub.accept, sub.start)
	b.addEpsilon(sub.accept, accept)
	return fragment{start: start, accept: accept}
}

func (n plusNode) compile(b *nfaBuilder) fragment {
	start := b.newState()
	accept := b.newState()
	sub := n.sub.compile(b)
	b.addEpsilon(start, sub.start)
	b.addEpsilon(sub.accept, sub.start)
	b.addEpsilon(sub.accept, accept)
	return fragment{start: start, accept: accept}
}

func (n questionNode) compile(b *nfaBuilder) fragment {
	start := b.newState()
	accept := b.newState()
	sub := n.sub.compile(b)
	b.addEpsilon(start, accept)
	b.addEpsilon(start, sub.start)
	b.addEpsilon(sub.accept, accept)
	return fragment{start: start, accept: accept}
}
