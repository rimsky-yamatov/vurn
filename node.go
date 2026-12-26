package main

// Node is an evaluable syntax tree node.
type Node interface {
	Eval(*Env) (Value, error)
	Position() Pos
}

type base struct{ pos Pos }

func (b base) Position() Pos { return b.pos }

// Func is a user-defined function.
type Func struct {
	Name   string
	Params []string
	Body   []Node
}

type Lit struct {
	base
	V Value
}

func (n *Lit) Eval(*Env) (Value, error) { return n.V, nil }

type Ident struct {
	base
	Name string
}

func (n *Ident) Eval(e *Env) (Value, error) {
	if v, ok := e.lookup(n.Name); ok {
		return v, nil
	}
	if f, ok := e.rt.funcs[n.Name]; ok && len(f.Params) == 0 {
		return e.apply(n.Name, nil)
	}
	return nil, at(n.pos, errf("undefined name %q%s", n.Name, e.suggest(n.Name)))
}
