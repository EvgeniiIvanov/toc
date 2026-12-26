package regex

import "fmt"

// node is an immutable regular-expression AST node.
type node interface {
	compile(*nfaBuilder) fragment
}

type epsilonNode struct{}

type literalNode struct {
	r rune
}

type concatNode struct {
	left, right node
}

type altNode struct {
	left, right node
}

type starNode struct {
	sub node
}

type plusNode struct {
	sub node
}

type questionNode struct {
	sub node
}

type parser struct {
	input []rune
	pos   int
}

// parse implements the recursive-descent parser described in the package
// documentation. It builds an AST so precedence and errors stay explicit and
// Thompson construction can remain a separate pure pass.
func parse(pattern string) (node, error) {
	p := &parser{input: []rune(pattern)}
	n, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.input) {
		return nil, p.errorf("unexpected %q", p.input[p.pos])
	}
	return n, nil
}

func (p *parser) parseAlternation() (node, error) {
	n, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	for {
		r, ok := p.peek()
		if !ok || r != '|' {
			return n, nil
		}
		p.pos++
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		n = altNode{left: n, right: right}
	}
}

func (p *parser) parseConcat() (node, error) {
	var parts []node
	for {
		r, ok := p.peek()
		if !ok || r == '|' || r == ')' {
			break
		}
		part, err := p.parseRepetition()
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return epsilonNode{}, nil
	}
	n := parts[0]
	for _, part := range parts[1:] {
		n = concatNode{left: n, right: part}
	}
	return n, nil
}

func (p *parser) parseRepetition() (node, error) {
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	if r, ok := p.peek(); ok {
		switch r {
		case '*':
			p.pos++
			atom = starNode{sub: atom}
		case '+':
			p.pos++
			atom = plusNode{sub: atom}
		case '?':
			p.pos++
			atom = questionNode{sub: atom}
		}
	}
	if r, ok := p.peek(); ok && isPostfix(r) {
		return nil, p.errorf("nested repetition operator %q", r)
	}
	return atom, nil
}

func (p *parser) parseAtom() (node, error) {
	r, ok := p.peek()
	if !ok {
		return nil, p.errorf("unexpected end of pattern")
	}
	switch r {
	case '(':
		p.pos++
		inner, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}
		if next, ok := p.peek(); !ok || next != ')' {
			return nil, p.errorf("missing closing ')'")
		}
		p.pos++
		return inner, nil
	case ')':
		return nil, p.errorf("unexpected ')'")
	case '*', '+', '?':
		return nil, p.errorf("unexpected repetition operator %q", r)
	case '\\':
		p.pos++
		if p.pos >= len(p.input) {
			return nil, p.errorf("trailing backslash")
		}
		escaped := p.input[p.pos]
		p.pos++
		return literalNode{r: escaped}, nil
	default:
		p.pos++
		return literalNode{r: r}, nil
	}
}

func (p *parser) peek() (rune, bool) {
	if p.pos >= len(p.input) {
		return 0, false
	}
	return p.input[p.pos], true
}

func (p *parser) errorf(format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	if p.pos >= len(p.input) {
		return fmt.Errorf("regex: %s at end of pattern", msg)
	}
	return fmt.Errorf("regex: %s at position %d", msg, p.pos+1)
}

func isPostfix(r rune) bool {
	return r == '*' || r == '+' || r == '?'
}
