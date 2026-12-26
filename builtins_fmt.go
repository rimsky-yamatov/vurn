package main

import "strconv"

func init() {
	// fmt(x, n) renders numbers with n digits after the point.
	builtins["fmt"] = func(args []Value) (Value, error) {
		if err := arity("fmt", args, 2); err != nil {
			return nil, err
		}
		n, err := intArg("fmt", args[1])
		if err != nil || n > 20 {
			return nil, errf("fmt needs 0 to 20 digits")
		}
		return each(args[0], func(v Value) (Value, error) {
			if v == nil {
				return nil, nil
			}
			x, err := number("fmt", v)
			if err != nil {
				return nil, err
			}
			return strconv.FormatFloat(x, 'f', n, 64), nil
		})
	}
}
