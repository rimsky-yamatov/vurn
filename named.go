package main

// Named is "a{i k}": attach axis names to an array.
type Named struct {
	base
	X     Node
	Names []string
}

func (n *Named) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok || len(a.Shape) != len(n.Names) {
		return nil, at(n.pos, errf("%d axis name(s) do not match the value", len(n.Names)))
	}
	return &Array{Shape: a.Shape, Data: a.Data, Axes: n.Names}, nil
}

func init() {
	parseAxes = func(p *parser, x Node) Node {
		t := p.next() // "{"
		n := &Named{base: base{t.Pos}, X: x}
		seen := map[string]bool{}
		for !p.accept("}") {
			name := p.name()
			if seen[name] {
				p.fail("duplicate axis name " + name)
			}
			seen[name] = true
			n.Names = append(n.Names, name)
		}
		return n
	}
}
