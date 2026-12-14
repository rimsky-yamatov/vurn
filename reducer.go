package main

type reducer func(a, b Value) (Value, error)

// reducerFor returns the two-argument function behind !name and >>name.
func reducerFor(e *Env, name string) reducer {
	switch name {
	case "+", "*":
		return func(a, b Value) (Value, error) { return binary(name, boolToInt(a), boolToInt(b)) }
	case "and", "or":
		return func(a, b Value) (Value, error) { return binary(name, a, b) }
	case "max", "min":
		op := ">"
		if name == "min" {
			op = "<"
		}
		return func(a, b Value) (Value, error) {
			better, err := compare(op, b, a)
			if err != nil {
				return nil, err
			}
			if better == true {
				return b, nil
			}
			return a, nil
		}
	}
	return func(a, b Value) (Value, error) { return e.apply(name, []Value{a, b}) }
}

func boolToInt(v Value) Value {
	if b, ok := v.(bool); ok {
		if b {
			return int64(1)
		}
		return int64(0)
	}
	return v
}

// fold reduces values, skipping none.
func fold(name string, f reducer, vals []Value) (Value, error) {
	var acc Value
	for _, v := range vals {
		if v == nil {
			continue
		}
		if acc == nil {
			acc = v
			if name == "+" || name == "*" {
				acc = boolToInt(v)
			}
			continue
		}
		var err error
		if acc, err = f(acc, v); err != nil {
			return nil, err
		}
	}
	if acc == nil {
		switch name {
		case "+":
			return int64(0), nil
		case "*":
			return int64(1), nil
		}
	}
	return acc, nil
}
