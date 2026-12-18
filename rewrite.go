package main

import "slices"

// Rewrite is "x ~(cond: l r)": rewrite adjacent pairs until nothing changes.
type Rewrite struct {
	base
	X                Node
	Left, Right      string // names bound to the pair
	Cond, Out1, Out2 Node
}

func (*Rewrite) isStage() {}

func (n *Rewrite) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok || len(a.Shape) != 1 {
		return nil, at(n.pos, errf("~ needs a 1-D array"))
	}
	if dir := n.sortDirection(); dir != 0 && !slices.Contains(a.Data, Value(nil)) {
		out, err := sortValues(a.Data, dir)
		if err != nil {
			return nil, at(n.pos, err)
		}
		return vector(out), nil
	}
	data := slices.Clone(a.Data)
	scope := e.child()
	for range maxRounds {
		changed := false
		for start := range 2 {
			for i := start; i+1 < len(data); i += 2 {
				scope.vars[n.Left], scope.vars[n.Right] = data[i], data[i+1]
				c, err := n.Cond.Eval(scope)
				if err != nil {
					return nil, err
				}
				if c != true {
					continue
				}
				l, err := n.Out1.Eval(scope)
				if err != nil {
					return nil, err
				}
				r, err := n.Out2.Eval(scope)
				if err != nil {
					return nil, err
				}
				if !equal(l, data[i]) || !equal(r, data[i+1]) {
					data[i], data[i+1], changed = l, r, true
				}
			}
		}
		if !changed {
			return vector(data), nil
		}
	}
	return nil, at(n.pos, errf("~ did not settle"))
}
