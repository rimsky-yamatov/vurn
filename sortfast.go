package main

import "slices"

// sortDirection recognises "~(a>b: b a)" (1) and "~(a<b: b a)" (-1),
// which are stable sorts and need not be run pass by pass.
func (n *Rewrite) sortDirection() int {
	c, ok := n.Cond.(*Binary)
	if !ok || !isIdent(c.L, n.Left) || !isIdent(c.R, n.Right) ||
		!isIdent(n.Out1, n.Right) || !isIdent(n.Out2, n.Left) {
		return 0
	}
	switch c.Op {
	case ">":
		return 1
	case "<":
		return -1
	}
	return 0
}

func isIdent(n Node, name string) bool {
	id, ok := n.(*Ident)
	return ok && id.Name == name
}

// sortValues returns a stably sorted copy.
func sortValues(data []Value, dir int) ([]Value, error) {
	out := slices.Clone(data)
	var failure error
	slices.SortStableFunc(out, func(a, b Value) int {
		less, err := compare("<", a, b)
		if err != nil {
			failure = err
			return 0
		}
		if less == true {
			return -dir
		}
		if more, _ := compare(">", a, b); more == true {
			return dir
		}
		return 0
	})
	return out, failure
}
