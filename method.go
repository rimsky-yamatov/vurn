package main

// Method is "x .f(args)": call f with the whole value as first argument.
type Method struct {
	base
	X Node
	F *FnRef
}

func (*Method) isStage() {}

func (n *Method) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	f, err := n.F.bind(e)
	if err != nil {
		return nil, at(n.pos, err)
	}
	r, err := f(v)
	return r, at(n.pos, err)
}

func init() {
	stages["."] = func(p *parser, x Node, pos Pos) Node {
		return &Method{base{pos}, x, p.fnRef()}
	}
}
