package main

// suggest returns " (did you mean x?)" for a near miss, or "".
func (e *Env) suggest(name string) string {
	best, bestDist := "", 3
	consider := func(c string) {
		d := distance(name, c)
		if d < bestDist && d < len([]rune(name)) || d == bestDist && best != "" && c < best {
			best, bestDist = c, d
		}
	}
	for s := e; s != nil; s = s.parent {
		for c := range s.vars {
			consider(c)
		}
	}
	for c := range e.rt.funcs {
		consider(c)
	}
	for c := range builtins {
		consider(c)
	}
	if best == "" {
		return ""
	}
	return " (did you mean " + best + "?)"
}

// distance is the Levenshtein edit distance.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			prev, row[j] = row[j], min(row[j]+1, row[j-1]+1, prev+cost)
		}
	}
	return row[len(y)]
}
