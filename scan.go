package main

// Scan is "x >>f" (from the left) or "x <<f" (from the right).
type Scan struct {
	base
	X     Node
	Op    string
	Axis  string // empty means the last axis
	Right bool
}

func (*Scan) isStage() {}

func (n *Scan) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok {
		return nil, at(n.pos, errf("scan needs an array"))
	}
	axis := len(a.Shape) - 1
	if n.Axis != "" {
		if axis, err = a.axis(n.Axis); err != nil {
			return nil, at(n.pos, err)
		}
	}
	f := reducerFor(e, n.Op)
	st, length := strides(a.Shape)[axis], a.Shape[axis]
	out := &Array{Shape: a.Shape, Data: make([]Value, len(a.Data)), Axes: a.Axes}
	for off := range a.Data {
		if unravel(off, a.Shape)[axis] != 0 {
			continue
		}
		var acc Value
		for i := range length {
			j := off + i*st
			if n.Right {
				j = off + (length-1-i)*st
			}
			if x := a.Data[j]; x != nil {
				if acc == nil {
					acc = x
					if n.Op == "+" || n.Op == "*" {
						acc = boolToInt(x)
					}
				} else if acc, err = f(acc, x); err != nil {
					return nil, at(n.pos, err)
				}
			}
			out.Data[j] = acc
		}
	}
	return out, nil
}

func init() {
	for _, op := range []string{">>", "<<"} {
		right := op == "<<"
		stages[op] = func(p *parser, x Node, pos Pos) Node {
			s := &Scan{base: base{pos}, X: x, Op: p.reducerName(), Right: right}
			if p.adjacent("{") {
				p.next()
				s.Axis = p.next().Text
				p.expect("}")
			}
			return s
		}
	}
}
