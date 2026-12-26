package automata

import (
	"errors"
	"fmt"
	"slices"
)

// Validate checks that d has the shape of a DFA 5-tuple
// (Q, Sigma, delta, q0, F) with Q = {0, ..., NumStates-1}.
//
// Delta rows may be nil and individual rune entries may be absent; both
// represent partial transitions. Accept keys are required to be valid states
// regardless of their boolean value.
func (d *DFA) Validate() error {
	if d == nil {
		return errors.New("DFA is nil")
	}
	if d.NumStates <= 0 {
		return fmt.Errorf("DFA: NumStates must be positive, got %d", d.NumStates)
	}

	var errs []error

	alphabet := make(map[rune]bool, len(d.Alphabet))
	for _, r := range d.Alphabet {
		if alphabet[r] {
			errs = append(errs, fmt.Errorf("DFA: alphabet contains duplicate rune %q", r))
			continue
		}
		alphabet[r] = true
	}

	if len(d.Delta) != d.NumStates {
		errs = append(errs, fmt.Errorf("DFA: Delta has %d rows, want %d", len(d.Delta), d.NumStates))
	}
	if !validState(d.Start, d.NumStates) {
		errs = append(errs, fmt.Errorf("DFA: Start state %d out of range [0, %d)", d.Start, d.NumStates))
	}
	for _, s := range sortedAcceptStates(d.Accept) {
		if !validState(s, d.NumStates) {
			errs = append(errs, fmt.Errorf("DFA: accepting state %d out of range [0, %d)", s, d.NumStates))
		}
	}

	for s := 0; s < min(len(d.Delta), d.NumStates); s++ {
		for _, r := range sortedRunes(d.Delta[s]) {
			if !alphabet[r] {
				errs = append(errs, fmt.Errorf("DFA: transition from state %d uses rune %q not in alphabet", s, r))
			}
			to := d.Delta[s][r]
			if !validState(to, d.NumStates) {
				errs = append(errs, fmt.Errorf("DFA: transition from state %d on %q targets out-of-range state %d", s, r, to))
			}
		}
	}

	return errors.Join(errs...)
}

// Validate checks that n has the shape of an epsilon-NFA 5-tuple
// (Q, Sigma, delta, q0, F) with Q = {0, ..., NumStates-1}.
//
// Delta rows and Epsilon rows may be nil, and a rune entry may map to a nil
// slice; all represent absent transitions. Accept keys are required to be
// valid states regardless of their boolean value.
func (n *NFA) Validate() error {
	if n == nil {
		return errors.New("NFA is nil")
	}
	if n.NumStates <= 0 {
		return fmt.Errorf("NFA: NumStates must be positive, got %d", n.NumStates)
	}

	var errs []error

	alphabet := make(map[rune]bool, len(n.Alphabet))
	for _, r := range n.Alphabet {
		if alphabet[r] {
			errs = append(errs, fmt.Errorf("NFA: alphabet contains duplicate rune %q", r))
			continue
		}
		alphabet[r] = true
	}

	if len(n.Delta) != n.NumStates {
		errs = append(errs, fmt.Errorf("NFA: Delta has %d rows, want %d", len(n.Delta), n.NumStates))
	}
	if len(n.Epsilon) != n.NumStates {
		errs = append(errs, fmt.Errorf("NFA: Epsilon has %d rows, want %d", len(n.Epsilon), n.NumStates))
	}
	if !validState(n.Start, n.NumStates) {
		errs = append(errs, fmt.Errorf("NFA: Start state %d out of range [0, %d)", n.Start, n.NumStates))
	}
	for _, s := range sortedAcceptStates(n.Accept) {
		if !validState(s, n.NumStates) {
			errs = append(errs, fmt.Errorf("NFA: accepting state %d out of range [0, %d)", s, n.NumStates))
		}
	}

	for s := 0; s < min(len(n.Delta), n.NumStates); s++ {
		for _, r := range sortedRunes(n.Delta[s]) {
			if !alphabet[r] {
				errs = append(errs, fmt.Errorf("NFA: transition from state %d uses rune %q not in alphabet", s, r))
			}
			for _, to := range n.Delta[s][r] {
				if !validState(to, n.NumStates) {
					errs = append(errs, fmt.Errorf("NFA: transition from state %d on %q targets out-of-range state %d", s, r, to))
				}
			}
		}
	}

	for s := 0; s < min(len(n.Epsilon), n.NumStates); s++ {
		for _, to := range n.Epsilon[s] {
			if !validState(to, n.NumStates) {
				errs = append(errs, fmt.Errorf("NFA: epsilon transition from state %d targets out-of-range state %d", s, to))
			}
		}
	}

	return errors.Join(errs...)
}

func validState(s State, numStates int) bool {
	return s >= 0 && int(s) < numStates
}

func sortedAcceptStates(accept map[State]bool) []State {
	states := make([]State, 0, len(accept))
	for s := range accept {
		states = append(states, s)
	}
	slices.Sort(states)
	return states
}

func sortedRunes[V any](m map[rune]V) []rune {
	runes := make([]rune, 0, len(m))
	for r := range m {
		runes = append(runes, r)
	}
	slices.Sort(runes)
	return runes
}
