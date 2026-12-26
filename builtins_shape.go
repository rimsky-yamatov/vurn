package main

import "slices"

func intArg(name string, v Value) (int, error) {
	i, ok := v.(int64)
	if !ok || i < 0 || i > maxLen {
		return 0, errf("%s needs a non-negative int", name)
	}
	return int(i), nil
}

func shapeArg(name string, v Value) ([]int, error) {
	a, ok := v.(*Array)
	if !ok || len(a.Shape) != 1 || len(a.Data) == 0 {
		return nil, errf("%s needs a shape such as [2 3]", name)
	}
	shape := make([]int, len(a.Data))
	total := 1
	for i, x := range a.Data {
		d, err := intArg(name, x)
		if err != nil {
			return nil, err
		}
		if d != 0 && total > maxLen/d {
			return nil, errf("%s: array too large", name)
		}
		total *= d
		shape[i] = d
	}
	return shape, nil
}

// vectorAndInt checks the arguments of take, drop, window and chunk.
func vectorAndInt(name string, args []Value) (*Array, int, error) {
	if err := arity(name, args, 2); err != nil {
		return nil, 0, err
	}
	a, err := oneVector(name, args[:1])
	if err != nil {
		return nil, 0, err
	}
	n, err := intArg(name, args[1])
	return a, n, err
}

func init() {
	builtins["flat"] = func(args []Value) (Value, error) {
		if err := arity("flat", args, 1); err != nil {
			return nil, err
		}
		if a, ok := args[0].(*Array); ok {
			return vector(a.Data), nil
		}
		return vector(args), nil
	}
	builtins["reshape"] = func(args []Value) (Value, error) {
		if err := arity("reshape", args, 2); err != nil {
			return nil, err
		}
		a, ok := args[0].(*Array)
		shape, err := shapeArg("reshape", args[1])
		if err != nil {
			return nil, err
		}
		if !ok || size(shape) != len(a.Data) {
			return nil, errf("reshape: element count does not match %v", shape)
		}
		return &Array{Shape: shape, Data: a.Data}, nil
	}
	builtins["full"] = func(args []Value) (Value, error) {
		if err := arity("full", args, 2); err != nil {
			return nil, err
		}
		shape, err := shapeArg("full", args[1])
		if err != nil {
			return nil, err
		}
		data := make([]Value, size(shape))
		for i := range data {
			data[i] = args[0]
		}
		return &Array{Shape: shape, Data: data}, nil
	}
	builtins["transpose"] = func(args []Value) (Value, error) {
		if err := arity("transpose", args, 1); err != nil {
			return nil, err
		}
		a, ok := args[0].(*Array)
		if !ok || len(a.Shape) != 2 {
			return nil, errf("transpose needs a 2-D array")
		}
		r, c := a.Shape[0], a.Shape[1]
		out := &Array{Shape: []int{c, r}, Data: make([]Value, r*c)}
		if a.Axes != nil {
			out.Axes = []string{a.Axes[1], a.Axes[0]}
		}
		for i := range r {
			for j := range c {
				out.Data[j*r+i] = a.Data[i*c+j]
			}
		}
		return out, nil
	}
	builtins["take"] = func(args []Value) (Value, error) {
		a, n, err := vectorAndInt("take", args)
		if err != nil {
			return nil, err
		}
		return vector(a.Data[:min(n, len(a.Data))]), nil
	}
	builtins["drop"] = func(args []Value) (Value, error) {
		a, n, err := vectorAndInt("drop", args)
		if err != nil {
			return nil, err
		}
		return vector(a.Data[min(n, len(a.Data)):]), nil
	}
	// window(x, n) lists every run of n neighbours as a row.
	builtins["window"] = func(args []Value) (Value, error) {
		a, n, err := vectorAndInt("window", args)
		if err != nil {
			return nil, err
		}
		rows := max(0, len(a.Data)-n+1)
		if n == 0 || rows > maxLen/n {
			return nil, errf("window: bad size")
		}
		var data []Value
		for i := range rows {
			data = append(data, a.Data[i:i+n]...)
		}
		return &Array{Shape: []int{rows, n}, Data: data}, nil
	}
	// chunk(x, n) cuts x into rows of n, padding the last one with none.
	builtins["chunk"] = func(args []Value) (Value, error) {
		a, n, err := vectorAndInt("chunk", args)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, errf("chunk: size must be positive")
		}
		rows := (len(a.Data) + n - 1) / n
		if rows > maxLen/n {
			return nil, errf("chunk: array too large")
		}
		data := slices.Grow(slices.Clone(a.Data), rows*n-len(a.Data))[:rows*n]
		clear(data[len(a.Data):])
		return &Array{Shape: []int{rows, n}, Data: data}, nil
	}
}
