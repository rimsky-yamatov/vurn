package main

import (
	"math"
	"math/rand/v2"
)

func init() {
	for name, f := range map[string]func(float64) float64{"floor": math.Floor, "ceil": math.Ceil, "round": math.Round} {
		scalar(name, func(v Value) (Value, error) {
			if i, ok := v.(int64); ok {
				return i, nil
			}
			x, err := number(name, v)
			if err != nil {
				return nil, err
			}
			r := f(x)
			if math.IsNaN(r) || r >= math.MaxInt64 || r < math.MinInt64 {
				return nil, errOverflow
			}
			return int64(r), nil
		})
	}
	for _, name := range []string{"max", "min"} {
		builtins[name] = func(args []Value) (Value, error) {
			if err := arity(name, args, 2); err != nil {
				return nil, err
			}
			f := reducerFor(nil, name)
			return zip(args[0], args[1], func(x, y Value) (Value, error) {
				if x == nil || y == nil {
					return nil, nil
				}
				return f(x, y)
			})
		}
	}
	builtins["pow"] = func(args []Value) (Value, error) {
		if err := arity("pow", args, 2); err != nil {
			return nil, err
		}
		return zip(args[0], args[1], func(x, y Value) (Value, error) {
			if x == nil || y == nil {
				return nil, nil
			}
			a, err := number("pow", x)
			if err != nil {
				return nil, err
			}
			b, err := number("pow", y)
			return math.Pow(a, b), err
		})
	}
	// rand(n, seed) is reproducible: the same seed gives the same numbers.
	builtins["rand"] = func(args []Value) (Value, error) {
		if err := arity("rand", args, 2); err != nil {
			return nil, err
		}
		n, err := intArg("rand", args[0])
		if err != nil {
			return nil, err
		}
		seed, ok := args[1].(int64)
		if !ok {
			return nil, errf("rand needs an int seed")
		}
		r := rand.New(rand.NewPCG(uint64(seed), 0))
		out := make([]Value, n)
		for i := range out {
			out[i] = r.Float64()
		}
		return vector(out), nil
	}
}
