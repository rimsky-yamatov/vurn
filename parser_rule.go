package main

import "slices"

func init() {
	stages["~"] = func(p *parser, x Node, pos Pos) Node {
		isSection := p.is("(") && slices.Contains(tail, p.peekAt(1).Text)
		if p.is("(") && !isSection {
			return p.rule(x, pos)
		}
		return &Fixpoint{base{pos}, x, p.fnRef()}
	}
}

func (p *parser) rule(x Node, pos Pos) Node {
	p.expect("(")
	start := p.i
	cond := p.level(0)
	// The first two distinct names in the condition are the pair.
	var names []string
	for i := start; i < p.i; i++ {
		t := p.toks[i]
		isVar := t.Kind == IDENT && !keywords[t.Text] && p.toks[i+1].Text != "("
		if isVar && !slices.Contains(names, t.Text) {
			names = append(names, t.Text)
		}
	}
	if len(names) < 2 {
		p.fail("a rule condition needs two names, as in a>b")
	}
	p.expect(":")
	l := p.unary()
	r := p.unary()
	p.expect(")")
	return &Rewrite{base{pos}, x, names[0], names[1], cond, l, r}
}
