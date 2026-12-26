package main

import "slices"

// order returns the indices that would stably sort data.
func order(data []Value) ([]int, error) {
	idx := make([]int, len(data))
	for i := range idx {
		idx[i] = i
	}
	var failure error
	slices.SortStableFunc(idx, func(i, j int) int {
		if less, err := compare("<", data[i], data[j]); err != nil {
			failure = err
		} else if less == true {
			return -1
		} else if more, _ := compare(">", data[i], data[j]); more == true {
			return 1
		}
		return 0
	})
	return idx, failure
}

func twoVectors(name string, args []Value) (*Array, *Array, error) {
	if err := arity(name, args, 2); err != nil {
		return nil, nil, err
	}
	a, err := oneVector(name, args[:1])
	if err != nil {
		return nil, nil, err
	}
	b, err := oneVector(name, args[1:])
	if err != nil {
		return nil, nil, err
	}
	if len(a.Data) != len(b.Data) {
		return nil, nil, errf("%s: lengths %d and %d differ", name, len(a.Data), len(b.Data))
	}
	return a, b, nil
}

func init() {
	builtins["order"] = func(args []Value) (Value, error) {
		a, err := oneVector("order", args)
		if err != nil {
			return nil, err
		}
		idx, err := order(a.Data)
		out := make([]Value, len(idx))
		for i, j := range idx {
			out[i] = int64(j)
		}
		return vector(out), err
	}
	builtins["sortby"] = func(args []Value) (Value, error) {
		a, keys, err := twoVectors("sortby", args)
		if err != nil {
			return nil, err
		}
		idx, err := order(keys.Data)
		out := make([]Value, len(idx))
		for i, j := range idx {
			out[i] = a.Data[j]
		}
		return vector(out), err
	}
	builtins["pick"] = func(args []Value) (Value, error) {
		a, mask, err := twoVectors("pick", args)
		if err != nil {
			return nil, err
		}
		out := []Value{}
		for i, m := range mask.Data {
			if m == true {
				out = append(out, a.Data[i])
			}
		}
		return vector(out), nil
	}
	// find(x, v) is the first position of v, or none.
	builtins["find"] = func(args []Value) (Value, error) {
		if err := arity("find", args, 2); err != nil {
			return nil, err
		}
		a, err := oneVector("find", args[:1])
		if err != nil {
			return nil, err
		}
		for i, v := range a.Data {
			if equal(v, args[1]) {
				return int64(i), nil
			}
		}
		return nil, nil
	}
}
