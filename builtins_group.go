package main

// Grouped results are aligned with uniq(keys), in order of first appearance.
func grouped(keys, values []Value, name string) (Value, error) {
	pos := map[Value]int{}
	var groups [][]Value
	for i, k := range keys {
		if _, ok := k.(*Array); ok {
			return nil, errf("group keys must be single values")
		}
		g, ok := pos[k]
		if !ok {
			g = len(groups)
			pos[k] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], values[i])
	}
	out := make([]Value, len(groups))
	for g, vals := range groups {
		if name == "count" {
			out[g] = int64(len(vals))
			continue
		}
		v, err := aggregate(name, reducerFor(nil, name), vals)
		if err != nil {
			return nil, err
		}
		out[g] = v
	}
	return vector(out), nil
}

func init() {
	builtins["countby"] = func(args []Value) (Value, error) {
		keys, err := oneVector("countby", args)
		if err != nil {
			return nil, err
		}
		return grouped(keys.Data, keys.Data, "count")
	}
	for fn, red := range map[string]string{"sumby": "+", "maxby": "max", "minby": "min", "meanby": "mean"} {
		builtins[fn] = func(args []Value) (Value, error) {
			values, keys, err := twoVectors(fn, args)
			if err != nil {
				return nil, err
			}
			return grouped(keys.Data, values.Data, red)
		}
	}
}
