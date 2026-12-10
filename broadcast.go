package main

import "slices"

// zip applies f element-wise, broadcasting scalars and named axes.
func zip(a, b Value, f func(x, y Value) (Value, error)) (Value, error) {
	x, xa := a.(*Array)
	y, ya := b.(*Array)
	switch {
	case !xa && !ya:
		return f(a, b)
	case xa && !ya:
		return mapArray(x, func(v Value) (Value, error) { return f(v, b) })
	case !xa:
		return mapArray(y, func(v Value) (Value, error) { return f(a, v) })
	}
	if x.Axes != nil && y.Axes != nil {
		return zipNamed(x, y, f)
	}
	if !slices.Equal(x.Shape, y.Shape) {
		return nil, errf("shape mismatch: %v and %v", x.Shape, y.Shape)
	}
	out := &Array{Shape: x.Shape, Data: make([]Value, len(x.Data)), Axes: x.Axes}
	if out.Axes == nil {
		out.Axes = y.Axes
	}
	for i := range x.Data {
		v, err := f(x.Data[i], y.Data[i])
		if err != nil {
			return nil, err
		}
		out.Data[i] = v
	}
	return out, nil
}

func mapArray(a *Array, f func(Value) (Value, error)) (Value, error) {
	out := &Array{Shape: a.Shape, Data: make([]Value, len(a.Data)), Axes: a.Axes}
	for i, x := range a.Data {
		v, err := f(x)
		if err != nil {
			return nil, err
		}
		out.Data[i] = v
	}
	return out, nil
}

// each maps f over an array, or applies it to a scalar.
func each(v Value, f func(Value) (Value, error)) (Value, error) {
	if a, ok := v.(*Array); ok {
		return mapArray(a, f)
	}
	return f(v)
}

func zipNamed(x, y *Array, f func(x, y Value) (Value, error)) (Value, error) {
	axes := slices.Clone(x.Axes)
	shape := slices.Clone(x.Shape)
	for i, n := range y.Axes {
		if j := slices.Index(axes, n); j < 0 {
			axes = append(axes, n)
			shape = append(shape, y.Shape[i])
		} else if shape[j] != y.Shape[i] {
			return nil, errf("axis %s has lengths %d and %d", n, shape[j], y.Shape[i])
		}
	}
	pick := func(a *Array, idx []int) Value {
		sub := make([]int, len(a.Axes))
		for i, n := range a.Axes {
			sub[i] = idx[slices.Index(axes, n)]
		}
		return a.Data[ravel(sub, a.Shape)]
	}
	out := &Array{Shape: shape, Data: make([]Value, size(shape)), Axes: axes}
	for off := range out.Data {
		idx := unravel(off, shape)
		v, err := f(pick(x, idx), pick(y, idx))
		if err != nil {
			return nil, err
		}
		out.Data[off] = v
	}
	return out, nil
}
