package main

import "cmp"

func compare(op string, a, b Value) (Value, error) {
	var c int
	x, ok1 := toFloat(a)
	y, ok2 := toFloat(b)
	ai, aInt := a.(int64)
	bi, bInt := b.(int64)
	s, sok := a.(string)
	t, tok := b.(string)
	switch {
	case aInt && bInt:
		c = cmp.Compare(ai, bi)
	case ok1 && ok2:
		c = cmp.Compare(x, y)
	case sok && tok:
		c = cmp.Compare(s, t)
	default:
		p, pok := a.(bool)
		q, qok := b.(bool)
		if pok && qok && (op == "==" || op == "!=") {
			return (p == q) == (op == "=="), nil
		}
		return nil, errf("cannot compare %s and %s", typeName(a), typeName(b))
	}
	switch op {
	case "==":
		return c == 0, nil
	case "!=":
		return c != 0, nil
	case "<":
		return c < 0, nil
	case "<=":
		return c <= 0, nil
	case ">":
		return c > 0, nil
	}
	return c >= 0, nil
}
