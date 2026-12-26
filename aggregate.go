package main

// pureReducer reports whether a reducer can safely run on several threads.
func pureReducer(name string) bool {
	switch name {
	case "+", "*", "max", "min", "and", "or", "mean":
		return true
	}
	return false
}

// aggregate is fold plus the reducers that are not two-argument functions.
func aggregate(name string, f reducer, vals []Value) (Value, error) {
	if name != "mean" {
		return fold(name, f, vals)
	}
	count := 0
	for _, v := range vals {
		if v != nil {
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}
	sum, err := fold("+", reducerFor(nil, "+"), vals)
	if err != nil {
		return nil, err
	}
	return binary("/", sum, int64(count))
}

// reduceAll folds a flat array, in parallel chunks when that is safe.
func (e *Env) reduceAll(name string, vals []Value) (Value, error) {
	f := reducerFor(e, name)
	if e.rt.deterministic || !pureReducer(name) || name == "mean" || len(vals) < 2*grain {
		return aggregate(name, f, vals)
	}
	parts := make([]Value, (len(vals)+grain-1)/grain)
	err := parallelFor(e.rt.threads, len(vals), grain, func(lo, hi int) error {
		v, err := fold(name, f, vals[lo:hi])
		parts[lo/grain] = v
		return err
	})
	if err != nil {
		return nil, err
	}
	return fold(name, f, parts)
}
