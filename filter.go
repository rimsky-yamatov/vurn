package main

// Filter is "x ?p".
type Filter struct {
	base
	X    Node
	Pred *FnRef
}

func (n *Filter) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok || len(a.Shape) != 1 {
		return nil, at(n.pos, errf("? needs a 1-D array"))
	}
	p, err := n.Pred.bind(e)
	if err != nil {
		return nil, at(n.pos, err)
	}
	out := []Value{}
	for _, x := range a.Data {
		keep, err := p(x)
		if err != nil {
			return nil, at(n.pos, err)
		}
		if keep == true {
			out = append(out, x)
		}
	}
	return vector(out), nil
}
