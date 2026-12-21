package main

import (
	"slices"
	"strconv"
)

type parser struct {
	toks []Token
	i    int
}

// Grammar extensions register themselves in init functions.
var (
	parseStage func(p *parser, x Node) (Node, bool)
	parseInput func(p *parser) Node
	parseIndex func(p *parser, x Node) Node
	parseAxes  func(p *parser, x Node) Node
)

func (p *parser) peek() Token { return p.toks[p.i] }

func (p *parser) peekAt(n int) Token { return p.toks[min(p.i+n, len(p.toks)-1)] }

func (p *parser) next() Token {
	t := p.toks[p.i]
	if t.Kind != EOF {
		p.i++
	}
	return t
}

// is reports whether the next token is the operator or keyword s.
func (p *parser) is(s string) bool {
	t := p.peek()
	return (t.Kind == OP || t.Kind == IDENT) && t.Text == s
}

// adjacent reports whether the next token is op s with no space before it.
func (p *parser) adjacent(s string) bool { return p.is(s) && !p.peek().Space }

func (p *parser) accept(s string) bool {
	if p.is(s) {
		p.next()
		return true
	}
	return false
}

func (p *parser) fail(msg string) {
	panic(&Error{p.peek().Pos, msg})
}

func (p *parser) expect(s string) {
	if !p.accept(s) {
		p.fail("expected " + s)
	}
}

func (p *parser) name() string {
	t := p.peek()
	if t.Kind != IDENT || keywords[t.Text] {
		p.fail("expected a name")
	}
	p.next()
	return t.Text
}

// pipeline is an expression followed by any number of stages.
func (p *parser) pipeline() Node {
	x := p.expr()
	for parseStage != nil {
		y, ok := parseStage(p, x)
		if !ok {
			break
		}
		x = y
	}
	return x
}

func (p *parser) expr() Node {
	x := p.guard()
	for p.is("|") {
		pos := p.next().Pos
		x = &Fill{base{pos}, x, p.guard()}
	}
	return x
}

func (p *parser) guard() Node {
	x := p.level(0)
	if p.is(":") {
		pos := p.next().Pos
		return &Guard{base{pos}, x, p.level(0)}
	}
	return x
}

// binary precedence levels, weakest first.
var levels = [][]string{
	{"or"},
	{"and"},
	{"==", "!=", "<", "<=", ">", ">="},
	{".."},
	{"+", "-"},
	{"*", "/", "//", "%", "%%"},
}

func (p *parser) level(n int) Node {
	if n == len(levels) {
		return p.unary()
	}
	x := p.level(n + 1)
	for {
		t := p.peek()
		if t.Kind == STRING || !slices.Contains(levels[n], t.Text) {
			return x
		}
		p.next()
		x = makeBinary(t, x, p.level(n+1))
	}
}

func makeBinary(t Token, l, r Node) Node {
	if t.Text == ".." {
		return &Range{base{t.Pos}, l, r}
	}
	return &Binary{base{t.Pos}, t.Text, l, r}
}

func (p *parser) unary() Node {
	if t := p.peek(); t.Kind != STRING && (t.Text == "-" || t.Text == "not") {
		p.next()
		return &Unary{base{t.Pos}, t.Text, p.unary()}
	}
	return p.postfix()
}

func (p *parser) postfix() Node {
	x := p.primary()
	for {
		switch {
		case parseIndex != nil && p.adjacent("["):
			x = parseIndex(p, x)
		case parseAxes != nil && p.adjacent("{"):
			x = parseAxes(p, x)
		default:
			return x
		}
	}
}

func (p *parser) args() []Node {
	var args []Node
	p.expect("(")
	for !p.accept(")") {
		args = append(args, p.pipeline())
		if !p.is(")") {
			p.expect(",")
		}
	}
	return args
}

func (p *parser) primary() Node {
	t := p.peek()
	b := base{t.Pos}
	switch t.Kind {
	case INT:
		p.next()
		v, err := strconv.ParseInt(t.Text, 10, 64)
		if err != nil {
			panic(&Error{t.Pos, "integer literal too large"})
		}
		return &Lit{b, v}
	case FLOAT:
		p.next()
		v, _ := strconv.ParseFloat(t.Text, 64)
		return &Lit{b, v}
	case STRING:
		p.next()
		return &Lit{b, t.Text}
	case IDENT:
		switch t.Text {
		case "true", "false":
			p.next()
			return &Lit{b, t.Text == "true"}
		case "none":
			p.next()
			return &Lit{b, nil}
		case "last":
			p.next()
			return &Ident{b, "last"}
		case "in":
			if parseInput != nil {
				return parseInput(p)
			}
		}
		name := p.name()
		if p.adjacent("(") {
			return &Call{b, name, p.args()}
		}
		return &Ident{b, name}
	}
	switch {
	case p.accept("("):
		x := p.pipeline()
		p.expect(")")
		return x
	case p.accept("["):
		var items []Node
		for !p.accept("]") {
			items = append(items, p.unary())
		}
		return &ArrayLit{b, items}
	}
	p.fail("unexpected " + strconv.Quote(t.Text))
	return nil
}
