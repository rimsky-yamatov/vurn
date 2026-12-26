package main

import "slices"

// zipParallel is zip for pure functions on large arrays. Named axes and
// small inputs take the sequential path.
func zipParallel(threads int, a, b Value, f func(x, y Value) (Value, error)) (Value, error) {
	x, xa := a.(*Array)
	y, ya := b.(*Array)
	var shape []int
	var axes []string
	switch {
	case xa && ya && (x.Axes != nil && y.Axes != nil || !slices.Equal(x.Shape, y.Shape)):
		return zip(a, b, f)
	case xa:
		shape, axes = x.Shape, x.Axes
		if axes == nil && ya {
			axes = y.Axes
		}
	case ya:
		shape, axes = y.Shape, y.Axes
	default:
		return f(a, b)
	}
	n := size(shape)
	if n < 2*grain {
		return zip(a, b, f)
	}
	out := &Array{Shape: shape, Data: make([]Value, n), Axes: axes}
	err := parallelFor(threads, n, grain, func(lo, hi int) error {
		for i := lo; i < hi; i++ {
			l, r := a, b
			if xa {
				l = x.Data[i]
			}
			if ya {
				r = y.Data[i]
			}
			v, err := f(l, r)
			if err != nil {
				return err
			}
			out.Data[i] = v
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
