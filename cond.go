package main

import "slices"

// Guard is "c: v": v where c is true, none elsewhere.
type Guard struct {
	base
	C, V Node
}

func (n *Guard) Eval(e *Env) (Value, error) {
	c, err := n.C.Eval(e)
	if err != nil {
		return nil, err
	}
	// Skip V entirely when nothing is selected, so recursion terminates.
	if c == false || c == nil {
		return nil, nil
	}
	if a, ok := c.(*Array); ok && !slices.Contains(a.Data, Value(true)) {
		return &Array{Shape: a.Shape, Data: make([]Value, len(a.Data)), Axes: a.Axes}, nil
	}
	v, err := n.V.Eval(e)
	if err != nil {
		return nil, err
	}
	r, err := zip(c, v, func(x, y Value) (Value, error) {
		switch x {
		case true:
			return y, nil
		case false, nil:
			return nil, nil
		}
		return nil, errf("condition must be bool, got %s", typeName(x))
	})
	return r, at(n.pos, err)
}

// Fill is "a | b": b fills the none positions of a.
type Fill struct {
	base
	A, B Node
}

func (n *Fill) Eval(e *Env) (Value, error) {
	a, err := n.A.Eval(e)
	if err != nil {
		return nil, err
	}
	if arr, ok := a.(*Array); ok {
		if !slices.Contains(arr.Data, Value(nil)) {
			return a, nil
		}
	} else if a != nil {
		return a, nil
	}
	b, err := n.B.Eval(e)
	if err != nil {
		return nil, err
	}
	r, err := zip(a, b, func(x, y Value) (Value, error) {
		if x != nil {
			return x, nil
		}
		return y, nil
	})
	return r, at(n.pos, err)
}
