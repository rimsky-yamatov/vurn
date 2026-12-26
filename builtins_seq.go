package main

import "math"

func init() {
	// seq(from, to, step) includes both ends and may count down.
	builtins["seq"] = func(args []Value) (Value, error) {
		if err := arity("seq", args, 3); err != nil {
			return nil, err
		}
		var n [3]int64
		for i, a := range args {
			v, ok := a.(int64)
			if !ok || v > math.MaxInt32 || v < math.MinInt32 {
				return nil, errf("seq needs ints in the 32-bit range")
			}
			n[i] = v
		}
		from, to, step := n[0], n[1], n[2]
		if step == 0 {
			return nil, errf("seq: step must not be 0")
		}
		out := []Value{}
		if (step > 0 && from > to) || (step < 0 && from < to) {
			return vector(out), nil
		}
		if (to-from)/step >= maxLen {
			return nil, errf("seq: too long")
		}
		for i := range (to-from)/step + 1 {
			out = append(out, from+i*step)
		}
		return vector(out), nil
	}
}
