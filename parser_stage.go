package main

import "slices"

type stageFn func(p *parser, x Node, pos Pos) Node

// stages maps a leading operator to its parser.
var stages = map[string]stageFn{}

// binary operators that may continue after a stage, applied left to right.
var tail = []string{"+", "-", "*", "/", "//", "%", "%%", "==", "!=", "<", "<=", ">", ">=", "and", "or", "|"}

func init() {
	parseStage = func(p *parser, x Node) (Node, bool) {
		t := p.peek()
		if t.Kind == STRING {
			return x, false
		}
		if f, ok := stages[t.Text]; ok {
			p.next()
			return f(p, x, t.Pos), true
		}
		if _, after := x.(stageNode); after && slices.Contains(tail, t.Text) {
			p.next()
			var rhs Node
			switch t.Text {
			case "|":
				return &tailNode{&Fill{base{t.Pos}, x, p.level(0)}}, true
			case "*", "/", "//", "%", "%%":
				rhs = p.unary()
			default:
				rhs = p.level(len(levels) - 1)
			}
			return &tailNode{makeBinary(t, x, rhs)}, true
		}
		return x, false
	}
	stages["!"] = func(p *parser, x Node, pos Pos) Node {
		r := &Reduce{base: base{pos}, X: x, Op: p.reducerName()}
		if p.adjacent("[") {
			return p.window(x, r.Op, pos)
		}
		if p.adjacent("{") {
			p.next()
			r.Axis = p.next().Text
			p.expect("}")
		}
		return r
	}
	stages["?"] = func(p *parser, x Node, pos Pos) Node {
		return &Filter{base{pos}, x, p.fnRef()}
	}
}

// stageNode marks nodes after which left-to-right operators apply.
type stageNode interface{ isStage() }

type tailNode struct{ Node }

func (*tailNode) isStage() {}
func (*Reduce) isStage()   {}
func (*Filter) isStage()   {}

func (p *parser) reducerName() string {
	switch t := p.next(); {
	case t.Text == "+" || t.Text == "*":
		return t.Text
	case t.Kind == IDENT:
		return t.Text
	}
	p.fail("expected a reducer such as + or max")
	return ""
}

// fnRef parses "name", "name(args)" or "(op value)".
func (p *parser) fnRef() *FnRef {
	if p.is("(") && slices.Contains(tail, p.peekAt(1).Text) && p.peekAt(1).Text != "-" {
		p.next()
		op := p.next().Text
		f := &FnRef{Op: op, Rhs: p.pipeline()}
		p.expect(")")
		return f
	}
	f := &FnRef{Name: p.name()}
	if p.adjacent("(") {
		f.Args = p.args()
	}
	return f
}
