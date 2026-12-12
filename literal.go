package main

import "slices"

// ArrayLit is "[a b c]".
type ArrayLit struct {
	base
	Items []Node
}

func (n *ArrayLit) Eval(e *Env) (Value, error) {
	vals := make([]Value, len(n.Items))
	for i, it := range n.Items {
		v, err := it.Eval(e)
		if err != nil {
			return nil, err
		}
		vals[i] = v
	}
	a, err := stack(vals)
	return a, at(n.pos, err)
}

// stack combines equally shaped values into one array.
func stack(vals []Value) (*Array, error) {
	if len(vals) == 0 {
		return vector([]Value{}), nil
	}
	first, nested := vals[0].(*Array)
	var data []Value
	for _, v := range vals {
		a, ok := v.(*Array)
		if ok != nested || (ok && !slices.Equal(a.Shape, first.Shape)) {
			return nil, errf("array literal is not rectangular")
		}
		if ok {
			data = append(data, a.Data...)
		}
	}
	if !nested {
		return vector(vals), nil
	}
	return &Array{Shape: append([]int{len(vals)}, first.Shape...), Data: data}, nil
}

const maxLen = 50_000_000

// Range is "a..b", inclusive.
type Range struct {
	base
	From, To Node
}

func (n *Range) Eval(e *Env) (Value, error) {
	a, err := n.From.Eval(e)
	if err != nil {
		return nil, err
	}
	b, err := n.To.Eval(e)
	if err != nil {
		return nil, err
	}
	x, ok1 := a.(int64)
	y, ok2 := b.(int64)
	if !ok1 || !ok2 {
		return nil, at(n.pos, errf("range bounds must be int"))
	}
	if x > y {
		return vector([]Value{}), nil
	}
	if uint64(y-x) >= maxLen {
		return nil, at(n.pos, errf("range too large"))
	}
	data := make([]Value, y-x+1)
	for i := range data {
		data[i] = x + int64(i)
	}
	return vector(data), nil
}
