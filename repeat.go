package main

import "slices"

const maxRounds = 1_000_000

// Repeat is "x ^n f".
type Repeat struct {
	base
	X, N Node
	F    *FnRef
}

// Fixpoint is "x ~f".
type Fixpoint struct {
	base
	X Node
	F *FnRef
}

func (*Repeat) isStage()   {}
func (*Fixpoint) isStage() {}

func (n *Repeat) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	c, err := n.N.Eval(e)
	if err != nil {
		return nil, err
	}
	times, ok := c.(int64)
	if !ok || times < 0 {
		return nil, at(n.pos, errf("^ needs a non-negative int"))
	}
	f, err := n.F.bind(e)
	if err != nil {
		return nil, at(n.pos, err)
	}
	for range times {
		if v, err = f(v); err != nil {
			return nil, at(n.pos, err)
		}
	}
	return v, nil
}

func (n *Fixpoint) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	f, err := n.F.bind(e)
	if err != nil {
		return nil, at(n.pos, err)
	}
	for range maxRounds {
		w, err := f(v)
		if err != nil {
			return nil, at(n.pos, err)
		}
		if equal(v, w) {
			return w, nil
		}
		v = w
	}
	return nil, at(n.pos, errf("~ did not settle"))
}

func equal(a, b Value) bool {
	x, ok1 := a.(*Array)
	y, ok2 := b.(*Array)
	if ok1 || ok2 {
		return ok1 && ok2 && slices.Equal(x.Shape, y.Shape) && slices.EqualFunc(x.Data, y.Data, equal)
	}
	return a == b
}

func init() {
	stages["^"] = func(p *parser, x Node, pos Pos) Node {
		n := p.primary()
		return &Repeat{base{pos}, x, n, p.fnRef()}
	}
}
