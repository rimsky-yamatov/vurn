package main

import (
	"slices"
	"strconv"
)

// Reduce is "x !f" or "x !f{axis}".
type Reduce struct {
	base
	X    Node
	Op   string
	Axis string // empty means all elements
}

func (n *Reduce) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	f := reducerFor(e, n.Op)
	a, ok := v.(*Array)
	if !ok {
		r, err := fold(n.Op, f, []Value{v})
		return r, at(n.pos, err)
	}
	if n.Axis == "" {
		r, err := fold(n.Op, f, a.Data)
		return r, at(n.pos, err)
	}
	axis, err := a.axis(n.Axis)
	if err != nil {
		return nil, at(n.pos, err)
	}
	shape := slices.Delete(slices.Clone(a.Shape), axis, axis+1)
	var names []string
	if a.Axes != nil {
		names = slices.Delete(slices.Clone(a.Axes), axis, axis+1)
	}
	out := make([]Value, size(shape))
	for off := range out {
		full := slices.Insert(unravel(off, shape), axis, 0)
		line := make([]Value, a.Shape[axis])
		for i := range line {
			full[axis] = i
			line[i] = a.Data[ravel(full, a.Shape)]
		}
		if out[off], err = fold(n.Op, f, line); err != nil {
			return nil, at(n.pos, err)
		}
	}
	if len(shape) == 0 {
		return out[0], nil
	}
	return &Array{Shape: shape, Data: out, Axes: names}, nil
}

// axis resolves an axis given by number or name.
func (a *Array) axis(s string) (int, error) {
	if i, err := strconv.Atoi(s); err == nil {
		if i < 0 || i >= len(a.Shape) {
			return 0, errf("axis %d out of range", i)
		}
		return i, nil
	}
	if i := slices.Index(a.Axes, s); i >= 0 {
		return i, nil
	}
	return 0, errf("no axis named %s", s)
}
