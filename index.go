package main

// Index is "x[i, j]". Signed items such as x[-1] shift the whole array.
type Index struct {
	base
	X        Node
	Items    []Node
	Relative bool
}

func (n *Index) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok {
		return nil, at(n.pos, errf("cannot index %s", typeName(v)))
	}
	if len(n.Items) != len(a.Shape) {
		return nil, at(n.pos, errf("array has %d dimension(s), got %d index(es)", len(a.Shape), len(n.Items)))
	}
	if n.Relative {
		r, err := n.shift(e, a)
		return r, at(n.pos, err)
	}
	r, err := n.pick(e, a)
	return r, at(n.pos, err)
}

func (n *Index) shift(e *Env, a *Array) (Value, error) {
	off := make([]int, len(n.Items))
	for d, item := range n.Items {
		v, err := item.Eval(e)
		if err != nil {
			return nil, err
		}
		k, ok := v.(int64)
		if !ok {
			return nil, errf("offset must be int")
		}
		off[d] = int(k)
	}
	out := &Array{Shape: a.Shape, Data: make([]Value, len(a.Data)), Axes: a.Axes}
next:
	for i := range out.Data {
		idx := unravel(i, a.Shape)
		for d := range idx {
			idx[d] += off[d]
			if idx[d] < 0 || idx[d] >= a.Shape[d] {
				continue next
			}
		}
		out.Data[i] = a.Data[ravel(idx, a.Shape)]
	}
	return out, nil
}

// pick selects elements. An int drops its dimension; a range keeps it.
func (n *Index) pick(e *Env, a *Array) (Value, error) {
	sel := make([][]int, len(a.Shape))
	var shape []int
	for d, item := range n.Items {
		scope := e.child()
		scope.vars["last"] = int64(a.Shape[d] - 1)
		v, err := item.Eval(scope)
		if err != nil {
			return nil, err
		}
		list := []Value{v}
		arr, many := v.(*Array)
		if many {
			list = arr.Data
		}
		for _, x := range list {
			i, ok := x.(int64)
			if !ok {
				return nil, errf("index must be int")
			}
			if i < 0 || i >= int64(a.Shape[d]) {
				return nil, errf("index %d out of range for length %d", i, a.Shape[d])
			}
			sel[d] = append(sel[d], int(i))
		}
		if many {
			shape = append(shape, len(list))
		}
	}
	total := 1
	lens := make([]int, len(sel))
	for d := range sel {
		lens[d] = len(sel[d])
		total *= lens[d]
	}
	data := make([]Value, total)
	for off := range data {
		idx := unravel(off, lens)
		for d := range idx {
			idx[d] = sel[d][idx[d]]
		}
		data[off] = a.Data[ravel(idx, a.Shape)]
	}
	if len(shape) == 0 {
		return data[0], nil
	}
	return &Array{Shape: shape, Data: data}, nil
}
