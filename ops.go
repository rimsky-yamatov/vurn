package main

// Binary is an element-wise binary operation.
type Binary struct {
	base
	Op   string
	L, R Node
}

func (n *Binary) Eval(e *Env) (Value, error) {
	a, err := n.L.Eval(e)
	if err != nil {
		return nil, err
	}
	b, err := n.R.Eval(e)
	if err != nil {
		return nil, err
	}
	v, err := zipParallel(e.rt.threads, a, b, func(x, y Value) (Value, error) { return binary(n.Op, x, y) })
	return v, at(n.pos, err)
}

// Unary is negation or logical not.
type Unary struct {
	base
	Op string
	X  Node
}

func (n *Unary) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	r, err := each(v, func(x Value) (Value, error) {
		if x == nil {
			return nil, nil
		}
		if n.Op == "not" {
			if b, ok := x.(bool); ok {
				return !b, nil
			}
			return nil, errf("not needs bool")
		}
		switch y := x.(type) {
		case int64:
			return intOp("-", 0, y)
		case float64:
			return -y, nil
		}
		return nil, errf("cannot negate %s", typeName(x))
	})
	return r, at(n.pos, err)
}
