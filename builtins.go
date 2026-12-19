package main

import "unicode/utf8"

func arity(name string, args []Value, n int) error {
	if len(args) != n {
		return errf("%s takes %d argument(s), got %d", name, n, len(args))
	}
	return nil
}

// scalar registers a one-argument function applied element-wise.
func scalar(name string, f func(Value) (Value, error)) {
	builtins[name] = func(args []Value) (Value, error) {
		if err := arity(name, args, 1); err != nil {
			return nil, err
		}
		return each(args[0], func(v Value) (Value, error) {
			if v == nil {
				return nil, nil
			}
			return f(v)
		})
	}
}

func init() {
	builtins["len"] = func(args []Value) (Value, error) {
		if err := arity("len", args, 1); err != nil {
			return nil, err
		}
		switch x := args[0].(type) {
		case *Array:
			return int64(x.Shape[0]), nil
		case string:
			return int64(utf8.RuneCountInString(x)), nil
		}
		return nil, errf("len needs an array or str")
	}
	builtins["shape"] = func(args []Value) (Value, error) {
		if err := arity("shape", args, 1); err != nil {
			return nil, err
		}
		out := []Value{}
		if a, ok := args[0].(*Array); ok {
			for _, d := range a.Shape {
				out = append(out, int64(d))
			}
		}
		return vector(out), nil
	}
}
