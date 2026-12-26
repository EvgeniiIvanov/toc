package automata

type State int

type DFA struct {
	NumStates int
	Alphabet  []rune
	Delta     []map[rune]State
	Start     State
	Accept    map[State]bool
}

type NFA struct {
	NumStates int
	Alphabet  []rune
	Delta     []map[rune][]State
	Epsilon   [][]State
	Start     State
	Accept    map[State]bool
}

func (d *DFA) Accepts(input string) bool {
	current := d.Start

	for _, r := range input {
		if int(current) < 0 || int(current) >= len(d.Delta) {
			return false
		}
		next, ok := d.Delta[current][r]
		if !ok {
			return false
		}
		current = next
	}
	return d.Accept[current]
}

// EpsilonClosure returns the set of states reachable from states by zero or
// more epsilon transitions. Only entries mapped to true in states are treated
// as members; entries mapped to false are ignored. The input states map is not
// mutated, and out-of-range true seeds are retained in the result but are not
// expanded.
func (n *NFA) EpsilonClosure(states map[State]bool) map[State]bool {
	closure := make(map[State]bool, len(states))
	stack := make([]State, 0, len(states))

	for s, member := range states {
		if !member {
			continue
		}
		closure[s] = true
		stack = append(stack, s)
	}

	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if int(s) < 0 || int(s) >= len(n.Epsilon) {
			continue
		}

		for _, next := range n.Epsilon[s] {
			if !closure[next] {
				closure[next] = true
				stack = append(stack, next)
			}
		}
	}

	return closure
}

func (n *NFA) Accepts(input string) bool {
	current := n.EpsilonClosure(map[State]bool{n.Start: true})

	for _, r := range input {
		next := make(map[State]bool)

		for s := range current {
			if int(s) < 0 || int(s) >= len(n.Delta) {
				continue
			}
			for _, t := range n.Delta[s][r] {
				next[t] = true
			}
		}

		if len(next) == 0 {
			return false
		}
		current = n.EpsilonClosure(next)
	}

	for s := range current {
		if n.Accept[s] {
			return true
		}
	}
	return false
}
