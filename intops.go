package main

import "math"

var errOverflow = errf("integer overflow")

func intOp(op string, x, y int64) (Value, error) {
	switch op {
	case "+":
		r := x + y
		if (r > x) != (y > 0) {
			return nil, errOverflow
		}
		return r, nil
	case "-":
		r := x - y
		if (r < x) != (y > 0) {
			return nil, errOverflow
		}
		return r, nil
	case "*":
		r := x * y
		if x != 0 && (r/x != y || (x == -1 && y == math.MinInt64)) {
			return nil, errOverflow
		}
		return r, nil
	}
	if y == 0 {
		return nil, errf("division by zero")
	}
	switch op {
	case "//":
		if x == math.MinInt64 && y == -1 {
			return nil, errOverflow
		}
		q := x / y
		if (x%y != 0) && ((x < 0) != (y < 0)) {
			q--
		}
		return q, nil
	case "%":
		return x % y, nil
	case "%%":
		return x%y == 0, nil
	}
	return nil, errf("unknown operator %s", op)
}
