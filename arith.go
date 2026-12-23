package main

import "math"

// binary applies a scalar binary operator. none propagates, except for string +.
func binary(op string, a, b Value) (Value, error) {
	if op == "+" {
		s, sok := a.(string)
		t, tok := b.(string)
		if (sok && (tok || b == nil)) || (tok && a == nil) {
			return s + t, nil
		}
	}
	if a == nil || b == nil {
		return nil, nil
	}
	switch op {
	case "and", "or":
		x, ok1 := a.(bool)
		y, ok2 := b.(bool)
		if !ok1 || !ok2 {
			return nil, errf("%s needs bool operands", op)
		}
		if op == "and" {
			return x && y, nil
		}
		return x || y, nil
	case "==", "!=", "<", "<=", ">", ">=":
		return compare(op, a, b)
	}
	if op == "+" || op == "-" || op == "*" {
		a, b = boolToInt(a), boolToInt(b) // counting: true is 1
	}
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok && op != "/" {
			return intOp(op, x, y)
		}
	}
	x, ok1 := toFloat(a)
	y, ok2 := toFloat(b)
	if !ok1 || !ok2 {
		return nil, errf("cannot apply %s to %s and %s", op, typeName(a), typeName(b))
	}
	switch op {
	case "+":
		return x + y, nil
	case "-":
		return x - y, nil
	case "*":
		return x * y, nil
	}
	if y == 0 {
		return nil, errf("division by zero")
	}
	switch op {
	case "/":
		return x / y, nil
	case "//":
		return math.Floor(x / y), nil
	case "%":
		return math.Mod(x, y), nil
	case "%%":
		return math.Mod(x, y) == 0, nil
	}
	return nil, errf("unknown operator %s", op)
}

func toFloat(v Value) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}
