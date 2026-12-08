package main

import "strings"

// Array is an immutable rectangular N-dimensional array stored in row-major order.
type Array struct {
	Shape []int
	Data  []Value
	Axes  []string // optional axis names
}

func vector(data []Value) *Array { return &Array{Shape: []int{len(data)}, Data: data} }

func size(shape []int) int {
	n := 1
	for _, d := range shape {
		n *= d
	}
	return n
}

func strides(shape []int) []int {
	s := make([]int, len(shape))
	n := 1
	for i := len(shape) - 1; i >= 0; i-- {
		s[i] = n
		n *= shape[i]
	}
	return s
}

// unravel converts a flat offset to a multi-dimensional index.
func unravel(off int, shape []int) []int {
	idx := make([]int, len(shape))
	for i := len(shape) - 1; i >= 0; i-- {
		idx[i] = off % shape[i]
		off /= shape[i]
	}
	return idx
}

func ravel(idx, shape []int) int {
	off := 0
	for i, d := range shape {
		off = off*d + idx[i]
	}
	return off
}

func (a *Array) String() string {
	var b strings.Builder
	var walk func(dim, off int)
	st := strides(a.Shape)
	walk = func(dim, off int) {
		if dim == len(a.Shape) {
			if a.Data[off] == nil {
				b.WriteString("none")
			} else {
				b.WriteString(format(a.Data[off]))
			}
			return
		}
		b.WriteByte('[')
		for i := 0; i < a.Shape[dim]; i++ {
			if i > 0 {
				b.WriteByte(' ')
			}
			walk(dim+1, off+i*st[dim])
		}
		b.WriteByte(']')
	}
	walk(0, 0)
	return b.String()
}
